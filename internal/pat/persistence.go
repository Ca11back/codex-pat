package pat

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

const maxCredentialFileBytes = 1 << 20

var errFileChanging = errors.New("credential file changed while being read")

type saveTarget struct {
	name        string
	path        string
	authIndex   string
	prior       []byte
	credential  Credential
	interrupted bool
}

type stagePayload struct {
	Type            string `json:"type"`
	AuthKind        string `json:"auth_kind"`
	AccountID       string `json:"account_id"`
	ChatGPTUserID   string `json:"chatgpt_user_id"`
	AccessToken     string `json:"access_token"`
	Disabled        bool   `json:"disabled"`
	ValidationState string `json:"validation_state"`
	WriteID         string `json:"pat_write_id"`
	Replacing       bool   `json:"pat_replacing,omitempty"`
}

func newStagePayload(credential Credential, replacing bool) ([]byte, error) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	return json.Marshal(stagePayload{
		Type: Provider, AuthKind: AuthKind, AccountID: credential.AccountID,
		ChatGPTUserID: credential.ChatGPTUserID, Disabled: true,
		ValidationState: "malformed", WriteID: hex.EncodeToString(nonce[:]), Replacing: replacing,
	})
}

func isInterruptedStage(raw []byte, name string) bool {
	var stage stagePayload
	// A replacement loses its in-memory snapshot on process exit. Treat it as
	// a conflict instead of silently resetting operator settings on retry.
	if json.Unmarshal(raw, &stage) != nil || stage.Replacing {
		return false
	}
	nonce, err := hex.DecodeString(stage.WriteID)
	if err != nil || len(nonce) != 16 || stage.Type != Provider || stage.AuthKind != AuthKind ||
		!stage.Disabled || stage.AccessToken != "" || stage.ValidationState != "malformed" ||
		!IsOwnedFileForPrincipal(name, stage.AccountID, stage.ChatGPTUserID) {
		return false
	}
	stageJSON, err := json.Marshal(stage)
	return err == nil && credentialPayloadEqual(raw, stageJSON)
}

func (s *Service) resolveSaveTarget(ctx context.Context, callbackID string, credential Credential, preferredName string) (saveTarget, error) {
	canonicalName := FileName(credential.AccountID, credential.ChatGPTUserID, "", "")
	hash := principalHash(credential.AccountID, credential.ChatGPTUserID)
	files, err := s.host.AuthList(ctx, callbackID)
	if err != nil {
		return saveTarget{}, newError(ErrorPersistence, "Existing PAT files could not be listed.", 0, false, err)
	}
	target := saveTarget{name: canonicalName}
	for _, file := range files {
		name := strings.TrimSpace(file.Name)
		if file.RuntimeOnly || (preferredName != "" && !strings.EqualFold(name, preferredName)) {
			continue
		}
		descriptor, ownedName := parseOwnedFile(name)
		if !ownedName || descriptor.hash != hash {
			continue
		}
		if target.prior != nil {
			return saveTarget{}, credentialConflict("Multiple saved PAT files match this user and workspace.", nil)
		}
		index := strings.TrimSpace(file.AuthIndex)
		if index == "" {
			return saveTarget{}, credentialConflict("The matching PAT file has no stable CPA index.", nil)
		}
		physical, err := s.host.AuthGet(ctx, callbackID, index)
		if err != nil || strings.TrimSpace(physical.Name) != name {
			return saveTarget{}, credentialConflict("The matching PAT file could not be inspected.", err)
		}
		existing, owned, err := DecodeOwnedCredential(physical.JSON)
		interrupted := isInterruptedStage(physical.JSON, name)
		if !owned || err != nil || !samePrincipal(existing.AccountID, existing.ChatGPTUserID, credential.AccountID, credential.ChatGPTUserID) ||
			(!interrupted && existing.Validate() != nil) {
			return saveTarget{}, credentialConflict("The matching filename is occupied by another or malformed credential.", err)
		}
		target = saveTarget{name: name, path: physical.Path, authIndex: index, prior: physical.JSON,
			credential: existing, interrupted: interrupted}
	}
	if preferredName != "" && target.prior == nil {
		return saveTarget{}, credentialConflict("The saved PAT changed or was removed during validation.", nil)
	}
	return target, nil
}

