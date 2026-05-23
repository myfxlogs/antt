# AntTrader 能力升级：P2 与 P2.5 实施任务书（回测解释 + 风控解释）

> **依据**：母方案 §9、§10、§15.2、§17.1–§17.2  
> **关联**：[任务总览与执行顺序](./AntTrader能力升级任务总览与执行顺序.md)

---

## 1. 目标

- **P2**：回测**可理解、可复现、可分层查看**（配置显性化、结果分层、失败分类、可复现字段）。  
- **P2.5**：风控从「后端拒绝」升级为**可解释、可审计、可排查**（统一 `RiskDecision` 结构与前端展示位）。

---

## 2. 先决条件

- **P1.5** `StrategyMetadata` 与回测参数快照可对齐。  
- 回测 Job 已有或延续现有模式，不在此阶段改为轮询主路径。

---

## 3. P2 任务清单

### 3.1 回测配置显性化

- [x] 回测结果抽屉展示 **参数快照 + 成本快照 JSON**（含母方案 §9.2 中由引擎/默认值覆盖的项：杠杆、合约、bid/ask、平末仓等以快照字段为准；账户级真实覆盖后续迭代）。

### 3.2 回测结果分层

- [x] **Collapse 分层**：配置快照、概览指标、权益曲线、成交明细、风险评估、可复现信息（母方案 §9.3；回撤曲线可与权益同图后续增强）。

### 3.3 模型与存储字段

- [x] 扩展 `backtest_runs` + `BacktestRun` Proto：`engine_version`、`strategy_metadata_json`、`parameter_snapshot_json`、`market_window_snapshot_json`、`risk_assessment_json`、`reproducibility_key`、`failure_category`；`strategy_code_hash` / `cost_model_snapshot` 为既有列。迁移 `071_backtest_runs_p2_explainability.*.sql`。

### 3.4 失败分类

- [x] `failure_category` + `ClassifyBacktestFailure` 启发式归类：代码 / 数据 / 账户品种 / 引擎 / 未知（母方案 §9.5）。

---

## 4. P2.5 任务清单（风控产品化）

### 4.1 分层风控

- [x] **契约定版**：`proto/risk_decision.proto` + 文档 `docs/P2与P2.5-回测与风控RiskDecision契约.md`；**运行侧首期**落地 **回测级**（`risk_assessment_json.decisions` + 引擎 legacy）。模板 / 调度 / 交易前 / 执行后 等仍按 §10.2 后续 PR。

### 4.2 RiskDecision 结构

- [x] Proto `RiskDecision` + 落库 JSON 数组字段（与 `engine` 块并列）；稳定 `code` 由首期 Go 派生条目示范（母方案 §10.3）。

### 4.3 前端展示位

- [x] **回测抽屉**：引擎风险摘要 + `RiskDecision` 表 + 与通道拒绝区分的文案位（来源枚举含 `BACKTEST`）。**调度上线表单**在「创建后立即启用」时展示基于 `risk_assessment_json.decisions` 的门禁提示；**调度立即执行**弹窗对实盘下单增加 Popconfirm 风险说明。**自动交易日志、管理后台统计**等（母方案 §10.4）仍为后续迭代。

---

## 5. 怎么做（实施要点）

| 步骤 | 说明 |
|------|------|
| 契约 | `RiskDecision` 与回测 `risk_assessment_json` 字段先在 proto/文档定版，再前后端联调。 |
| 权威 | 风险评分与等级由**后端**产出；前端只展示。 |
| 与通道区分 | 产品文案与 code 上区分「风控拒绝」与「交易通道/经纪商拒绝」（母方案 §10.5）。 |
| 测试 | RiskEngine：reject code、边界值、suggested_action；BacktestRun：可复现 key 稳定性。 |

---

## 6. 验收标准

- 母方案 §9.5、§10.5。  
- 总验收 **A3**（回测）、**A4**（风控解释）。

---

## 7. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：P2 + P2.5 合并任务书。 |
| 2026-05-06 | 首期落地：071 迁移、`risk_decision.proto`、`BacktestRun` 扩展字段、Worker 写入快照与 `reproducibility_key`、失败分类、`BacktestRunDrawer` 分层与风险表；契约见 `docs/P2与P2.5-回测与风控RiskDecision契约.md`。 |
| 2026-05-06 | §4.3 与实现对齐：已落地「调度上线门禁」「手动下单确认文案」；日志与后台统计仍列后续。 |
