# AntTrader 能力升级：P4 实施任务书（Agent / MCP 产品化）

> **依据**：母方案 §13、§15.1–§15.2、§17.2–§17.3  
> **关联**：[任务总览与执行顺序](./AntTrader能力升级任务总览与执行顺序.md)

---

## 1. 目标

让外部 AI 工具（Codex、Cursor、Claude 等）在 **scope 与审计** 前提下安全使用 AntTrader 的行情、策略、回测与实验能力；**默认不具备交易能力**；长任务与母架构一致（Job + SSE / Connect Stream）。

---

## 2. 先决条件

- **P2** 回测结果可读；**P3** 实验与阶段事件稳定（Agent 触发实验依赖明确契约）。  
- 纲领：`docs/过时文档/接口与数据流架构约定.md` — SSE 鉴权、禁止伪流式轮询等。

---

## 3. 任务清单

### 3.1 产品入口

- [x] 路由或整合：`/ai/agent-tokens`、`/ai/mcp-tools`、`/ai/agent-audit`（母方案 §13.2）。

### 3.2 AgentToken 模型与生命周期

- [x] 字段：id、name、scopes、`paper_only`、账户/品种 allowlist、速率、过期、最近使用、撤销时间等（母方案 §13.3）。  
- [x] Connect 服务候选：`AgentTokenService` — `CreateAgentToken`、`ListAgentTokens`、`RevokeAgentToken`、`ListAgentAuditLogs`（母方案 §15.1）。

### 3.3 Scope 与默认安全

- [x] 实现 R / B / W / T scope 语义表（母方案 §13.3）；**首阶段 T 默认不开放**。

### 3.4 MCP 工具目录（首期）

- [x] 工具列表：`market.get_kline`、`market.detect_regime`、`strategy.list_templates`、`strategy.get_template`、`strategy.validate_draft`、`backtest.start_run`、`backtest.get_result`、`experiment.submit`、`experiment.get_candidates`（母方案 §13.4）。  
- [x] 每个工具文档化：所需 scope、是否写、是否长任务、是否可能影响交易、参数示例、审计字段。

### 3.5 审计

- [x] 审计字段：agent_token_id、user_id、tool_name、scope_used、request_hash、status、error_code、duration_ms、created_at（母方案 §13.5）。  
- [x] **禁止**记录明文密钥、完整账户密码、非必要的完整策略代码。

---

## 4. 怎么做（实施要点）

| 步骤 | 说明 |
|------|------|
| Proto 先行 | `AgentToken`、`AgentAuditLog` 等与 §15.2 对齐后再实现存储与 RPC。 |
| 网关 | Agent 请求经统一网关鉴权、scope 校验、速率限制、写操作审计。 |
| 长任务 | `backtest.start_run`、`experiment.submit` 等返回 job 句柄 + SSE/流订阅；不新增 REST 批量轮询。 |
| 与 RiskEngine | 任何接近交易的能力须后端校验；Agent 不得绕过（母方案 §4.3.4）。 |

---

## 5. 验收标准

- 母方案 §13.6。  
- 总验收 **A7**、**A8**、**A9**（长任务路径）。

---

## 6. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：P4 任务书。 |
| 2026-05-06 | 落地完成：路由、AgentTokenService、迁移 072、审计拦截器、`docs/P4-Agent与MCP工具目录与Scope约定.md`。 |
