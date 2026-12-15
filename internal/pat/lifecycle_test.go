package pat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/pluginapi"
)

func TestServiceRotationPreservesOperatorFieldsAndManualDisablement(t *testing.T) {
	old := []byte(`{
		"type":"codex","auth_kind":"pat","access_token":"at-old",
		"account_id":"workspace","chatgpt_user_id":"user","plan_type":"pro",
		"email":"old@example.com","chatgpt_account_is_fedramp":true,"headers":{"X-OpenAI-Fedramp":"true"},
		"validated_at":"2026-07-10T00:00:00Z","validation_state":"valid",
		"disabled":true,"prefix":"work","note":"keep","base_url":"http://upstream.invalid",
		"proxy_url":"http://proxy.invalid","priority":"5","websockets":false,
		"model_aliases":[{"name":"gpt-test","alias":"test"}],"weight":2
	}`)
	host := &fakeHost{dir: t.TempDir(), responses: []pluginapi.HTTPResponse{
		{StatusCode: http.StatusOK, Body: whoamiBody("user", "workspace", "business", false)},
		{StatusCode: http.StatusOK, Body: whoamiBody("user", "workspace", "business", false)},
	}}
	name := legacyFileName("workspace", "user", "old@example.com-pro")
	host.addAuthFile(name, Provider, old)
	when := time.Date(2026, 7, 10, 1, 0, 0, 0, time.UTC)
	service := NewService(host, "test", WithClock(func() time.Time { return when }))
	result, err := service.Import(context.Background(), "callback", "at-fresh")
	if err != nil {
		t.Fatal(err)
	}
	if result.FileName != name || result.Action != "updated" || !result.Credential.Disabled ||
		result.Credential.DisabledByValidation || len(result.Credential.Headers) != 0 {
		t.Fatalf("rotation result = %+v", result)
	}
	assertSecuredCredentialFile(t, result.Path)
	preserved := map[string]string{
		"prefix": `"work"`, "note": `"keep"`, "base_url": `"http://upstream.invalid"`,
		"proxy_url": `"http://proxy.invalid"`, "priority": `"5"`, "websockets": `false`,
		"model_aliases": `[{"name":"gpt-test","alias":"test"}]`, "weight": `2`,
	}
	for key, expected := range preserved {
		if actual := result.Credential.raw[key]; !credentialPayloadEqual(actual, []byte(expected)) {
			t.Errorf("field %s = %s, want %s", key, actual, expected)
		}
	}

	when = when.Add(time.Hour)
	check, err := service.Revalidate(context.Background(), "callback", result.Credential, name)
	if err != nil {
		t.Fatal(err)
	}
	if check.Action != "unchanged" || check.Outcome != RevalidationValid || !check.Credential.Disabled ||
		!check.Credential.ValidatedAt.Equal(when) {
		t.Fatalf("revalidation result = %+v", check)
	}
}

func TestServiceRecoversValidationDisablementButKeepsManualDisablement(t *testing.T) {
	for _, manual := range []bool{false, true} {
		name := "validation disablement"
		if manual {
			name = "manual disablement"
		}
		t.Run(name, func(t *testing.T) {
			now := time.Now().UTC()
			identity := Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}
			prior := NewCredential("at-old", identity, now.Add(-time.Hour))
			prior.Disabled = manual
			path := FileName(identity.AccountID, identity.UserID, "", "")
			host := &fakeHost{dir: t.TempDir(), responses: []pluginapi.HTTPResponse{
				{StatusCode: http.StatusUnauthorized},
				{StatusCode: http.StatusOK, Body: whoamiBody("user", "workspace", "pro", false)},
			}}
			host.addAuthFile(path, Provider, marshalCredential(t, prior))
			service := NewService(host, "test", WithClock(func() time.Time { return now }))
			rejected, err := service.Revalidate(context.Background(), "callback", prior, path)
			if err != nil {
				t.Fatal(err)
			}
			if !rejected.Credential.Disabled || rejected.Credential.DisabledByValidation == manual {
				t.Fatalf("disablement = %+v", rejected)
			}
			rotated, err := service.Import(context.Background(), "callback", "at-new")
			if err != nil {
				t.Fatal(err)
			}
			if rotated.Credential.Disabled != manual || rotated.Credential.DisabledByValidation {
				t.Fatalf("rotation = %+v", rotated)
			}
		})
	}
}

