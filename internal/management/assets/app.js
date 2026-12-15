(() => {
  "use strict";

  const managementBase = "/v0/management/plugins/codex-pat";
  const nativeCredentials = "/v8/management/credentials";
  const maxBatchTokens = 100;
  const maxPendingPolls = 5;
  const $ = (id) => document.getElementById(id);
  const keyInput = $("management-key");
  const patInput = $("pat");
  const search = $("search");
  const dialog = $("delete-dialog");

  const messages = {
    workspace: ["Credentials workspace", "凭证工作台"],
    privacy: ["Privacy mode", "隐私模式"],
    lock: ["Lock", "锁定"],
    locked: ["Locked", "已锁定"],
    connected: ["Connected", "已连接"],
    unavailable: ["Unavailable", "不可用"],
    connecting: ["Connecting", "正在连接"],
    key: ["Management key", "管理密钥"],
    unlock: ["Unlock", "解锁"],
    language: ["Language", "语言"],
    accounts: ["Credentials", "凭证"],
    readinessHelp: ["CPA readiness indicates loading. Inference is untested.", "CPA 就绪状态反映加载情况。推理未经验证。"],
    refresh: ["Refresh credentials", "刷新凭证"],
    search: ["Search credentials", "搜索凭证"],
    searchPrivate: ["Credential number or plan", "凭证编号或套餐"],
    searchFull: ["Email, workspace, filename or plan", "邮箱、工作区、文件名或套餐"],
    readiness: ["CPA readiness", "CPA 就绪状态"],
    validation: ["Validation", "验证状态"],
    allStates: ["All states", "所有状态"],
    ready: ["Loaded", "已加载"],
    pending: ["Loading", "正在加载"],
    disabled: ["Disabled", "已停用"],
    valid: ["Valid", "有效"],
    invalid: ["Invalid", "无效"],
    account_mismatch: ["Identity mismatch", "身份不匹配"],
    malformed: ["Malformed", "格式错误"],
    unknown: ["Unknown", "未知"],
    select: ["Select", "选择"],
    selectVisible: ["Select visible", "选择当前结果"],
    selection: ["Selected {0} · Visible {1}", "已选 {0} 项 · 显示 {1} 项"],
    actions: ["Credential actions", "凭证操作"],
    selectedValidate: ["Validate selected", "验证所选"],
    allValidate: ["Validate all", "验证全部"],
    enable: ["Enable", "启用"],
    enableHelp: ["Validate disabled credentials successfully before enabling.", "请先成功验证停用的凭证，再启用。"],
    disable: ["Disable", "停用"],
    delete: ["Delete", "删除"],
    deleteTitle: ["Delete selected credentials?", "删除所选凭证？"],
    deleteDescription: ["This permanently removes {0} credential file(s) from CPA.", "此操作会从 CPA 永久删除 {0} 份凭证文件。"],
    confirmDelete: ["Delete credentials", "删除凭证"],
    account: ["Account", "账号"],
    workspaceID: ["Workspace", "工作区"],
    lockedRows: ["Unlock to load credentials.", "解锁后加载凭证。"],
    loadingRows: ["Loading credentials…", "正在加载凭证…"],
    empty: ["No Codex PAT credentials.", "暂无 Codex PAT 凭证。"],
    noMatches: ["No credentials match these filters.", "没有符合筛选条件的凭证。"],
    statusFailed: ["Could not load credentials. Refresh to try again.", "无法加载凭证，请刷新重试。"],
    partial: ["Partial results. Refresh to try loading the missing credentials.", "当前仅显示部分结果，请刷新以尝试加载缺失的凭证。"],
    never: ["No validation recorded", "无验证记录"],
    numbered: ["Credential {0}", "凭证 {0}"],
    selectAccount: ["Select {0}", "选择 {0}"],
    importTitle: ["Import PATs", "导入 PAT"],
    importHelp: ["Enter one PAT per line. Duplicate entries are skipped.", "每行输入一个 PAT，重复项会被跳过。"],
    tokens: ["Personal access tokens", "个人访问令牌"],
    tokenCount: ["{0} unique, {1} duplicate", "{0} 个不重复项，{1} 个重复项"],
    tokenLimit: ["Enter up to 100 unique PATs per batch.", "每批最多输入 100 个不重复的 PAT。"],
    inputTooLarge: ["This paste is too large. Split it into smaller batches.", "粘贴内容过大，请分成较小的批次。"],
    import: ["Start import", "开始导入"],
    batchTitle: ["Batch activity", "批量操作"],
    batchEmpty: ["No batch activity yet.", "暂无批量操作。"],
    progress: ["Batch progress", "批量操作进度"],
    pause: ["Pause", "暂停"],
    resume: ["Resume", "继续"],
    cancel: ["Cancel", "取消"],
    retry: ["Retry failures", "重试失败项"],
    clear: ["Clear", "清除"],
    running: ["Running", "正在处理"],
    pausing: ["Pausing after the current request", "当前请求完成后暂停"],
    paused: ["Paused", "已暂停"],
    limited: ["Rate limited. Wait before resuming.", "触发限流，请稍后继续。"],
    waiting: ["Queued", "排队中"],
    cancelling: ["Stopping after the current request", "当前请求完成后停止"],
    cancelled: ["Cancelled", "已取消"],
    finished: ["Finished", "已完成"],
    batchSummary: ["{0} · {1}/{2} completed · {3} failed · {4} cancelled", "{0} · 已完成 {1}/{2} 项 · {3} 项失败 · {4} 项取消"],
    tokenNumber: ["PAT line {0}", "PAT 第 {0} 行"],
    created: ["Created", "已创建"],
    updated: ["Updated", "已更新"],
    unchanged: ["Unchanged", "无变化"],
    saved: ["Saved", "已保存"],
    validated: ["Validated", "已验证"],
    enabled: ["Enabled", "已启用"],
    deleted: ["Deleted", "已删除"],
    rejectedKey: ["Management authentication failed. Enter the key again.", "管理认证失败，请重新输入密钥。"],
    invalid_input: ["Enter a PAT beginning with at-.", "请输入以 at- 开头的 PAT。"],
    request_too_large: ["The PAT exceeds the allowed size.", "PAT 超过长度限制。"],
    authentication_failed: ["The PAT was rejected. Check it or replace it.", "PAT 被拒绝，请核对或更换。"],
    validation_rejected: ["The PAT could not be validated. Check it or replace it.", "PAT 未能通过验证，请核对或更换。"],
    pat_invalid: ["Validation rejected the PAT. Import a replacement.", "PAT 验证失败，请导入新令牌替换。"],
    mismatchError: ["The PAT belongs to a different user or workspace. Check the intended account.", "PAT 属于其他用户或工作区，请核对目标账号。"],
    credential_malformed: ["The stored credential is malformed. Review it before replacing it.", "已保存的凭证格式错误，请检查后再替换。"],
    credential_not_found: ["The credential changed or disappeared. Refresh and check the selection.", "凭证已变更或不存在，请刷新并检查所选项。"],
    credential_conflict: ["The credential changed during the operation. Refresh and review it.", "操作期间凭证发生变更，请刷新并检查。"],
    sync_timeout: ["CPA did not confirm the credential update. Refresh and review its state.", "CPA 未确认凭证更新，请刷新并检查状态。"],
    recovery_failed: ["Credential recovery could not be confirmed. Inspect it in CPA before retrying.", "无法确认凭证已恢复，请先在 CPA 中检查再重试。"],
    persistence_failed: ["Could not save the credential. Check CPA storage and permissions.", "无法保存凭证，请检查 CPA 存储和权限。"],
    rate_limited: ["Validation was rate limited. Wait and retry later.", "验证触发限流，请稍后重试。"],
    transient_failure: ["The service is temporarily unavailable. Retry later.", "服务暂时不可用，请稍后重试。"],
    service_unavailable: ["PAT management is temporarily unavailable. Retry later.", "PAT 管理暂时不可用，请稍后重试。"],
    host_unavailable: ["CPA credential status is temporarily unavailable. Retry later.", "CPA 凭证状态暂时不可用，请稍后重试。"],
    malformed_response: ["The identity service returned invalid metadata. Review the credential.", "身份服务返回了无效信息，请检查凭证。"],
    requestFailed: ["Request failed (HTTP {0}). Refresh and review the credential.", "请求失败（HTTP {0}）。请刷新并检查凭证。"],
  };

  let locale = navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en";
  let privacy = true;
  let session = null;
  let accounts = [];
  let selection = new Set();
  let accountNumbers = new Map();
  let batch = null;
  let deleteTargets = [];
  let pollTimer;
  let pollRemaining = 0;
  let partial = false;
  let statusLoaded = false;
  let notice = null;

  function t(key, ...values) {
    return messages[key][locale === "zh" ? 1 : 0].replace(/\{(\d+)\}/g, (_, index) => values[index]);
  }

  function setNotice(key, values = []) {
    notice = key ? { key, values } : null;
    renderNotice();
  }

  function renderNotice() {
    $("notice").hidden = !notice;
    $("notice").textContent = notice ? t(notice.key, ...notice.values) : "";
    $("notice").classList.toggle("error", Boolean(notice));
  }

  function setLanguage() {
    document.documentElement.lang = locale === "zh" ? "zh-Hans" : "en";
    for (const element of document.querySelectorAll("[data-text]")) {
      element.textContent = t(element.dataset.text);
    }
    for (const element of document.querySelectorAll("[data-label]")) {
      const label = t(element.dataset.label);
      element.setAttribute("aria-label", label);
      if (element.hasAttribute("title")) element.title = label;
    }
    $("language").setAttribute("aria-label", t("language"));
    renderAll();
    renderNotice();
  }

  function problem(code, status, retryable = false) {
    return Object.assign(new Error(), { code, status, retryable });
  }

  function responseProblem(payload, status) {
    if (status === 429) return problem("rate_limited", status, true);
    const code = payload?.error?.code;
    if (code === "account_mismatch") return problem("mismatchError", status);
    const known = [
      "invalid_input", "request_too_large", "authentication_failed", "validation_rejected", "pat_invalid",
      "credential_malformed", "credential_not_found", "credential_conflict", "sync_timeout", "recovery_failed",
      "persistence_failed", "transient_failure", "service_unavailable", "host_unavailable", "malformed_response",
    ];
    if (known.includes(code)) return problem(code, status, payload.error.retryable === true);
    if (status === 404) return problem("credential_not_found", status);
    if (status === 409) return problem("credential_conflict", status);
    if ([502, 503, 504].includes(status)) return problem("transient_failure", status, true);
    return problem("requestFailed", status);
  }

  async function request(owner, path, method = "GET", data) {
    const headers = { Authorization: `Bearer ${owner.key}` };
    if (data) headers["Content-Type"] = "application/json";
    const controller = new AbortController();
    const abort = () => controller.abort();
    owner.controller.signal.addEventListener("abort", abort, { once: true });
    const deadline = window.setTimeout(abort, 60_000);
    try {
      const response = await fetch(path, {
        method,
        body: data ? JSON.stringify(data) : undefined,
        headers,
        signal: controller.signal,
        cache: "no-store",
        credentials: "same-origin",
        redirect: "error",
      }).catch(() => { throw problem("transient_failure", 0, true); });
      if (session === owner && (response.status === 401 || response.status === 403)) {
        lock(false, "rejectedKey");
        throw problem("rejectedKey", response.status);
      }
      const payload = await response.json().catch(() => null);
      if (controller.signal.aborted) throw problem("transient_failure", 0, true);
      if (!response.ok) throw responseProblem(payload, response.status);
      if (path.startsWith(managementBase) && !payload?.data) throw problem("malformed_response", response.status);
      return payload?.data;
    } finally {
      window.clearTimeout(deadline);
      owner.controller.signal.removeEventListener("abort", abort);
    }
  }

  function lock(preserveInput = false, reason) {
    if (session) {
      session.key = "";
      session.controller.abort();
    }
    session = null;
    stopPolling();
    if (batch) {
      for (const item of batch.items) item.token = "";
    }
    batch = null;
    accountNumbers.clear();
    accounts = [];
    selection.clear();
    deleteTargets = [];
    if (dialog.open) dialog.close();
    if (!preserveInput) keyInput.value = "";
    patInput.value = "";
    search.value = "";
    $("state-filter").value = "";
    $("validation-filter").value = "";
    privacy = true;
    partial = false;
    statusLoaded = false;
    setNotice(reason);
    renderAll();
  }

  function stopPolling() {
    window.clearTimeout(pollTimer);
    pollRemaining = 0;
  }

  function schedulePoll(owner) {
    window.clearTimeout(pollTimer);
    if (pollRemaining > 0 && accounts.some((account) => account.readiness === "pending")) {
      pollRemaining--;
      pollTimer = window.setTimeout(() => refresh(owner), 1800);
    }
  }

  async function readAccounts(owner) {
    const data = await request(owner, `${managementBase}/status`);
    if (session !== owner) return false;
    if (!Array.isArray(data?.accounts)) throw problem("statusFailed", 0);

    const index = new Map();
    for (const account of data.accounts) {
      if (typeof account?.name !== "string" || !account.name || typeof account.auth_index !== "string" || !account.auth_index) continue;
      const { name, auth_index, email, account_id, plan_type, validated_at, validation_state, readiness, disabled } = account;
      index.set(name, { name, auth_index, email, account_id, plan_type, validated_at, validation_state, readiness, disabled });
      if (!accountNumbers.has(account.name)) accountNumbers.set(account.name, accountNumbers.size + 1);
    }
    accounts = [...index.values()];
    partial = data.partial === true;
    if (!partial) selection = new Set([...selection].filter((name) => index.has(name)));
    if (search.value.trim() || $("state-filter").value || $("validation-filter").value) {
      selection = new Set(selectedAccounts().map((account) => account.name));
    }
    statusLoaded = true;
    owner.connected = true;
    return true;
  }

  async function refresh(owner, restartPolling = false) {
    if (session !== owner || !owner || owner.loading || batch?.running) return;
    window.clearTimeout(pollTimer);
    if (restartPolling) {
      pollRemaining = maxPendingPolls;
      setNotice();
    }
    owner.loading = true;
    renderControls();
    if (!statusLoaded) renderRows();
    try {
      if (await readAccounts(owner)) schedulePoll(owner);
    } catch (error) {
      if (session === owner) {
        stopPolling();
        statusLoaded = false;
        partial = false;
        accounts = [];
        setNotice(error.code === "requestFailed" ? "statusFailed" : (error.code || "statusFailed"));
      }
    } finally {
      if (session === owner) {
        owner.loading = false;
        renderAll();
      }
    }
  }

  function validation(account) {
    const state = account.validation_state;
    return ["valid", "invalid", "account_mismatch", "malformed"].includes(state) ? state : "unknown";
  }

  function readiness(account) {
    return ["ready", "pending", "disabled"].includes(account.readiness) ? account.readiness : "unavailable";
  }

  function accountLabel(account) {
    return (privacy ? "" : account.email) || t("numbered", accountNumbers.get(account.name));
  }

  function shownAccounts() {
    const query = search.value.trim().toLowerCase();
    return accounts.filter((account) => {
      if ($("state-filter").value && readiness(account) !== $("state-filter").value) return false;
      if ($("validation-filter").value && validation(account) !== $("validation-filter").value) return false;
      const fields = [accountLabel(account), account.plan_type, String(accountNumbers.get(account.name))];
      if (!privacy) fields.push(account.account_id, account.name);
      return !query || fields.some((value) => typeof value === "string" && value.toLowerCase().includes(query));
    });
  }

  function selectedAccounts() {
    return shownAccounts().filter((account) => selection.has(account.name));
  }

  function applyFilters() {
    selection = new Set(selectedAccounts().map((account) => account.name));
    renderRows();
    renderSelection();
  }

  function isDisabled(account) {
    return account.disabled === true || account.readiness === "disabled";
  }

  function canEnable(account) {
    return isDisabled(account) && validation(account) === "valid";
  }

  function queueActive() {
    return Boolean(batch?.running || batch?.items.some((item) => item.state === "waiting"));
  }

  function renderControls() {
    const busy = session?.loading || queueActive();
    const connected = Boolean(session?.connected);
    const connection = $("connection-state");
    const connectionLabel = statusLoaded ? "connected" : session ? (session.loading ? "connecting" : "unavailable") : "locked";
    connection.textContent = t(connectionLabel);
    connection.className = connectionLabel === "connected" ? "connection tone-good" : "connection";
    $("unlock-form").hidden = connected;
    $("unlock").disabled = Boolean(session?.loading);
    $("lock").disabled = !session && !keyInput.value;
    $("privacy-toggle").setAttribute("aria-pressed", String(privacy));
    $("refresh-all").disabled = !connected || Boolean(session?.loading || batch?.running);
    $("partial").hidden = !partial;
    $("account-controls").hidden = !statusLoaded;
    $("account-count").hidden = !statusLoaded;
    $("account-count").textContent = statusLoaded ? String(accounts.length) : "";
    search.placeholder = t(privacy ? "searchPrivate" : "searchFull");
    patInput.disabled = !connected || busy;
    $("import-button").disabled = patInput.disabled || !patInput.value.trim();
    renderSelection();
  }

  function renderSelection() {
    const shown = shownAccounts();
    const selected = shown.filter((account) => selection.has(account.name));
    const visibleSelected = selected.length;
    const selectVisible = $("select-visible");
    selectVisible.checked = shown.length > 0 && shown.length === visibleSelected;
    selectVisible.indeterminate = visibleSelected > 0 && !selectVisible.checked;
    selectVisible.disabled = !shown.length;
    $("selection-count").textContent = t("selection", selected.length, shown.length);
    const blocked = !statusLoaded || session?.loading || queueActive();
    $("revalidate-all").disabled = blocked || !accounts.length;
    $("revalidate-all").title = t("allValidate") + ` (${accounts.length})`;
    $("revalidate-selected").disabled = blocked || !selected.length;
    $("enable-selected").disabled = blocked || !selected.some(canEnable);
    $("enable-selected").title = selected.some((account) => isDisabled(account) && !canEnable(account)) ? t("enableHelp") : "";
    $("disable-selected").disabled = blocked || !selected.some((account) => !isDisabled(account));
    $("delete-selected").disabled = blocked || !selected.length;
  }

  function element(tag, className, text) {
    const node = document.createElement(tag);
    node.className = className;
    node.textContent = text;
    return node;
  }

  function detail(text, className = "account-detail") {
    const node = element("span", className, text);
    node.title = text;
    return node;
  }

  function timeLabel(account) {
    if (!account.validated_at) return t("never");
    const date = new Date(account.validated_at);
    if (Number.isNaN(date.getTime())) return t("unknown");
    return new Intl.DateTimeFormat(document.documentElement.lang, { dateStyle: "medium", timeStyle: "short" }).format(date);
  }

  function badge(state, tone = "") {
    return element("span", `state ${tone}`, t(state));
  }

  function renderRows() {
    const container = $("account-rows");
    const shown = shownAccounts();
    const fragment = document.createDocumentFragment();
    if (shown.length === 0) {
      const row = element("tr", "empty-row", "");
      let label = "lockedRows";
      if (statusLoaded) label = accounts.length ? "noMatches" : "empty";
      else if (session) label = session.loading ? "loadingRows" : "statusFailed";
      row.insertCell().colSpan = 4;
      row.cells[0].textContent = t(label);
      fragment.append(row);
    }

    for (const account of shown) {
      const row = document.createElement("tr");
      const checkbox = document.createElement("input");
      checkbox.type = "checkbox";
      checkbox.checked = selection.has(account.name);
      checkbox.setAttribute("aria-label", t("selectAccount", accountLabel(account)));
      checkbox.addEventListener("change", () => {
        if (checkbox.checked) selection.add(account.name);
        else selection.delete(account.name);
        renderSelection();
      });
      row.insertCell().append(checkbox);

      const identity = row.insertCell();
      const label = detail(accountLabel(account), "identity-text");
      if (privacy) {
        identity.append(label);
      } else {
        const details = document.createElement("details");
        details.className = "identity-details";
        const summary = document.createElement("summary");
        summary.append(label);
        details.append(summary);
        if (account.account_id) details.append(detail(`${t("workspaceID")} · ${account.account_id}`));
        details.append(detail(account.name));
        identity.append(details);
      }
      if (account.plan_type) identity.append(detail(account.plan_type));

      const validationCell = row.insertCell();
      const check = validation(account);
      validationCell.append(element("span", "mobile-label", t("validation")));
      validationCell.append(badge(check, check === "valid" ? "tone-good" : check === "unknown" ? "" : "tone-bad"));
      validationCell.append(element("span", "when", timeLabel(account)));
      const state = readiness(account);
      const tone = { ready: "tone-good", pending: "tone-warning" }[state];
      row.insertCell().append(element("span", "mobile-label", t("readiness")), badge(state, tone));
      fragment.append(row);
    }
    container.replaceChildren(fragment);
  }

  function tokensFromInput() {
    const byToken = new Map();
    let duplicates = 0;
    for (const [index, line] of patInput.value.split(/\r?\n/).entries()) {
      const token = line.trim();
      if (!token) continue;
      if (byToken.has(token)) duplicates++;
      else byToken.set(token, { token, number: index + 1, state: "waiting" });
    }
    return { tokens: [...byToken.values()], duplicates };
  }

  function renderTokenCount() {
    const { tokens, duplicates } = tokensFromInput();
    $("token-count").textContent = tokens.length > maxBatchTokens ? t("tokenLimit") : t("tokenCount", tokens.length, duplicates);
    $("import-button").disabled = patInput.disabled || tokens.length === 0 || tokens.length > maxBatchTokens;
  }

  function renderBatch() {
    const results = $("batch-results");
    $("batch-actions").hidden = !batch;
    $("batch-progress").hidden = !batch;
    results.hidden = !batch;
    results.replaceChildren();
    if (!batch) {
      $("batch-state").textContent = t("batchEmpty");
      $("batch-progress").value = 0;
      return;
    }
    const { items, running, paused, cancelled, limited } = batch;
    let failed = 0;
    let complete = 0;
    let skipped = 0;
    let waiting = 0;
    let retryable = false;
    const fragment = document.createDocumentFragment();
    for (const item of items) {
      if (item.state === "waiting") waiting++;
      if (item.state === "cancelled") skipped++;
      if (item.state === "success" || item.state === "error") complete++;
      if (item.state === "error") {
        failed++;
        retryable ||= item.retryable;
      }
      const result = element("li", "", "");
      result.append(
        element("span", "result-label", item.account ? accountLabel(item.account) : t("tokenNumber", item.number)),
        element("span", "result-text", t(item.message || item.state, item.status)),
      );
      fragment.append(result);
    }
    results.append(fragment);
    let state = "finished";
    if (cancelled) state = running ? "cancelling" : "cancelled";
    else if (limited) state = "limited";
    else if (paused && waiting > 0) state = running ? "pausing" : "paused";
    else if (running) state = "running";
    $("batch-state").textContent = t("batchSummary", t(state), complete, items.length, failed, skipped);
    $("batch-progress").max = items.length;
    $("batch-progress").value = complete + skipped;
    $("pause").hidden = !running || paused || cancelled;
    $("resume").hidden = !paused || running || !waiting || cancelled;
    $("retry").hidden = running || !retryable || cancelled;
    $("cancel").hidden = cancelled || (!waiting && !running && !retryable);
    $("clear-results").hidden = running || waiting > 0;
    $("resume").disabled = Boolean(session?.loading);
    $("retry").disabled = Boolean(session?.loading);
  }

  function renderAll() {
    renderControls();
    renderRows();
    renderTokenCount();
    renderBatch();
  }

  async function executeItem(owner, kind, item) {
    if (kind === "import") {
      const data = await request(owner, `${managementBase}/import`, "POST", { pat: item.token });
      return ["created", "updated", "unchanged"].includes(data?.action) ? data.action : "saved";
    }
    const { name, auth_index } = item.account;
    if (kind === "validate") {
      const data = await request(owner, `${managementBase}/revalidate`, "POST", { auth_index });
      const state = validation(data || {});
      if (state === "invalid") throw problem("pat_invalid", 422);
      if (state === "account_mismatch") throw problem("mismatchError", 409);
      if (state === "malformed") throw problem("credential_malformed", 422);
      return "validated";
    }

    const current = accounts.find((account) => account.name === name && account.auth_index === auth_index);
    if (!current) throw problem("credential_not_found", 404);
    if (kind === "delete") {
      await request(owner, `${nativeCredentials}?name=${encodeURIComponent(name)}`, "DELETE");
      return "deleted";
    }
    if (kind === "enable" && !canEnable(current)) throw problem("enableHelp", 409);
    await request(owner, `${nativeCredentials}/status`, "PATCH", { name, auth_index, disabled: kind === "disable" });
    return kind === "enable" ? "enabled" : "disabled";
  }

  function recordFailure(item, error, kind) {
    item.state = "error";
    item.message = error.code || "transient_failure";
    item.status = error.status || 0;
    item.retryable = (kind === "import" || kind === "validate") && error.retryable === true &&
      ["rate_limited", "transient_failure", "service_unavailable", "host_unavailable"].includes(error.code);
  }

  async function runBatch() {
    const owner = session;
    const current = batch;
    if (!owner?.connected || owner.loading || !current || current.running || current.cancelled) return;
    current.running = true;
    current.paused = false;
    current.limited = false;
    stopPolling();
    setNotice();
    renderAll();

    try {
      if (!["import", "validate"].includes(current.kind) && !(await readAccounts(owner))) return;
      for (const item of current.items) {
        if (session !== owner || current.paused || current.cancelled) break;
        if (item.state !== "waiting") continue;
        item.state = "running";
        renderBatch();
        try {
          item.message = await executeItem(owner, current.kind, item);
          if (session !== owner) return;
          item.state = "success";
        } catch (error) {
          if (session !== owner) return;
          recordFailure(item, error, current.kind);
          if (error.status === 429 && !current.cancelled) {
            current.limited = true;
            current.paused = true;
          }
        }
        if (!item.retryable || current.cancelled) item.token = "";
        renderBatch();
      }
    } catch (error) {
      if (session !== owner) return;
      current.paused = true;
      setNotice(error.code || "statusFailed", [error.status]);
    } finally {
      if (session === owner) {
        current.running = false;
        await refresh(owner);
        if (session === owner && !queueActive()) {
          pollRemaining = maxPendingPolls;
          schedulePoll(owner);
        }
      }
    }
  }

  function beginBatch(kind, items) {
    if (!session?.connected || session.loading || queueActive() || !items.length) return;
    if (batch) for (const item of batch.items) item.token = "";
    batch = { kind, items };
    runBatch();
  }

  function accountBatch(kind, targets) {
    beginBatch(kind, targets.map((account) => ({ account, state: "waiting" })));
  }

  $("unlock-form").addEventListener("submit", (event) => {
    event.preventDefault();
    if (!keyInput.value.trim() || session?.loading) return;
    const key = keyInput.value.trim();
    lock();
    const owner = { key, controller: new AbortController() };
    session = owner;
    refresh(owner, true);
  });

  keyInput.addEventListener("input", () => {
    if (session) lock(true);
    $("lock").disabled = !keyInput.value;
  });
  $("lock").addEventListener("click", () => {
    lock();
    keyInput.focus();
  });
  window.addEventListener("pagehide", () => lock());
  $("refresh-all").addEventListener("click", () => refresh(session, true));
  $("privacy-toggle").addEventListener("click", () => {
    privacy = !privacy;
    search.value = "";
    renderAll();
  });
  $("language").addEventListener("change", (event) => {
    locale = event.target.value;
    setLanguage();
    if (dialog.open) $("delete-description").textContent = t("deleteDescription", deleteTargets.length);
  });

  for (const id of ["search", "state-filter", "validation-filter"]) {
    $(id).addEventListener("input", applyFilters);
  }
  $("select-visible").addEventListener("change", (event) => {
    for (const account of shownAccounts()) {
      if (event.target.checked) selection.add(account.name);
      else selection.delete(account.name);
    }
    renderRows();
    renderSelection();
  });

  patInput.addEventListener("input", renderTokenCount);
  patInput.addEventListener("paste", (event) => {
    const length = event.clipboardData?.getData("text/plain").length || 0;
    if (length + patInput.value.length - (patInput.selectionEnd - patInput.selectionStart) <= patInput.maxLength) return;
    event.preventDefault();
    setNotice("inputTooLarge");
  });
  $("import-form").addEventListener("submit", (event) => {
    event.preventDefault();
    if (!session?.connected || session.loading || queueActive()) return;
    const { tokens } = tokensFromInput();
    if (tokens.length > maxBatchTokens) {
      setNotice("tokenLimit");
      return;
    }
    patInput.value = "";
    beginBatch("import", tokens);
  });

  $("revalidate-selected").addEventListener("click", () => accountBatch("validate", selectedAccounts()));
  $("revalidate-all").addEventListener("click", () => accountBatch("validate", accounts));
  $("enable-selected").addEventListener("click", () => accountBatch("enable", selectedAccounts().filter(canEnable)));
  $("disable-selected").addEventListener("click", () => accountBatch("disable", selectedAccounts().filter((account) => !isDisabled(account))));
  $("delete-selected").addEventListener("click", () => {
    deleteTargets = selectedAccounts();
    if (!deleteTargets.length) return;
    dialog.returnValue = "";
    $("delete-description").textContent = t("deleteDescription", deleteTargets.length);
    dialog.showModal();
  });
  dialog.addEventListener("close", () => {
    const targets = deleteTargets;
    deleteTargets = [];
    if (session?.connected && dialog.returnValue === "delete") accountBatch("delete", targets);
  });
  $("pause").addEventListener("click", () => {
    batch.paused = true;
    renderBatch();
  });
  $("resume").addEventListener("click", runBatch);
  $("cancel").addEventListener("click", () => {
    batch.cancelled = true;
    for (const item of batch.items) {
      if (item.state === "waiting") item.state = "cancelled";
      item.token = "";
    }
    renderAll();
  });
  $("retry").addEventListener("click", () => {
    for (const item of batch.items) {
      if (item.state !== "error" || !item.retryable) continue;
      item.state = "waiting";
      item.message = "";
      item.retryable = false;
    }
    runBatch();
  });
  $("clear-results").addEventListener("click", () => {
    if (batch) for (const item of batch.items) item.token = "";
    batch = null;
    renderAll();
  });

  $("language").value = locale;
  setLanguage();
})();
