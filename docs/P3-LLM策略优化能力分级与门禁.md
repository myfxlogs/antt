# P3：LLM 策略优化能力分级（L1–L4）与门禁

> **依据**：母方案 §11.5、`docs/AntTrader能力升级P3与P3.5实施任务书.md` §3.4  
> **栈约定**：L3+ 多轮/长任务须 **Job + Connect/SSE 流**；**禁止**由单次 Unary LLM 直接发布模板、启用调度或下实盘单。

---

## 1. 能力分级（产品语义）

| 级别 | 形态 | 典型入口 | 配额与审计 |
|------|------|----------|------------|
| **L1** | 同步 Unary，短上下文，单轮改写 | `CodeAssistService.ReviseCode`、策略 IDE「AI 修订」 | 受 AI Provider 角色 `deep` 与指令长度上限约束；系统提示词强制「仅输出策略代码」 |
| **L2** | 同步 Unary，只读解释 | `CodeAssistService.ExplainCode` | 使用 `quick`/`deep` 角色；禁止代码块外泄为可执行下单指令 |
| **L3** | 异步 Job + **SSE/流**（多轮、意图/辩论） | 辩论台 Debate v2（`advance`/`chat` Job + SSE） | 须 `stream_token` 与 Job 归属校验；进度不以轮询为主路径 |
| **L4** | 预留：跨会话批量、配额治理、与实验 Worker 深度耦合的优化流水线 | 当前以 **策略实验 Worker + `JobService.SubscribeJob`** 承担批量非 LLM 路径；若未来接入 LLM 多轮优化须落 L3+ 栈 |

---

## 2. 硬门禁（全体 LLM 相关 Unary）

在 `AICodeAssistService` 系统侧追加固定约束（实现见 `ai_code_assist_service.go`）：

- 不得唆使用户或系统**发布模板**、**启用调度**、**下实盘单**；仅允许策略代码/解释文本产出。
- `ReviseCode` 的 `instruction` 在 Connect 层限制最大长度（防止滥用与提示注入膨胀）。

---

## 3. 与 Regime / 实验的关系

- **Regime 快照**可作为 **只读上下文**拼入 IDE 的修订指令前缀（前端拼接 JSON 摘要），不改变 L1 分级；模型仍不得据此触发交易。
- **实验晋升草稿**（`PromoteCandidateToDraft`）不走 LLM；与 §11.5「不得直接发布」一致。

---

## 4. 运维与扩展

- 若新增「LLM 驱动实验优化」Unary RPC，须先在本文件与任务书论证其仍为 L1/L2，否则应拆为 Job+流并纳入 L3。
