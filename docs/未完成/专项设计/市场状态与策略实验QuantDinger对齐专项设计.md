# 市场状态与策略实验（QuantDinger 对齐）专项设计

> **文档状态**：进行中（2026-05-06）。  
> **目标**：在遵守 **`docs/接口与数据流架构约定.md`** 的前提下，将 AntTrader 中「市场状态」的**运用方式**与参考项目 **QuantDinger / QuantDinger-Vue**（指标 IDE 实验流）对齐：**流水线可见性、自动检测与评分/上下文闭环、可演进至 LLM 阶段**。  
> **实施顺序**：以本文档为实施依据 → 修订 `.proto` 与关联专项段落 → 再改后端/前端；禁止未更文档即扩大对外契约。

### 产品决策（2026-05-06）

- **策略实验评分路径**：与 QuantDinger **`ExperimentRunnerService` + `StrategyScoringService`** 语义对齐——**`regime_fit` 仅由服务端自动检测结果驱动**；检测所用 **账户 / 品种 / 周期 / 时间区间** 与**该次候选回测**一致（同窗同源）。  
- **原 `market_regime_ref`（表单手选 + 置信度 → `RegimeFitFromParams`）**：**不再参与 `regime_fit` 与总分**；可保留字段仅作**历史实验只读展示**或后续移除 UI，避免与 QD 单叙事冲突。  
- **「100% 对齐」**：仅指**语义与主路径**对齐；**不承诺**与 QD 在语言栈、regime 枚举字面、分项键名、权重小数、LLM 实现等上**字节级一致**（见 **§6.3**）。

---

## 1. 对齐目标（可对标的「运用」）

参考 **QuantDinger-Vue** `indicator-ide` 实验体验，对齐以下能力（按优先级）：

| 维度 | QuantDinger 行为摘要 | AntTrader 对齐目标 |
|------|----------------------|-------------------|
| **流水线位置** | 多轮优化前存在 **regime 阶段**（SSE `kind === 'regime'`），用户可见「检测中 → 就绪」 | 策略实验 Job 在**进入批量回测前**具备可选的 **regime 阶段**；事件流中可区分阶段，而非仅 `expand_space` / `backtest_running` |
| **检测来源** | 服务端检测，结果进入 `experimentResult.regime`（含 confidence、features、segments） | **服务端** `DetectMarketRegime`；每实验一次检测，结果写入 **`detected_regime_snapshot`**（见 §5），与回测同窗 |
| **评分** | `regimeFitScore` 由**检测到的 `regime` + 回测分项**映射；总分含固定权重项 | **`regime_fit` 仅以自动检测为准**（见 **§6**、文首**产品决策**）；与 QD 一样**不做**「手选 vs 自动」双源合并 |
| **上下文消费** | `experimentPromptHint`：把 regime + 策略族写入 **LLM 优化提示** | **P2**：当实验路径接入 **LLM 多轮**（见 **`docs/已完成/策略实验与评分专项设计.md`**）时，将 **结构化 regime 摘要** 注入 CodeAssist / 辩论 Job 的受控上下文（须符合 Agent 边界文档），**禁止** LLM 直连交易 |
| **Agent 面（远期）** | Token scope 含 regime jobs | 与 **`docs/未完成/专项设计/Agent-Gateway-专项设计.md`**、MCP 专项协同：**只读检测 + 受控 scope** 暴露工具，不新增 REST 资源面 |

**非目标（本文档不扩大范围）**：

- 不以对齐为由新增 **WebSocket** 或 **REST CRUD** 业务能力面。  
- 不把市场状态检测改为**前端计算**。  
- 不将 regime 结论**自动**用于实盘下单或绕过 RiskEngine。  
- 不以「对齐 QuantDinger」为名扩展非 MT 实盘交易所接入。

---

## 2. 现状与差距（基线）

**已具备（可视为已部分对齐）**：

- **Connect**：`MarketRegimeService.DetectMarketRegime`、模型与指标配置、结果落库；前端独立页与指标页。  
- **策略实验（现状，待迁移）**：`SubmitStrategyExperiment` 可选 `market_regime` → `market_regime_ref`；工作器 `RegimeFitFromParams` → `score_components.regime_fit`（**将按文首决策改为仅自动检测驱动**）。  
- **调度健康**：`GetScheduleHealth` 附带 `MarketRegimeInfo`（切换、策略适配说明、漂移提示）；前端 `ScheduleHealthModal` 展示。

**差距（与 QuantDinger 指标 IDE 实验流相比）**：

