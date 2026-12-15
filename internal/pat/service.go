package pat

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

type Host interface {
	HTTPDoLimited(context.Context, string, pluginapi.HTTPRequest, int) (pluginapi.HTTPResponse, error)
	AuthList(context.Context, string) ([]pluginapi.HostAuthFileEntry, error)
	AuthGet(context.Context, string, string) (pluginapi.HostAuthGetResponse, error)
	AuthSave(context.Context, string, string, json.RawMessage) (pluginapi.HostAuthSaveResponse, error)
}

const ValidationTimeout = 30 * time.Second

const (
	watcherSyncTimeout      = 5 * time.Second
	watcherSyncPollInterval = 25 * time.Millisecond
	watcherSyncStableWindow = 250 * time.Millisecond
)

type Service struct {
	host    Host
	version string
	baseURL string
	now     func() time.Time
	sync    watcherSyncConfig
}

type watcherSyncConfig struct {
	timeout      time.Duration
	pollInterval time.Duration
	stableWindow time.Duration
}

type Option func(*Service)

func WithAuthAPIBaseURL(baseURL string) Option {
	return func(service *Service) {
		service.baseURL = strings.TrimSpace(baseURL)
	}
}

func WithClock(now func() time.Time) Option {
	return func(service *Service) {
		if now != nil {
			service.now = now
		}
	}
}

func withWatcherSyncTiming(timeout, pollInterval, stableWindow time.Duration) Option {
	return func(service *Service) {
		service.sync = watcherSyncConfig{
			timeout:      timeout,
			pollInterval: pollInterval,
			stableWindow: stableWindow,
		}
	}
}

func NewService(host Host, version string, options ...Option) *Service {
	service := &Service{
		host:    host,
		version: safeVersion(version),
		baseURL: strings.TrimSpace(os.Getenv("CODEX_AUTHAPI_BASE_URL")),
		now:     time.Now,
		sync: watcherSyncConfig{
			timeout:      watcherSyncTimeout,
			pollInterval: watcherSyncPollInterval,
			stableWindow: watcherSyncStableWindow,
		},
	}
	for _, option := range options {
		if option != nil {
			option(service)
		}
	}
	return service
}

type SaveResult struct {
	Credential Credential
	FileName   string
	Path       string
	AuthIndex  string
	Action     string
}