func (s *Service) persistCredential(ctx context.Context, callbackID string, target saveTarget, credential Credential, raw []byte) (SaveResult, error) {
	stage, err := newStagePayload(credential, target.prior != nil && !target.interrupted)
	if err != nil {
		return SaveResult{}, newError(ErrorPersistence, "PAT staging could not be prepared.", 0, false, err)
	}

	var file *credentialFile
	if target.prior != nil {
		file, err = openCredentialFile(target.path, target.name)
		if err != nil {
			return SaveResult{}, credentialConflict("The matching PAT path could not be verified.", err)
		}
		defer file.root.Close()
		if err = file.expect(target.prior); err != nil {
			return SaveResult{}, err
		}
	}
	// CPA owns credential discovery and runtime registration. The ABI has no
	// conditional save, so compare the disk snapshot immediately before this call.
	saved, err := s.host.AuthSave(ctx, callbackID, target.name, stage)
	if err != nil {
		failure := newError(ErrorPersistence, "CPA could not save PAT staging.", 0, false, err)
		return SaveResult{}, s.recoverStage(ctx, callbackID, target, file, stage, credential, raw, failure)
	}
	if strings.TrimSpace(saved.Name) != target.name || (file != nil && !sameFilePath(file.path, saved.Path)) {
		failure := newError(ErrorPersistence, "CPA returned an unexpected PAT path.", 0, false, nil)
		return SaveResult{}, s.recoverStage(ctx, callbackID, target, file, stage, credential, raw, failure)
	}
	if file == nil {
		file, err = openCredentialFile(saved.Path, target.name)
		if err != nil {
			return SaveResult{}, newError(ErrorPersistence, "The staged PAT path could not be verified.", 0, false, err)
		}
		defer file.root.Close()
	}
	index := target.authIndex
	if err = s.awaitWatcherState(ctx, callbackID, file, &index, stage, target.prior, true); err != nil {
		return SaveResult{}, s.recoverStage(ctx, callbackID, target, file, stage, credential, raw, err)
	}
	if err = file.replace(stage, raw); err != nil {
		return SaveResult{}, s.recoverStage(ctx, callbackID, target, file, stage, credential, raw, err)
	}
	// The authoritative bytes are on disk. A runtime timeout here leaves the
	// committed credential available for CPA's watcher to finish processing.
	if err = s.awaitWatcherState(ctx, callbackID, file, &index, raw, stage, credential.Disabled); err != nil {
		return SaveResult{}, err
	}
	return SaveResult{Credential: credential, FileName: target.name, Path: file.path, AuthIndex: index}, nil
}

func (s *Service) recoverStage(ctx context.Context, callbackID string, target saveTarget, file *credentialFile, stage []byte, credential Credential, raw []byte, failure error) error {
	if file == nil || target.prior == nil || IsKind(failure, ErrorCredentialConflict) {
		return failure
	}
	current, _, err := file.read()
	if err != nil {
		return recoveryFailed(err)
	}
	priorOnDisk := credentialPayloadEqual(current, target.prior)
	rejected := credential.ValidationState == ValidationInvalid || credential.ValidationState == ValidationMismatch
	if priorOnDisk && !rejected {
		return failure
	}
	if !priorOnDisk && !credentialPayloadEqual(current, stage) {
		return credentialConflict("The PAT changed while being saved. Reload its current state.", nil)
	}
	restore := target.prior
	disabled := target.credential.Disabled || target.interrupted
	if rejected {
		restore = raw
		disabled = true
	}
	if err := file.replace(current, restore); err != nil {
		if IsKind(err, ErrorCredentialConflict) {
			return err
		}
		return recoveryFailed(err)
	}
	index := target.authIndex
	if err := s.awaitWatcherState(context.WithoutCancel(ctx), callbackID, file, &index, restore, stage, disabled); err != nil {
		if IsKind(err, ErrorCredentialConflict) {
			return err
		}
		return recoveryFailed(err)
	}
	return failure
}

func recoveryFailed(err error) error {
	return newError(ErrorRecoveryFailed, "PAT recovery could not be verified. Reload and inspect the saved credential.", 0, false, err)
}

func credentialConflict(message string, cause error) error {
	return newError(ErrorCredentialConflict, message, 0, false, cause)
}

type runtimeHost interface {
	AuthGetRuntime(context.Context, string, string) (pluginapi.HostAuthGetRuntimeResponse, error)
}

func (s *Service) awaitWatcherState(
	ctx context.Context,
	callbackID string,
	file *credentialFile,
	index *string,
	desired, knownStale []byte,
	disabled bool,
) error {
	timeout := s.sync.timeout
	if timeout <= 0 {
		timeout = watcherSyncTimeout
	}
	pollInterval := s.sync.pollInterval
	if pollInterval <= 0 {
		pollInterval = watcherSyncPollInterval
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	host, hasRuntime := s.host.(runtimeHost)
	var stableSince time.Time
	var stableFile os.FileInfo

	for ctx.Err() == nil {
		current, info, err := file.read()
		switch {
		case errors.Is(err, errFileChanging):
			stableFile = nil
		case errors.Is(err, os.ErrNotExist):
			return credentialConflict("The PAT was removed while it was being saved.", err)
		case err != nil:
			return newError(ErrorPersistence, "The saved PAT could not be read.", 0, false, err)
		case credentialPayloadEqual(current, desired):
			if !hasRuntime {
				return nil
			}
			if *index == "" {
				*index, err = s.authIndexForFile(ctx, callbackID, file.name)
				if IsKind(err, ErrorCredentialConflict) {
					return err
				}
			}
			if *index != "" {
				entry, runtimeErr := host.AuthGetRuntime(ctx, callbackID, *index)
				ready := runtimeErr == nil && entry.Auth.Name == file.name &&
					entry.Auth.Disabled == disabled && !entry.Auth.UpdatedAt.Before(info.ModTime())
				if ready {
					now := time.Now()
					if stableFile == nil || !sameFileVersion(stableFile, info) {
						stableSince = now
						stableFile = info
					}
					if now.Sub(stableSince) >= s.sync.stableWindow {
						confirmed, confirmedInfo, confirmErr := file.read()
						if confirmErr == nil && sameFileVersion(info, confirmedInfo) && credentialPayloadEqual(confirmed, desired) {
							return nil
						}
					}
				} else {
					stableFile = nil
				}
			}
		case knownStale != nil && credentialPayloadEqual(current, knownStale):
			if err := file.replace(current, desired); err != nil {
				return err
			}
			stableFile = nil
		default:
			return credentialConflict("The PAT changed while CPA was synchronizing it. Reload its current state.", nil)
		}

		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
		case <-timer.C:
		}
	}
	return newError(ErrorSyncTimeout, "CPA did not confirm the PAT update before the timeout. Reload its current state.", 0, true, ctx.Err())
}