1. **实验主路径未内置「regime 阶段」**：工作器从 `expand_space` 直接进入逐候选回测，无「先检测再跑」的显式阶段与对应 Job 事件语义。  
2. **自动检测未纳入实验主路径**：当前 **`regime_fit` 依赖手选**；**未**在每实验开始时调用 `DetectMarketRegime` 并将完整输出写入快照、亦未与回测区间强制对齐。  
3. **Job 事件 payload 未结构化**：`JobEvent` 虽有 `payload` 字段，实验路径未稳定写入 `phase=regime` 等 JSON；前端列表仅展示 `type/stage/message`。  
4. **LLM 阶段**：尚无与 QD `experimentPromptHint` 等价的、**把 regime 注入策略优化提示**的闭环（与 `search_method=llm_round` 等后续能力绑定）。

---

## 3. 总体方案概述

在**不改变**「评分在后端、前端不判市」的前提下，以 **QuantDinger 单叙事** 为主：

```text
自动检测（每实验一次）    detected_regime_snapshot ——→ regime_fit + 总分权重 + 结果展示 + 未来 LLM
        +
流水线阶段              Job 事件 stage + payload.phase=regime
        +
market_regime_ref        仅历史只读或移除 UI，不参与评分（与文首产品决策一致）
```

- **阶段对齐**：在 `StrategyExperimentWorker.runExperiment` 内，于「展开参数空间之后、创建第一个回测之前」执行 **regime_detect**（失败策略见 §7）。  
- **同窗对齐**：检测请求的 **symbol / timeframe / 时间范围** 与该实验各候选 **CreatePending 回测** 所用区间**一致**（对齐 QD `detect_regime` 与 `run_strategy_snapshot` 共用 `_parse_dates` 的语义）。  
- **特征对齐**：`Connect DetectMarketRegime` 与 **策略实验 Worker** 共用 **`internal/regime`**（`DetectRegimeFeatures` + 内置指标包），**`features` JSON 与 Connect 路径完全一致**；K 线行经 `[]regime.Bar` 适配（字段与 `service.KlineResponse` 一致）。  
- **数据对齐**：自动检测产出与 **`docs/未完成/专项设计/市场状态与K线缓存专项设计.md`** §4 字段集合一致（至少 `regime`、`confidence`、`features`、`segments`、`strategy_families`、`model_version`、`data_range` 子集）。  
- **传输对齐**：阶段进度与摘要通过 **既有 Job + SSE** 推送；事件 `payload` 使用 **JSON**（UTF-8），版本字段 `payload_schema_version` 便于前后端演进。

---

## 4. 接口与数据流（Connect / Job / SSE）

遵循 **`docs/接口与数据流架构约定.md`**：

| 能力 | 形态 | 说明 |
|------|------|------|
| 提交实验 | **Connect Unary**（扩展请求消息） | 增加可选开关与策略枚举（§5） |
| 进度与阶段 | **SSE**（现有 Job 事件流） | **禁止**以轮询作为主路径；断线重连沿用现有 Job SSE 约定 |
| 检测本身 | **Connect Unary** `DetectMarketRegime` | 工作器内部调用服务层或抽取的 **纯函数 + Kline 读取**，避免 HTTP 自调用 |

**禁止**：为「对齐」新增独立 REST 路由；工作器不得依赖浏览器触发检测。

---

## 5. 契约设计（Proto / 存储）

### 5.1 `SubmitStrategyExperimentRequest` 扩展（示意）

在 `antrader.proto`（或当前策略实验包）中为提交请求增加**可选**字段（命名以最终实现为准）：

| 字段 | 类型 | 说明 |
|------|------|------|
| `regime_run_mode` | enum | **`REGIME_AUTO_DETECT`（与 QD 一致，推荐默认）**、过渡期可保留 `REGIME_LEGACY_MANUAL_SCORING`（仅用于兼容旧客户端/回放，不参与长期产品面） |
| `regime_detect_options` | message（可选） | 与 `DetectMarketRegimeRequest` 对齐子集；缺省时**完全由实验表单** account/symbol/timeframe、**与回测相同的 from/to** 推导 |

**默认（收口后）**：与 QD 一致，**每实验自动检测**；旧字段 `market_regime` **可忽略或仅持久化不用于评分**（实施 PR 须在迁移说明中写明版本与客户端最低版本）。

### 5.2 实验表 / 结果 JSON 扩展

| 存储位置 | 内容 |
|----------|------|
| `strategy_experiments.market_regime_ref` | **legacy**：历史行可保留；新提交**可不写**或写空；**不参与 `regime_fit`** |
| 新增列或 `result_summary` / 专用 JSON 列 | **`detected_regime_snapshot`**：自动检测完整结果（含 id 引用可选）；失败时存 `error` 与 `skipped_reason` |

