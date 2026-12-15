# codex-pat

A native plugin for [CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI)
(CPA) that imports Codex personal access tokens and manages them as CPA
credentials.

[简体中文](README.zh-CN.md)

## Scope

The plugin owns exactly one thing: the credential. It validates a PAT against
the Codex Auth API, resolves the account identity behind it, and writes a
native Codex credential file that CPA can use. Everything downstream — model
discovery, scheduling, protocol translation, request execution — belongs to
CPA and is unchanged by this plugin.

Consequences worth stating up front:

- It is not an OpenAI API-key provider. Tokens must be Codex PATs beginning
  with `at-`.
- It implements no model executor. If CPA cannot serve a Codex model, the
  plugin is not the cause.
- It exposes two SDK surfaces, `auth_provider` and `management_api`, and
  nothing else.

## Requirements

- CPA v8.0.33 or later in the v8 series for v0.2.0. See [Version compatibility](#version-compatibility).
- A release library matching CPA's operating system **and** architecture.

| Platform | Library shipped in the release zip |
|---|---|
| Linux amd64, arm64 | `codex-pat.so` |
| macOS amd64, arm64 | `codex-pat.dylib` |
| Windows amd64, arm64 | `codex-pat.dll` |

Intel macOS and Windows ARM64 packages are available starting with v0.1.8.
Linux builds target the manylinux2014 baseline and require GLIBC 2.17 or older
symbols.

## Installation

If `codex-pat` is listed in the CPA Plugins Store, install it from there and
skip to step 3.

1. **Download and verify.** Take the zip for your platform from the latest
   GitHub Release and check it against `checksums.txt`.

2. **Install the library.** Extract the single library from the zip into CPA's
   plugin directory. Stop CPA first if it has already loaded a library at that
   path.

3. **Configure CPA.**

   ```yaml
   remote-management:
     allow-remote: false
     secret-key: "replace-with-a-strong-management-key"

   plugins:
     enabled: true
     configs:
       codex-pat:
         enabled: true
         store:
           version: "0.2.0"
   ```

4. **Verify registration.** Start CPA and confirm that `codex-pat` appears in
   `GET /v8/management/plugins` as registered and effectively enabled.

5. **Import a token.** Open the management page, supply the CPA management key,
   and paste the PAT:

   ```text
   http://127.0.0.1:8317/v0/resource/plugins/codex-pat/manage
   ```

## Managing credentials

Unlock with a CPA management key. Privacy mode hides identifiers by default. Turn it off to search by email, workspace, filename or plan. Lock clears the key, list and queue. The page supports English and Simplified Chinese.

- Paste one PAT per line, up to 100 distinct tokens per batch. The page skips duplicates, processes one request at a time and pauses on rate limits. Pause and cancel apply to subsequent requests. Retryable tokens stay in page memory until you clear the results or lock.
- Revalidate all or selected credentials. Enable, disable or confirm deletion of selected entries. Deletion removes the CPA file. Revoke the PAT separately with the issuer if needed.
- Reimporting the same user and workspace preserves the filename, valid CPA settings and manual disablement. New names use a prefix and identity hash. Older disabled records without an explicit disable reason require manual enablement after successful validation.
- Validation shows the last identity check. Loaded means CPA synchronized the file. Model availability requires separate verification. Refresh and inspect CPA if loading persists or results are partial.

Avoid simultaneous edits from multiple clients. CPA save callbacks lack conditional writes. The plugin compares the old file before saving and attempts recovery on staging failure. Inspect the file and CPA status before retrying a conflict, sync timeout or unconfirmed recovery.

If CPA exits during staging, you can retry a first import. An interrupted replacement marked `pat_replacing` blocks automatic reimport. Restore the previous credential from a trusted backup before retrying to preserve its settings and disabled state.

### Validation requires network access

Import and revalidate each make one HTTPS request to the Codex Auth API
(`auth.openai.com/api/accounts`, overridable via `CODEX_AUTHAPI_BASE_URL`) to
confirm the token and read back the account ID, plan type, and email that go
into the credential file. So these operations can fail for reasons unrelated to
your token — the endpoint may rate-limit or be temporarily unavailable, in
which case the error is marked retryable and the import can simply be repeated.

This is the only outbound traffic the plugin generates. Rate limiting on actual
model requests is CPA's concern and never reaches the plugin.

Error responses carry `{"error": {"code", "message", "retryable"}}` and are
redacted by construction: no error path includes the token or an upstream
response body.

### HTTP endpoints

The management page is a client of these routes. They accept the CPA management
key and can be driven directly.

| Method | Path | Purpose |
|---|---|---|
| `POST` | `/v0/management/plugins/codex-pat/import` | Import a PAT. Body: `{"pat": "at-..."}` |
| `GET` | `/v0/management/plugins/codex-pat/status` | List owned credentials and their state |
| `POST` | `/v0/management/plugins/codex-pat/revalidate` | Revalidate one credential. Body: `{"auth_index": "..."}` |

Import returns `data.action` as `created`, `updated` or `unchanged`. A validation timestamp change alone counts as `unchanged`. Status returns `data.accounts` and `data.partial`. Each item distinguishes `validation_state` from `readiness`.

Allow the native CPA routes `PATCH /v8/management/credentials/status` and `DELETE /v8/management/credentials?name=…` through reverse proxies. Plugin routes and resources retain their `/v0` prefix.

## Operational and security notes

**Trust model.** CPA native plugins are in-process trusted code, not sandboxed
extensions. Installing one grants it everything CPA has.

**Where the token lives.** The PAT is stored as `access_token` in a
`codex-pat-`-prefixed file in CPA's auth directory. Anything that can read that
directory can read the token, which extends to configuration, backups, logs,
and crash dumps of the host.

**Handling.** Never place a PAT in a URL, a command argument, an issue, a chat
message, or an unredacted log. Keep remote management bound to localhost unless
a separate network security layer protects it.

**`CODEX_AUTHAPI_BASE_URL`.** When set, validation requests go to that endpoint
with the PAT as bearer authentication. Point it only at an endpoint you
operate.

**Disabling is not revocation.** Disabling the plugin leaves imported auth
files in place and usable. Delete credentials through CPA management before
removing the plugin if they must stop working.

**Namespace collisions.** For files CPA's auth manager has not registered, auth
callbacks cannot expose syntactically invalid JSON to the plugin, so the plugin
cannot detect that class of collision (verified on CPA v7.2.102 and v7.2.103).
Do not hand-create files under the `codex-pat-` prefix, and move an invalid one
aside before importing.

## Version compatibility

v0.2.0 builds with the CPA v8.1.27 SDK and uses native ABI 1 and RPC schema 1. Linux amd64 upgrade and credential lifecycle tests use synthetic PATs with CPA v8.0.33, v8.1.25 and v8.1.27. All six release targets have separate native checks.

v8.0.0 has the HTTP endpoints but can rewrite the disabled flag during staging. v8.0.26 and v8.0.32 timed out on relative auth directories. v8.0.33 includes the [relative path fix](https://github.com/router-for-me/CLIProxyAPI/commit/a7608a8a2573b68ff1ecb9ec1ba98855637f6ba8). One save strategy applies to all supported hosts, with no fallback to older native endpoints.

## Upgrade, rollback, removal

Two host behaviors govern this procedure: overwriting bytes at an
already-loaded path does not reload native code, and CPA may delete unselected
versioned plugin files at startup.

**Upgrade**

1. Copy the current artifact outside every CPA plugin discovery directory. This
   is the rollback copy, and it must live outside the discovery tree to survive
   startup cleanup.
2. Stop CPA.
3. Install the new versioned artifact and update `store.version`.
4. Restart, confirm registration, and issue one model request.

**Rollback.** Reinstall the previous library from backup, restore its version pin and restart. Existing v0.1.8 PAT files can keep their names.

**Removal.** Delete plugin-owned credentials through CPA management *while the
plugin is still enabled*, then disable it, restart CPA, and delete the library.

## Development

Requires Go 1.26, CGO, and a native C toolchain. Release artifacts pin the
exact Go 1.26.10 toolchain recorded in the official CPA v8.1.27 binary.

```bash
make check
```

Runs formatting, unit tests, release tests, vet, module verification, a native
shared-library build, and ABI checks. Registration tests cover host schemas 1, 6, 10,
13 plus a larger hypothetical value, while still rejecting malformed and
zero values.

```bash
make integration CPA_SOURCE=../CLIProxyAPI
# Alternatively, supply the CPA binary and the previous plugin.
make integration CPA_BIN=/path/to/cli-proxy-api CODEX_PAT_PREVIOUS_PLUGIN=/path/to/codex-pat-v0.1.8.so
```

By default the previous plugin is built from the local `v0.1.8` Git tag.
Runs the full lifecycle with a fake PAT against a clean CPA v8.1.27 source
checkout on Linux/amd64. It contacts neither OpenAI nor any real account.

Release maintainers additionally use `make package` for the current native
target and `make verify-release` once all six native-runner archives are
collected.

## Reporting issues

File reproducible bugs on GitHub Issues with the CPA version, plugin version,
operating system, architecture, and redacted error output. Do not attach
credentials, auth-file contents, management keys, full account IDs, or raw
logs.

Licensed under the [MIT License](LICENSE).
