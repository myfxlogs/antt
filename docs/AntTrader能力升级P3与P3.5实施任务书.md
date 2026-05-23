# AntTrader 能力升级：P3 与 P3.5 实施任务书（策略实验 + Regime 闭环）

> **依据**：母方案 §11、§12、§15.1–§15.2、§17.2  
> **关联**：[任务总览与执行顺序](./AntTrader能力升级任务总览与执行顺序.md)

---

## 1. 目标

- **P3**：策略实验从「批量任务列表」升级为**可视化优化流水线**（阶段进度、评分、排名、候选跳转回测、提升草稿/模板版本）。  
- **P3.5**：**Regime** 成为 IDE、回测、实验、调度健康与 AI 上下文的**统一语言**（快照可追溯、检测失败中性分、不触发交易、不绕过 RiskEngine）。

---

## 2. 先决条件

- **P2** 回测详情与可复现字段可用；候选可关联到 `BacktestRun`。  
- **P2.5** `RiskDecision` 与调度前门语言清晰。  
- 长任务：**Job + SSE**（或 Connect Stream），阶段名与 payload 版本与文档一致。

---

## 3. P3 任务清单

### 3.1 实验主路径

- [x] 实现母方案 §11.2 流水线：基础策略 → 账户/品种/周期/窗口 → 参数空间 → Regime 检测 → 批量回测 → 多因子评分 → 排名 → 提升草稿/模板版本（首期：`StrategyExperimentWorker` + 实验页表单/候选表/晋升草稿）。

### 3.2 Job 阶段与事件

- [x] 固定阶段枚举：`expand_space`、`regime_detect`、`candidate_enqueue`、`candidate_running`、`candidate_scored`、`ranking`、`completed`、`failed`、`cancelled`（母方案 §11.3）；经 **Connect `JobService.SubscribeJob`** 推送（见 `docs/P3与P3.5-策略实验与Regime闭环落地说明.md`）。  
- [x] 流式 `JobEvent.payload` 带 `payload_schema_version`、`phase`、`candidate_index` / `candidate_total` 等（与 §11.3 对齐；历史别名 `backtest_running` 见落地说明「弃用别名」）。

### 3.3 候选评分展示

- [x] 每候选展示综合分、等级、Regime Fit、参数摘要、推荐动作；**分项展开**（`score_components` 各键）与 **跳转回测**（模板页 `runId` 深链）；**评分只在服务端计算**。

### 3.4 LLM 多轮优化边界

- [x] 按母方案 §11.5 L1–L4 分级能力；L3+ 须 Job + SSE 与配额；**不得**直接发布模板、启用调度或下单。（落地：`docs/P3-LLM策略优化能力分级与门禁.md`；`AICodeAssistService` 系统提示词门禁 + `ReviseCode` 指令长度上限；IDE / CodeAssist 产品提示。）

### 3.5 取消与追溯

- [x] 用户取消后 Worker 在候选循环边界检测 `CANCELLED`，不再处理后续候选；评分公式版本见候选 `score_components.score_version`（母方案 §11.6 可追溯部分）。

---

## 4. P3.5 任务清单（Regime）

### 4.1 使用场景落地

- [x] **实验**：`detected_regime_snapshot_json` + 实验页卡片；**回测窗口快照**见 P2 字段；**实验 `regime_fit`** 在评分与候选表展示。  
- [x] **IDE / 调度健康 / AI prompt / Agent 只读**：策略 IDE 只读 Regime 卡 + L1 修订指令可选附加 Regime JSON；`scheduleHealthApi` 映射 `market_regime` 供调度健康弹窗；系统 AI 页引导至市场状态页；Agent 只读 Connect 面见 `docs/P3.5-Agent与Regime只读查询约定.md`。

### 4.2 DetectedRegimeSnapshot

- [x] 字段与 `ExperimentRegimeOutcome` / 母方案 §12.3 对齐；含 `skipped` / `skipReason`；**前端只展示**。

### 4.3 产品边界

- [x] Regime 不直接触发交易、不绕过 RiskEngine；检测失败或跳过时实验继续、`regime_fit` 中性分（母方案 §12.4；见 `strategy_experiment_worker` + `RegimeFitQDStyle`）。实验页增加**边界提示**文案。

---

## 5. 怎么做（实施要点）

| 步骤 | 说明 |
|------|------|
| 契约优先 | 实验 Job 阶段与 Regime 快照结构先写入 proto + 本文/母方案，再改 worker 与消费者。 |
| 与 P2 联动 | 候选跳转回测详情依赖 P2 详情页与 `reproducibility_key` 等字段。 |
| 与风控联动 | 提升为草稿/模板仍须满足模板级与后续调度前门（母方案 §4.3.4）。 |
| 测试 | 实验：阶段事件、取消、评分、排序；Regime：快照字段、失败中性分。 |

---

## 6. 验收标准

- 母方案 §11.6、§12.5。  
- 总验收 **A5**（实验）、**A6**（Regime）。

---

## 7. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：P3 + P3.5 合并任务书。 |
| 2026-05-06 | 首期代码对齐：实验 Worker 阶段与 Job payload、实验页流水线 Steps/分项/回测深链；落地说明见 `docs/P3与P3.5-策略实验与Regime闭环落地说明.md`。§3.4 与 §4.1 余项仍列后续。 |
| 2026-05-06 | 闭合 §3.4 / §4.1：`scheduleHealth` 前端映射 `marketRegime`；IDE Regime 卡与 L1 提示；CodeAssist/SystemAI 提示；`codeAssistLLMGates` + `ReviseCode` 指令上限；`docs/P3-LLM策略优化能力分级与门禁.md`、`docs/P3.5-Agent与Regime只读查询约定.md`。 |
