# codex-pat

[CLIProxyAPI](https://github.com/router-for-me/CLIProxyAPI)（CPA）的原生插件，
用于导入 Codex Personal Access Token（PAT）并将其作为 CPA 凭据管理。

[English](README.md)

## 职责边界

插件只负责凭据这一件事：向 Codex Auth API 校验 PAT，解析其对应的账号身份，
写入 CPA 可直接使用的原生 Codex 凭据文件。此后的模型发现、调度、协议转换、
请求执行仍全部属于 CPA，不受本插件影响。

由此带来几点需要事先说明的结论：

- 它不是 OpenAI API Key Provider。token 必须是以 `at-` 开头的 Codex PAT。
- 它不实现任何模型执行器。若 CPA 无法提供某个 Codex 模型，原因不在插件。
- 它只暴露 `auth_provider` 和 `management_api` 两个 SDK 接口，没有其它。

## 环境要求

- v0.2.0 支持 CPA v8.0.33 起的 v8 系列。详细验证范围见[版本兼容性](#版本兼容性)。
- 与 CPA 的操作系统**和**架构均一致的发布库。

| 平台 | 发布 zip 中的动态库 |
|---|---|
| Linux amd64、arm64 | `codex-pat.so` |
| macOS amd64、arm64 | `codex-pat.dylib` |
| Windows amd64、arm64 | `codex-pat.dll` |

从 v0.1.8 起提供 Intel macOS 和 Windows ARM64 安装包。Linux 产物以
manylinux2014 为基线，发布校验要求 GLIBC 符号版本不高于 2.17。

## 安装

若 `codex-pat` 已在 CPA Plugins Store 上架，优先从商店安装并直接跳到第 3 步。

1. **下载并校验。** 从最新 GitHub Release 取得对应平台的 zip，用
   `checksums.txt` 校验。

2. **安装动态库。** 把 zip 中唯一的动态库解压到 CPA 的插件目录。如果该路径上
   已有被 CPA 加载的库，先停止 CPA。

3. **配置 CPA。**

   ```yaml
   remote-management:
     allow-remote: false
     secret-key: "请替换为高强度管理密钥"

   plugins:
     enabled: true
     configs:
       codex-pat:
         enabled: true
         store:
           version: "0.2.0"
   ```

4. **确认注册。** 启动 CPA，在 `GET /v8/management/plugins` 中确认 `codex-pat`
   已注册且实际启用。

5. **导入 token。** 打开管理页面，填入 CPA 管理密钥并粘贴 PAT：

   ```text
   http://127.0.0.1:8317/v0/resource/plugins/codex-pat/manage
   ```

## 凭据管理

输入管理密钥解锁。页面默认隐藏账号身份，退出隐私模式后可按邮箱、工作区、文件名或套餐搜索。锁定会清除列表、密钥和当前队列。页面支持简体中文和英文。

- 每行粘贴一个 PAT，每批最多 100 个不同的 PAT。页面去重并逐个处理，遇到限流会暂停。暂停和取消只影响后续操作。需要重试的 PAT 暂留在本页内存中，操作结束后请清除结果或锁定页面。
- 可校验全部或选中项，也可选中凭据后启用、停用或确认删除。删除会移除 CPA 本地文件，无法吊销上游 PAT。
- 相同用户和工作区再次导入时，保留原文件名、合法的 CPA 配置及手动停用状态。新文件名只包含前缀和身份哈希。旧版已禁用的凭据若缺少停用原因，验证成功后仍需手动启用。
- “验证状态”展示上一次身份校验结果。“已加载”表示 CPA 已同步文件，模型可用性仍需单独确认。长时间等待同步或出现部分结果时，请刷新并检查 CPA。

避免同时在其他客户端编辑同一份凭据。CPA 保存回调不支持条件写入。插件会在写入前核对已有文件，并在暂存失败时尝试恢复。若发生冲突、同步超时或无法确认恢复，先检查文件和 CPA 状态再决定是否重试。

若 CPA 在暂存期间退出，首次导入可以重试。覆盖已有凭据时中断会留下带 `pat_replacing` 标记的暂存文件，插件将拒绝直接覆盖。请先从可信备份恢复原凭据，保留原有设置和停用状态后再重试。

### 校验需要联网

导入和重新校验各会向 Codex Auth API（`auth.openai.com/api/accounts`，可用
`CODEX_AUTHAPI_BASE_URL` 覆盖）发起一次 HTTPS 请求，用于确认 token 并取回要写
入凭据文件的 account ID、套餐类型和邮箱。因此这两个操作可能因与 token 无关的
原因失败——该端点可能限流或暂时不可用，此时错误会标记为可重试，重新导入即可。

这是插件产生的唯一出站流量。真实模型请求上的限流由 CPA 负责，不会到达插件。

错误响应形如 `{"error": {"code", "message", "retryable"}}`，且在构造上即已
脱敏：任何错误路径都不包含 token 或上游响应体。

### HTTP 接口

管理页面本身就是这几个接口的客户端。它们接受 CPA 管理密钥，也可以直接调用。

| 方法 | 路径 | 用途 |
|---|---|---|
| `POST` | `/v0/management/plugins/codex-pat/import` | 导入 PAT，请求体 `{"pat": "at-..."}` |
| `GET` | `/v0/management/plugins/codex-pat/status` | 列出插件持有的凭据及其状态 |
| `POST` | `/v0/management/plugins/codex-pat/revalidate` | 重新校验单份凭据，请求体 `{"auth_index": "..."}` |

导入返回 `data.action`（`created`、`updated`、`unchanged`）。仅更新校验时间属于 `unchanged`。状态列表返回 `data.accounts` 和 `data.partial`，每项分别提供 `validation_state` 和 `readiness`。

反向代理还需放行 CPA 内置的 `PATCH /v8/management/credentials/status` 和 `DELETE /v8/management/credentials?name=…`。插件自定义接口与资源路径仍保留 `/v0`。

## 运维与安全

**信任模型。** CPA 原生插件是进程内受信任代码，不是沙箱扩展。安装一个插件等于
把 CPA 拥有的一切权限交给它。

**token 的存放位置。** PAT 以 `access_token` 形式保存在 CPA auth 目录下以
`codex-pat-` 为前缀的文件中。任何能读取该目录的主体都能读到 token，这一范围
还包括主机的配置、备份、日志和崩溃转储。

**使用习惯。** 不要把 PAT 放进 URL、命令行参数、Issue、聊天记录或未脱敏日志。
除非另有独立网络安全层防护，管理接口应只绑定本机。

**`CODEX_AUTHAPI_BASE_URL`。** 设置后，校验请求会以 Bearer PAT 发往该地址。
只能指向你自己运维的端点。

**禁用不等于吊销。** 禁用插件不会删除已导入的 auth 文件，它们仍然可用。若某些
凭据必须停止工作，应在移除插件前通过 CPA 管理接口删除。

**命名空间冲突。** 对于 CPA auth manager 未注册的文件，auth callback 无法把
语法错误的 JSON 交给插件，因此插件无法检测这类冲突（已在 CPA v7.2.102 与
v7.2.103 上验证）。不要手动创建 `codex-pat-` 前缀的文件；已存在的无效文件请先
移走再导入。

## 版本兼容性

v0.2.0 基于 CPA v8.1.27 SDK 构建，使用原生 ABI 1 和 RPC schema 1。Linux amd64 使用假凭据验证了 CPA v8.0.33、v8.1.25 和 v8.1.27 的升级及凭据生命周期。六个平台各自运行原生发布检查。

v8.0.0 已有相关 HTTP 接口，但保存时可能改写暂存文件的禁用标记。v8.0.26 和 v8.0.32 在相对 auth 目录下出现同步超时。v8.0.33 包含[上游相对路径修复](https://github.com/router-for-me/CLIProxyAPI/commit/a7608a8a2573b68ff1ecb9ec1ba98855637f6ba8)。插件不提供旧接口回退或按版本切换的保存策略。

## 升级、回滚与移除

以下流程由两条 host 行为决定：覆盖已加载路径上的字节不会重新加载原生代码；
CPA 启动时可能删除未被选中的版本化插件文件。

**升级**

1. 把当前产物复制到所有 CPA 插件发现目录之外。这就是回滚副本，必须放在发现
   目录之外才能在启动清理中留存。
2. 停止 CPA。
3. 安装新的版本化产物，更新 `store.version`。
4. 重启，确认注册状态，并发起一次模型请求。

**回滚** 重新安装备份的旧版动态库，恢复原版本固定值并重启。v0.1.8 的已有 PAT 文件无需改名。

**移除。** 先在插件仍启用的状态下通过 CPA 管理接口删除插件持有的凭据，再禁用
插件、重启 CPA、删除动态库。

## 开发

需要 Go 1.26、CGO 和本机 C 工具链。发布产物固定使用官方 CPA v8.1.27 二进制
记录的精确 Go 1.26.10 工具链。

```bash
make check
```

执行格式化、单元测试、release 测试、vet、模块校验、本机动态库构建和 ABI 检查。
注册测试覆盖 host schema 1、6、10、13 以及一个更大的假设值，同时保留对格式错误和
零值的拒绝行为。

```bash
make integration CPA_SOURCE=../CLIProxyAPI
# Alternatively, supply the CPA binary and the previous plugin.
make integration CPA_BIN=/path/to/cli-proxy-api CODEX_PAT_PREVIOUS_PLUGIN=/path/to/codex-pat-v0.1.8.so
```

默认从本地 Git 标签 `v0.1.8` 构建旧插件。在 Linux/amd64 上，针对干净的 CPA v8.1.27 源码检出，用伪 PAT 运行完整生命
周期。既不访问 OpenAI，也不使用任何真实账号。

发布维护者另外使用 `make package` 打包当前本机目标，并在收齐六个原生 runner
的产物后运行 `make verify-release`。

## 问题反馈

在 GitHub Issues 提交可复现问题，附上 CPA 版本、插件版本、操作系统、架构和
脱敏后的报错信息。不要附带凭据、auth 文件内容、管理密钥、完整账号 ID 或原始
日志。

采用 [MIT License](LICENSE)。
