# P4：Agent / MCP 工具目录与 Scope 约定

> **依据**：`docs/AntTrader能力升级P4实施任务书.md`、母方案 §13.3–§13.5  
> **Connect 服务**：`AgentTokenService`（`CreateAgentToken`、`ListAgentTokens`、`RevokeAgentToken`、`ListAgentAuditLogs`、`GetAgentCapabilities`）  
> **鉴权**：HTTP `Authorization: Bearer agt_…`；经 `AuthInterceptor` 校验哈希、写 `agent_audit_logs`（Unary，**不记录**明文密钥与完整策略代码；`request_hash` 实现为 **SHA256(Connect procedure)**）。

---

## 1. Scope 语义（R / B / W / AI / T）

| Scope | 含义 | 首期 |
|-------|------|------|
| **R** | 读行情、读模板元数据、读实验/回测结果等只读路径 | 默认勾选 |
| **B** | 回测启动、实验提交等「异步 Job + SSE」写路径 | 可选 |
| **W** | 策略草稿校验/写相关 Unary（不含发布模板、不含调度实盘） | 可选 |
| **AI** | 与 Unary AI 辅助一致的能力边界（不得发布/调度/下单） | 可选 |
| **T** | 泛交易/实盘意图 | **默认不开放**：`NormalizeAgentScopes` 与 `GetAgentCapabilities` 均不授予 |

**Bearer `agt_…` 的 Connect 拒绝面（硬编码）**：含 `TradingService`、`AutoTradingService`、`Admin*Service`、`AgentTokenService`、`AuthService` 的 procedure 一律 **PermissionDenied**（令牌不能自举、不能改账户、不能走交易 RPC）。

---

## 2. MCP 工具目录（首期）

| 工具 ID | 所需 scope（典型） | 写状态 | 长任务 | 交易风险 | Connect 映射提示 | 审计字段 |
|---------|-------------------|--------|--------|----------|------------------|----------|
| `market.get_kline` | R | 否 | 否 | 否 | `MarketService` K 线类 | `tool_name`、`scope_used`、`request_hash`、`status`、`error_code`、`duration_ms` |
| `market.detect_regime` | R | 否 | 否 | 否 | `MarketRegimeService.DetectMarketRegime` | 同上 |
| `strategy.list_templates` | R | 否 | 否 | 否 | `StrategyService` 列表 | 同上 |
| `strategy.get_template` | R | 否 | 否 | 否 | `StrategyService.Get` | 同上 |
| `strategy.validate_draft` | W | 否 | 否 | 否 | `StrategyIdeService` / `ValidateStrategyExtended` | 同上 |
| `backtest.start_run` | B | 是（提交 Job） | **是**（`JobService.SubscribeJob` + SSE） | 否（回测域） | `PythonStrategyService` 启动回测 | 同上 |
| `backtest.get_result` | R | 否 | 否 | 否 | `PythonStrategyService` 读回测结果 | 同上 |
| `experiment.submit` | B | 是 | **是** | 否（晋升仍走模板/风控前门） | `StrategyExperimentService` + Job/SSE | 同上 |
| `experiment.get_candidates` | R | 否 | 否 | 否 | `StrategyExperimentService.ListExperimentCandidates` | 同上 |

账户/品种/周期须与令牌上的 `account_allowlist`、`symbol_allowlist`（非空时）一致；完整字段名以各 RPC 的 `.proto` 为准。以下为 **JSON 体示意**（Connect JSON 编码）：

| 工具 ID | 请求体示意 |
|---------|------------|
| `market.get_kline` | `{"accountId":"…","symbol":"EURUSD","timeframe":"H1","from":"","to":"","count":200}`（对应 `GetKlinesRequest`） |
| `market.detect_regime` | `DetectMarketRegimeRequest`：`accountId`、`symbol`、`timeframe`、**必填 `modelId`**（用户自有规则模型 UUID）等 |
| `strategy.list_templates` | 列表分页/过滤见 `StrategyService` 对应 Request message |
| `strategy.get_template` | 主键查询，如 `templateId`（以 proto 字段名为准） |
| `strategy.validate_draft` | `StrategyIdeService` 校验：草稿源码与元数据字段 |
| `backtest.start_run` | `PythonStrategyService` 启动回测：`accountId`、`templateId`、参数快照等 |
| `backtest.get_result` | 回测 run 标识与结果读取字段 |
| `experiment.submit` | `StrategyExperimentService` 提交：策略版本、数据窗口等 |
| `experiment.get_candidates` | `ListExperimentCandidates` 的过滤与分页字段 |

---

## 3. 审计字段与禁止项（§13.5）

- **必须**：`agent_token_id`、`user_id`、`tool_name`、`scope_used`、`request_hash`、`status`（`ok`/`error`）、`error_code`、`duration_ms`、`created_at`（及历史列 `rpc_service`/`rpc_method`/`scope` 兼容）。  
- **禁止**：明文 `agt_` 二次入库、用户密码、完整策略源码大段落库（Unary 审计仅 procedure 指纹 + 元数据）。

---

## 4. 前端入口

- `/ai/agent-tokens`：创建/撤销令牌、scope 与 allowlist。  
- `/ai/mcp-tools`：工具目录表。  
- `/ai/agent-audit`：`ListAgentAuditLogs` 只读查询。

---

## 5. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：与 P4 任务书 3.3–3.5 及 `AgentTokenService` 实现对齐。 |
