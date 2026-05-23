# Connect 错误映射与诊断信息（WP2.3）

> **定位**：落实 **[项目用户体验与工程化落地计划.md](../未完成/项目用户体验与工程化落地计划.md)** WP2.3 与专项 **§5.3、§15.2–§15.3**——统一 Connect 业务错误在浏览器侧的 **标题 + 可执行提示**，并提供 **一键复制诊断包** 供排障与工单。

## 1. 代码入口

| 能力 | 路径 |
|------|------|
| Connect 码 → i18n 键与摘要行 | `frontend/src/utils/connectErrorMap.ts`（`mapConnectErrorToUserAction`） |
| 诊断纯文本 | `frontend/src/utils/diagnostics.ts`（`buildDiagnosticClipboardText`、`extractJobLikeId`） |
| 全局拦截与 UI | `frontend/src/client/transport.ts`（`notification.error` + 复制按钮） |
| 页面级 `getErrorMessage` | `frontend/src/utils/error.ts` | 对 **`ConnectError`** 优先走 **`mapConnectErrorToUserAction`**，与拦截器文案一致（toast / `showError` 等） |

## 2. 诊断包字段（稳定、可扩展）

当前包含：`anttrader_ui_mode`、`time`（ISO8601）、`api_base`、`procedure`（若可解析）、`connect_code`、`message`；若响应头存在 **`x-request-id` / `X-Request-Id`** 则附带 `request_id`；若正文中出现 **UUID 形态** 则附带 `id_uuid_hint`（便于对齐 Job/Run）。

## 3. 与专项的关系

- **§5.3**：用户可见文案以 i18n 的 `errors.connect.titles.*` / `hints.*` 为主，服务端 `rawMessage` 作为摘要行展示。
- **§15.3**：复制包为「版本/时间/API/过程/码/消息/可选 id」的最小集合；后续可在不破坏字段名的前提下追加 `build_id` 等。

## 4. 修订

| 日期 | 说明 |
|------|------|
| 2026-05-05 | 初版：映射表、诊断字段、与 transport 收敛说明。 |
| 2026-05-05 | 补充：`getErrorMessage` 对 `ConnectError` 与 `mapConnectErrorToUserAction` 对齐。 |