> 若采用**新列**，须迁移脚本与 Repository 读写一并交付；若首阶段写入 **Job `result_ref` 指向的实验结果 JSON** 而不改表，须在本文档「修订记录」中注明权衡与后续迁移计划。

### 5.3 Job 事件 `payload` 约定（v1）

建议统一结构（示例）：

```json
{
  "payload_schema_version": 1,
  "phase": "regime",
  "state": "started|succeeded|failed|skipped",
  "regime": { }
}
```

- `phase=regime` 且 `state=succeeded` 时，`regime` 与 `MarketRegime` proto 或内部 DTO 对齐的可序列化子集。  
- 前端 `StrategyExperimentPage` 根据 `payload.phase` 显示与 QuantDinger 类似的**阶段提示文案**（i18n）。

---

## 6. 评分逻辑（regime_fit）对齐策略

### 6.1 原则（与 QuantDinger 一致）

- **`regime_fit` 唯一来源**：**自动检测**得到的 `regime`（及内部 label 映射）；**不**读取 `market_regime_ref` 参与该项。  
- **检测失败**：与 QD 一致——`regime` 视为缺失时，`regime_fit` 采用**中性常数**（QD 为 **50.0**）；实验**继续**批量回测。  
- **分项映射**：按检测到的 `regime_key` 对**已有回测 metrics 映射后的分项**做加权组合（对齐 QD `scoring._estimate_regime_fit` 的**结构**：趋势类偏重 sharpe/return，震荡类偏重 winRate/stability 等）；**具体权重与枚举映射表**须在实现 PR 中单测锁定，允许与 QD 数值有微调但须在本文档「修订记录」说明理由。  
- **总分融合**：引入与 QD 同结构的 **`weighted_components * w_primary + regime_fit * w_regime`**（QD 为 `0.88` / `0.12`）；**`w_regime` 须在文档与动态配置中可解释**，首版可对齐 QD 固定值。

### 6.2 与 Ant 存量实现的差异（刻意为之）

- **废弃**：`RegimeFitFromParams(params, marketRegimeRefJSON, baseScore)` 作为 **`regime_fit` 主路径**；可保留函数仅用于 **legacy 回放**或删除（由实施 PR 决定）。  
- **枚举**：Ant 的 `trend_up` / `range` 等与 QD 的 `bull_trend` / `range_compression` 等通过**显式映射表**对齐到同一套 `_estimate_regime_fit` 分支，避免两套哲学并存。

### 6.3 「100% 对齐」边界（不可行 / 不必行）

| 类别 | 说明 |
|------|------|
| **运行时与代码形态** | Ant 为 Go + Connect + 自有 Job 表；QD 为 Python + Flask/SSE JSON。**对齐语义，不对齐源码**。 |
| **regime 标签字面** | 可对齐**含义**；proto / DB 中字符串可与 QD 不同，经映射表统一进评分分支。 |
| **metrics 分量键名** | Ant 当前 `ScoreFromBacktestMetrics` 与 QD `components` 键名不同；对齐的是**输入 metrics → 中间分 → regime_fit 的算法结构**，非字段逐字拷贝。 |
| **LLM 多轮** | QD 使用其 `LLMService` 与 prompt 模板；Ant 须走 **CodeAssist / 辩论 Job** 与审计边界。**对齐「regime 进 prompt」**，不对齐「同一模型同一 temperature」**。 |

与 **`docs/已完成/策略实验与评分专项设计.md`** 多因子章节保持一致：总分权重、中性分常数、映射表变更须先改本文档或该文档再改代码。

---

## 7. 失败、降级与取消

| 情况 | 行为 |
|------|------|
| 自动检测且 K 线不足 / 模型不可用 | 写入 `skipped_reason`，发 `state=skipped` 事件，`regime_fit` 走中性分，**继续回测**（与 QD「尽力提供上下文」一致） |
| 检测超时 | 受 `runExperiment` 子 context 预算约束；超时视为 skipped，不整实验失败 |
| 用户取消 | 在 `regime_detect` 前后均尊重 `CANCELLED` 状态，与现有一致 |

---

## 8. 落地阶段（先文档后代码）

### 阶段 A — 可观测性（低风险）

1. 工作器在现有 `expand_space` 后增加 **零行为变更** 的 Job 事件：`phase=regime`, `state=skipped`, `reason=legacy_no_auto_detect`（或直接不发，由开关控制），验证 SSE 与前端解析链路。  
2. 前端解析 `payload`（若存在），展示阶段标签；无 payload 时保持现状。

### 阶段 B — 自动检测接入