func (s *Service) authIndexForFile(ctx context.Context, callbackID, fileName string) (string, error) {
	files, err := s.host.AuthList(ctx, callbackID)
	if err != nil {
		return "", err
	}
	index := ""
	for _, file := range files {
		candidate := strings.TrimSpace(file.AuthIndex)
		if file.RuntimeOnly || strings.TrimSpace(file.Name) != fileName || candidate == "" {
			continue
		}
		if index != "" && index != candidate {
			return "", credentialConflict("Multiple CPA runtime records use the PAT filename.", nil)
		}
		index = candidate
	}
	return index, nil
}

type credentialFile struct {
	root *os.Root
	name string
	path string
}

func openCredentialFile(path, expectedName string) (*credentialFile, error) {
	path = strings.TrimSpace(path)
	if path == "" || filepath.Base(path) != expectedName {
		return nil, errors.New("unexpected auth file path")
	}
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	return &credentialFile{root: root, name: expectedName, path: path}, nil
}

func sameFilePath(left, right string) bool {
	right, err := filepath.Abs(strings.TrimSpace(right))
	return err == nil && left == right
}

func sameFileVersion(left, right os.FileInfo) bool {
	return os.SameFile(left, right) && left.Size() == right.Size() && left.ModTime().Equal(right.ModTime())
}

func (f *credentialFile) read() ([]byte, os.FileInfo, error) {
	info, err := f.root.Lstat(f.name)
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxCredentialFileBytes {
		return nil, nil, errors.New("auth file is not a bounded regular file")
	}
	file, err := f.root.Open(f.name)
	if err != nil {
		return nil, nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return nil, nil, err
	}
	if !sameFileVersion(info, opened) {
		return nil, nil, errFileChanging
	}
	raw, err := io.ReadAll(io.LimitReader(file, maxCredentialFileBytes+1))
	if err != nil {
		return nil, nil, err
	}
	confirmed, err := f.root.Lstat(f.name)
	if err != nil {
		return nil, nil, err
	}
	if len(raw) > maxCredentialFileBytes {
		return nil, nil, errors.New("auth file exceeds the read limit")
	}
	if !sameFileVersion(opened, confirmed) {
		return nil, nil, errFileChanging
	}
	return raw, confirmed, nil
}

func (f *credentialFile) expect(expected []byte) error {
	current, _, err := f.read()
	if err != nil || !credentialPayloadEqual(current, expected) {
		return credentialConflict("The PAT file changed before it could be saved. Reload before retrying.", err)
	}
	return nil
}

func (f *credentialFile) replace(expected, desired []byte) error {
	err := replaceRootFile0600(f.root, f.name, desired, func() error {
		return f.expect(expected)
	})
	if err != nil && !IsKind(err, ErrorCredentialConflict) {
		return newError(ErrorPersistence, "The saved PAT could not be secured.", 0, false, err)
	}
	return err
}

func equalExceptValidationTime(left, right []byte) bool {
	var a, b map[string]json.RawMessage
	if json.Unmarshal(left, &a) != nil || json.Unmarshal(right, &b) != nil {
		return false
	}
	delete(a, "validated_at")
	delete(b, "validated_at")
	normalizedA, _ := json.Marshal(a)
	normalizedB, _ := json.Marshal(b)
	return credentialPayloadEqual(normalizedA, normalizedB)
}

func credentialPayloadEqual(left, right []byte) bool {
	if bytes.Equal(left, right) {
		return true
	}
	leftValue, err := decodeComparableJSON(left)
	if err != nil {
		return false
	}
	rightValue, err := decodeComparableJSON(right)
	if err != nil {
		return false
	}
	return reflect.DeepEqual(leftValue, rightValue)
}

func decodeComparableJSON(raw []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, errors.New("credential JSON contains trailing data")
	}
	return value, nil
}