func (s *Service) Validate(ctx context.Context, callbackID, token string) (Identity, error) {
	if s == nil {
		return Identity{}, newError(ErrorTransient, "PAT service is unavailable", 0, true, nil)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	validationCtx, cancel := context.WithTimeout(ctx, ValidationTimeout)
	defer cancel()
	return FetchIdentity(validationCtx, s.host, callbackID, s.baseURL, s.version, token)
}

func (s *Service) Import(ctx context.Context, callbackID, rawToken string) (SaveResult, error) {
	token, err := NormalizeToken(rawToken)
	if err != nil {
		return SaveResult{}, err
	}
	identity, err := s.Validate(ctx, callbackID, token)
	if err != nil {
		return SaveResult{}, err
	}
	credential := NewCredential(token, identity, s.now().UTC())
	return s.SaveCredential(ctx, callbackID, credential)
}

func (s *Service) SaveCredential(ctx context.Context, callbackID string, credential Credential) (SaveResult, error) {
	return s.saveCredential(ctx, callbackID, credential, "", nil)
}

func (s *Service) saveCredential(ctx context.Context, callbackID string, incoming Credential, preferredName string, checked []byte) (SaveResult, error) {
	if s == nil || s.host == nil {
		return SaveResult{}, newError(ErrorPersistence, "PAT credential store is unavailable", 0, false, nil)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return SaveResult{}, newError(ErrorTransient, "PAT credential update was interrupted", 0, true, err)
	}
	if err := incoming.Validate(); err != nil {
		return SaveResult{}, newError(ErrorPersistence, "PAT credential is incomplete", 0, false, err)
	}

	target, err := s.resolveSaveTarget(ctx, callbackID, incoming, preferredName)
	if err != nil {
		return SaveResult{}, err
	}
	if checked != nil && !credentialPayloadEqual(target.prior, checked) {
		return SaveResult{}, credentialConflict("The saved PAT changed during validation. Reload before retrying.", nil)
	}

	credential := incoming
	action := "created"
	if target.prior != nil && !target.interrupted {
		action = "updated"
		if checked == nil && incoming.ValidationState == ValidationValid {
			credential = target.credential
			credential.AccessToken = incoming.AccessToken
			credential.ApplyIdentity(Identity{
				Email: incoming.Email, PlanType: incoming.PlanType, FedRAMP: incoming.ChatGPTAccountIsFedRAMP,
			}, incoming.ValidatedAt)
		}
	} else if target.interrupted {
		action = "updated"
	}

	raw, err := json.Marshal(credential)
	if err != nil {
		return SaveResult{}, newError(ErrorPersistence, "PAT credential could not be encoded", 0, false, err)
	}
	// Validate the encoded credential, which contains the current canonical fields
	// and any supported extensions carried forward from disk.
	credential, err = DecodeCredential(raw)
	if err == nil {
		err = credential.Validate()
	}
	if err != nil {
		return SaveResult{}, newError(ErrorPersistence, "PAT credential is incomplete", 0, false, err)
	}
	if action == "updated" && equalExceptValidationTime(target.prior, raw) {
		action = "unchanged"
	}
	result, err := s.persistCredential(ctx, callbackID, target, credential, raw)
	if err != nil {
		return SaveResult{}, err
	}
	result.Action = action
	return result, nil
}

type RevalidationOutcome string

const (
	RevalidationValid           RevalidationOutcome = "valid"
	RevalidationInvalid         RevalidationOutcome = "invalid"
	RevalidationAccountMismatch RevalidationOutcome = "account_mismatch"
)

type RevalidationResult struct {
	Outcome RevalidationOutcome
	SaveResult
}

func (s *Service) Revalidate(ctx context.Context, callbackID string, credential Credential, fileName string) (RevalidationResult, error) {
	if err := credential.Validate(); err != nil {
		return RevalidationResult{}, newError(ErrorInvalidInput, "saved PAT credential is malformed", 0, false, err)
	}
	if !IsOwnedFileForPrincipal(fileName, credential.AccountID, credential.ChatGPTUserID) {
		return RevalidationResult{}, credentialConflict("The saved PAT filename does not match its user and workspace.", nil)
	}
	var checked []byte
	var err error
	if credential.raw != nil {
		checked, err = json.Marshal(credential.raw)
	} else {
		checked, err = json.Marshal(credential)
	}
	if err != nil {
		return RevalidationResult{}, newError(ErrorInvalidInput, "saved PAT credential could not be inspected", 0, false, err)
	}
	identity, err := s.Validate(ctx, callbackID, credential.AccessToken)
	outcome := RevalidationValid
	switch {
	case IsAuthenticationFailure(err):
		outcome = RevalidationInvalid
		credential.Disable(ValidationInvalid, s.now().UTC())
	case err != nil:
		return RevalidationResult{}, err
	case !samePrincipal(identity.AccountID, identity.UserID, credential.AccountID, credential.ChatGPTUserID):
		outcome = RevalidationAccountMismatch
		credential.Disable(ValidationMismatch, s.now().UTC())
	default:
		credential.ApplyIdentity(identity, s.now().UTC())
	}
	saved, err := s.saveCredential(ctx, callbackID, credential, fileName, checked)
	if err != nil {
		return RevalidationResult{}, err
	}
	return RevalidationResult{Outcome: outcome, SaveResult: saved}, nil
}

func ErrorDetails(err error) (kind ErrorKind, retryable bool, status int) {
	var patErr *Error
	if errors.As(err, &patErr) {
		return patErr.Kind, patErr.Retryable, patErr.HTTPStatus
	}
	return ErrorTransient, false, 0
}