1. `StrategyExperimentWorker` 依赖 **接口** `ExperimentRegimeDetector`（内部实现调用现有 `MarketRegimeService` 检测逻辑或抽取 `internal/service` 包内函数），**禁止** worker → HTTP → 自身 Connect。  
2. 实现 `REGIME_AUTO_DETECT`：写入 `detected_regime_snapshot` + 成功/失败事件。  
3. 按 **§6** 实现 **`regime_fit` 仅自动检测** 与总分权重，并补单元测试（表驱动：检测成功各 `regime` 分支、检测失败中性分、同窗一致性）。

### 阶段 C — 产品与 LLM

1. 实验结果页以 **`detected_regime_snapshot`** 为主展示；**不再强调**手选与评分对比（与 QD 单叙事一致）。  
2. 与 **`docs/已完成/策略实验与评分专项设计.md`**、**`docs/进行中/辩论与代码生成异步任务设计.md`** 衔接：在 **LLM 多轮实验** 路径将 `buildRegimePromptHint(...)` 等价物注入受控 prompt（审计、scope、无交易副作用）。  
3. Agent Gateway / MCP：增加「只读 regime 检测」工具的描述与 scope（独立 PR，引用 **`docs/未完成/专项设计/MCP工具面专项设计.md`**）。

---

## 9. 验收标准（DoD）

1. **迁移与回归**：过渡期若保留 `REGIME_LEGACY_MANUAL_SCORING`，旧行为须有**显式开关**与 E2E/单测；默认路径与 QD 语义一致后，在发布说明中标注**破坏性变更**（手选不再影响分）。  
2. **自动检测路径**：同一账户/品种/周期下，实验 Job 事件流中可见 **regime 阶段**；`detected_regime_snapshot` 非空或带明确 `skipped_reason`。  
3. **`regime_fit`**：在 fixture 下分数可复现、有单测覆盖。  
4. **架构**：无新增 REST 业务面；无前端计算 regime；长耗时仍走 Job + SSE。  
5. **文档**：`docs/接口与数据流架构约定.md` 关联条目、**`docs/未完成/专项设计/市场状态与K线缓存专项设计.md`** §5 使用场景与本方案无矛盾；必要时在其「修订记录」中指向本文档。

---

## 10. 关联文档

- **`docs/未完成/专项设计/市场状态与K线缓存专项设计.md`**：字段与场景总纲。  
- **`docs/已完成/策略实验与评分专项设计.md`**：实验与评分边界、LLM 演进。  
- **`docs/进行中/domains/agent-gateway-and-strategy-experiment.md`**：Agent 与实验域。  
- **`docs/接口与数据流架构约定.md`**：Connect / SSE 强制约定。  
- 参考仓库（外部）：**[QuantDinger-Vue](https://github.com/brokermr810/QuantDinger-Vue)** `src/views/indicator-ide/index.vue`（regime 阶段、评分、提示文案）。

---

## 11. 修订记录

| 日期 | 修订要点 |
|------|----------|
| 2026-05-06 | 初版：对齐目标、差距、契约、评分策略、分阶段落地与 DoD。 |
| 2026-05-06 | **产品决策**：`regime_fit` 与总分融合**照搬 QD 语义**（仅自动、同窗、检测失败中性分）；**废弃**手选参与评分；增 **§6.3**「100% 对齐」边界；§3/§5/§8/§9 同步。 |
| 2026-05-06 | §3：明确 **Connect 与 Worker 共用 `internal/regime`**，`features` 与内置指标与 RPC 检测完全同构。 |
| 2026-05-06 | **前端（工作台引用）**：市场状态三页增加 **子导航**（体制检测 / 模型管理 / 内置指标）；策略工作台 **Tabs `onTabClick`**：在 `/strategy/market-regime/*` 子路径下再次点击「市场状态」主标签仍导航至 **`/strategy/market-regime`**；**`localStorage` 快照**（Detect 成功后由检测页 / 指标页写入）供 **Strategy IDE** 一键应用账户·品种·周期，作为与后续 **LLM / 回测** 对齐的浏览器侧上下文（**不**替代服务端 `detected_regime_snapshot` 或审计事实）。模型页「智能规则调优」扫描改为 **账户 / 品种下拉**（与检测页同源 API）。 |
| 2026-05-06 | **产品与前端收口**：调优扫描 **不默认选中账户**；账户列表 **未禁用 + 已连接 MT**；可选「工作台快照填充」。**`docs/进行中/市场状态模型与自编指标产品规划.md`**：AI 与自编体制模型边界、内置指标调优→自编→资产库→交易市场（未建）阶梯与栈约束。 |