func TestServiceIgnoresUnrelatedUnreadableAuthFiles(t *testing.T) {
	host := &fakeHost{dir: t.TempDir(), files: []pluginapi.HostAuthFileEntry{
		{Name: "codex-oauth.json", Provider: Provider, AuthIndex: "unreadable"},
		{Name: FileName("another", "user", "", ""), Provider: Provider, AuthIndex: "unreadable"},
	}}
	service := NewService(host, "test")
	prior := NewCredential("at-fake", Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}, time.Now())
	if _, err := service.SaveCredential(context.Background(), "callback", prior); err != nil {
		t.Fatal(err)
	}
	if host.getCalls != 0 || host.saves != 1 {
		t.Fatalf("auth reads = %d, saves = %d", host.getCalls, host.saves)
	}
}

func TestServiceDetectsNativeChangeDuringRevalidation(t *testing.T) {
	prior := NewCredential("at-fake", Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}, time.Now())
	name := FileName(prior.AccountID, prior.ChatGPTUserID, "", "")
	host := &fakeHost{dir: t.TempDir(), responses: []pluginapi.HTTPResponse{
		{StatusCode: http.StatusOK, Body: whoamiBody("user", "workspace", "pro", false)},
	}}
	host.addAuthFile(name, Provider, marshalCredential(t, prior))

	nativeEdit := prior
	nativeEdit.Disabled = true
	nativeEdit.Note = "operator edit"
	raw := marshalCredential(t, nativeEdit)
	host.onValidate = func() {
		if err := os.WriteFile(filepath.Join(host.dir, name), raw, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	service := NewService(host, "test")
	_, err := service.Revalidate(context.Background(), "callback", prior, name)
	if !IsKind(err, ErrorCredentialConflict) || host.saves != 0 {
		t.Fatalf("concurrent update error = %v, saves = %d", err, host.saves)
	}
	assertCredentialContent(t, filepath.Join(host.dir, name), raw)
}

func TestServiceRecoversOwnedStageWhenHostSavePartiallyFails(t *testing.T) {
	for _, reject := range []bool{false, true} {
		name := "rotation restores old token"
		if reject {
			name = "rejection preserves disabled state"
		}
		t.Run(name, func(t *testing.T) {
			prior := NewCredential("at-old", Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}, time.Now())
			name := FileName(prior.AccountID, prior.ChatGPTUserID, "", "")
			host := &fakeHost{dir: t.TempDir(), saveError: errors.New("failed after writing stage"), responses: []pluginapi.HTTPResponse{
				{StatusCode: http.StatusUnauthorized},
			}}
			host.addAuthFile(name, Provider, marshalCredential(t, prior))
			service := NewService(host, "test")
			var err error
			if reject {
				_, err = service.Revalidate(context.Background(), "callback", prior, name)
			} else {
				rotated := prior
				rotated.AccessToken = "at-new"
				_, err = service.SaveCredential(context.Background(), "callback", rotated)
			}
			if !IsKind(err, ErrorPersistence) {
				t.Fatalf("save failure = %v", err)
			}
			path := filepath.Join(host.dir, name)
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			restored, err := DecodeCredential(raw)
			if err != nil || restored.AccessToken != prior.AccessToken || restored.Disabled != reject {
				t.Fatalf("restored credential = %+v, error = %v", restored, err)
			}
			assertSecuredCredentialFile(t, path)
		})
	}
}

func TestServiceCanRetryInterruptedNewStage(t *testing.T) {
	credential := NewCredential("at-fake", Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}, time.Now())
	host := &fakeHost{dir: t.TempDir(), saveError: errors.New("failed after writing stage")}
	service := NewService(host, "test")
	if _, err := service.SaveCredential(context.Background(), "callback", credential); !IsKind(err, ErrorPersistence) {
		t.Fatalf("save error = %v", err)
	}
	host.saveError = nil
	result, err := service.SaveCredential(context.Background(), "callback", credential)
	if err != nil || result.Credential.AccessToken != credential.AccessToken || result.Credential.Disabled {
		t.Fatalf("retry result = %+v, error = %v", result, err)
	}
	if len(host.files) != 1 {
		t.Fatalf("retry left %d files", len(host.files))
	}
}

func TestServiceRefusesToRetryInterruptedReplacement(t *testing.T) {
	credential := NewCredential("at-fake", Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}, time.Now())
	name := FileName(credential.AccountID, credential.ChatGPTUserID, "", "")
	stage, err := newStagePayload(credential, true)
	if err != nil {
		t.Fatal(err)
	}
	host := &fakeHost{dir: t.TempDir()}
	host.addAuthFile(name, Provider, stage)
	_, err = NewService(host, "test").SaveCredential(context.Background(), "callback", credential)
	if !IsKind(err, ErrorCredentialConflict) || host.saves != 0 {
		t.Fatalf("retry error = %v, saves = %d", err, host.saves)
	}
	assertCredentialContent(t, filepath.Join(host.dir, name), stage)
}

func marshalCredential(t *testing.T, credential Credential) []byte {
	t.Helper()
	raw, err := json.Marshal(credential)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestServiceRefusesToReplaceMatchedPATWithForbiddenState(t *testing.T) {
	credential := NewCredential("at-old", Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}, time.Now())
	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(marshalCredential(t, credential), &fields); err != nil {
		t.Fatal(err)
	}
	fields["refresh_token"] = json.RawMessage(`"foreign-oauth"`)
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	name := FileName(credential.AccountID, credential.ChatGPTUserID, "", "")
	host := &fakeHost{dir: t.TempDir()}
	host.addAuthFile(name, Provider, raw)
	service := NewService(host, "test")
	credential.AccessToken = "at-new"
	_, err = service.SaveCredential(context.Background(), "callback", credential)
	if !IsKind(err, ErrorCredentialConflict) || host.saves != 0 {
		t.Fatalf("save error = %v, saves = %d", err, host.saves)
	}
	assertCredentialContent(t, filepath.Join(host.dir, name), raw)
}

type stageOnlyRuntimeHost struct {
	*watcherSyncHost
}

func (h *stageOnlyRuntimeHost) AuthGetRuntime(ctx context.Context, callbackID, authIndex string) (pluginapi.HostAuthGetRuntimeResponse, error) {
	entry, err := h.watcherSyncHost.AuthGetRuntime(ctx, callbackID, authIndex)
	entry.Auth.Disabled = true
	return entry, err
}

func TestServiceKeepsSecuredFinalCredentialOnWatcherTimeout(t *testing.T) {
	credential := NewCredential("at-fake", Identity{UserID: "user", AccountID: "workspace", PlanType: "pro"}, time.Now())
	base := &fakeHost{dir: t.TempDir()}
	host := &stageOnlyRuntimeHost{watcherSyncHost: &watcherSyncHost{fakeHost: base}}
	service := NewService(host, "test", withWatcherSyncTiming(50*time.Millisecond, time.Millisecond, 0))
	_, err := service.SaveCredential(context.Background(), "callback", credential)
	if !IsKind(err, ErrorSyncTimeout) {
		t.Fatalf("save error = %v, want synchronization timeout", err)
	}
	path := filepath.Join(base.dir, base.lastSavedName)
	assertCredentialContent(t, path, marshalCredential(t, credential))
	assertSecuredCredentialFile(t, path)
}
