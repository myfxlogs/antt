# AntTrader 量化产品能力升级全新落地方案

> **文档状态**：全新方案 / 待立项落地（2026-05-06）  
> **重要说明**：本文为全新建设方案，**不继承、不依赖、不续写**已归入“过时”目录的旧 UX、工程化或专项方案；但旧文档中已经明确且仍适用于当前架构的**红线、约束和安全边界必须继承**，尤其是禁止新增 WebSocket、禁止新增 REST 主业务面、禁止轮询作为主路径、长任务必须 Job + SSE/Connect Stream、AI/Agent 不得绕过风控或直接实盘。后续开发以本文为产品与技术落地依据；历史文档仅作为约束来源和背景材料，不作为旧方案验收标准。  
> **项目定位**：AntTrader 是面向外汇交易者、策略开发者和运营管理员的私有化 AI 量化交易工作台，核心优势应建立在 MT4/MT5 专业交易、AI 策略开发、可解释回测、风控执行、策略实验和 Agent/MCP 安全接入之上。

---

## 1. 目标

本文目标是把 AntTrader 从“功能较完整的工程平台”升级为“可被交易用户直接理解和持续使用的 AI 量化交易产品”。

重点补齐九个短板：

1. 策略开发体验。
2. 视觉与产品包装。
3. 新手友好。
4. 策略模型。
5. 回测引擎与结果解释。
6. 风控执行细节。
7. 策略实验。
8. 市场状态 / Regime。
9. Agent / MCP 产品化。

目标不是照搬 QuantDinger 的代码或技术栈，而是吸收其产品闭环：

```text
研究 -> 编写策略 -> 回测 -> 优化实验 -> 风控校验 -> 调度执行 -> 监控复盘 -> Agent 辅助
```

AntTrader 应继续保持自己的技术底座：

- Go 后端。
- Python strategy-service。
- React 前端。
- ConnectRPC / Proto 优先。
- Job + SSE 承载长任务。
- MT4/MT5 作为第一阶段核心交易适配。
- RiskEngine 作为交易和调度最终安全门。

---

## 2. 产品定位

### 2.1 推荐定位

```text
AntTrader：面向外汇交易的私有化 AI 量化工作台。

一句话：
用 AI 帮用户开发、回测、优化和安全运行 MT4/MT5 量化策略。
```

### 2.2 核心用户

| 用户 | 核心诉求 | 产品应提供 |
|------|----------|------------|
| 新手交易者 | 不懂代码但想尝试量化策略 | 示例策略、AI 辅助、引导式回测、安全默认值 |
| 策略开发者 | 需要写 Python、看指标、跑回测、调参数 | Strategy IDE、参数识别、可解释回测、实验工作台 |
| 外汇交易者 | 关心 MT4/MT5 账户、点差、杠杆、风控和执行 | 账户连接、真实交易约束、风控解释、订单日志 |
| 管理员/运营 | 需要管理用户、风险、日志、系统配置 | Admin 后台、审计、Agent Token、交易监控 |
| AI Agent 用户 | 想让 Codex/Cursor/Claude 辅助研究和回测 | MCP 工具、Agent scope、审计、安全边界 |

### 2.3 阶段边界

首阶段必须聚焦 Forex / MT4 / MT5，不建议立即扩展 Crypto、IBKR 或多资产组合。Ant 的差异化不是市场覆盖面最广，而是外汇交易链路更专业、更安全、更可解释。

---

## 3. 产品主路径

所有页面和后端能力应围绕下面主路径组织：

```text
1. 连接账户
   -> 绑定 MT4/MT5 账户，确认账户状态和交易权限

2. 创建策略
   -> 从示例策略、AI 生成或空白模板进入 Strategy IDE

3. 开发与校验
   -> 编写 Python，识别参数，运行代码质检，预览信号

4. 单次回测
   -> 选择账户、品种、周期、窗口、成本模型，得到可解释结果

5. 参数实验
   -> 设定参数空间，自动检测 Regime，批量回测，评分排序

6. 提升候选
   -> 将最佳候选保存为草稿或新模板版本

7. 调度前检查
   -> 检查最近回测、风控、账户、Regime 适配度

8. 执行与监控
   -> 启动 MT4/MT5 调度，记录信号、订单、风控和执行日志

9. 复盘与 Agent 辅助
   -> 用 MCP / Agent 查询行情、回测、实验和风险解释
```

---

## 4. 总体架构原则

### 4.1 必须坚持

| 原则 | 要求 |
|------|------|
| API 形态 | 新业务接口优先 ConnectRPC / Proto |
| 长任务 | 回测、实验、AI 生成、Agent Job 走 Job + SSE 或 Connect Stream |
| 实时推送 | 不用周期轮询做主路径 |
| WebSocket | 不新增 WebSocket |
| REST | 不新增 REST 作为主业务接口 |
| 风控 | 调度和交易必须经过 RiskEngine |
| AI 边界 | AI 可生成候选、解释、建议；不得直接启用实盘或绕过风控 |
| 前端职责 | 前端只展示和提交，不计算策略评分、风控结论、Regime 结论 |

### 4.2 可以接受的过渡

| 过渡方式 | 条件 |
|----------|------|
| 前端先做本地新手任务状态 | 后续再接后端持久化 |
| Strategy IDE 首期复用现有回测服务 | 不为赶进度新建 REST |
| Agent 首期只开放只读和回测能力 | 写能力和交易能力后置 |
| Regime 首期继续规则检测 | ML 训练可以后续阶段再做 |
| 风控解释先覆盖自动交易和调度 | 手动交易解释逐步补齐 |

### 4.3 继承的强约束清单

本节继承 `docs/过时文档/` 中仍然有效的红线和边界。旧文档的产品方案不再作为执行计划，但其中明确写入、且与当前 AntTrader 架构一致的约束继续生效。

#### 4.3.1 接口与数据流红线

| 约束 | 必须执行的规则 |
|------|----------------|
| Connect / Proto 优先 | 新业务能力必须优先定义 `.proto`，通过 ConnectRPC 暴露给浏览器或网关；服务间高性能调用可使用 gRPC，并与 Connect 共用 Protobuf 契约。 |
| 不新增 REST 主业务面 | 不得新增以资源 CRUD + JSON 为主的 REST 路由作为新业务入口；存量 REST 仅允许窄幅缺陷修复、健康检查、兼容或外部系统回调。 |
| 不新增 WebSocket | 不得为 Job、行情、AI、实验、Agent 或调度状态新增 WebSocket；双向需求优先 Connect Stream，单向服务端推送使用 SSE。 |
| 不以轮询为主路径 | 不得用定时 `GET`、固定 `setInterval` 或定时扫库替代事件流、队列消费、SSE 或 Connect Stream。 |
| 数据流优先级 | 优先级为 Connect Stream -> SSE -> gRPC Stream -> Connect/gRPC Unary。Unary 只适合请求响应明确且无需持续推送的场景。 |

#### 4.3.2 Job、SSE 与长任务约束

| 场景 | 约束 |
|------|------|
| 长耗时工作 | AI 生成、辩论、回测、策略实验、Agent Job 等不得让单条 Unary 挂到任务结束；必须先快速返回 `job_id` 或等价句柄。 |
| 进度推送 | 浏览器取得 `job_id` 后，通过 SSE `EventSource` 或 Connect server-stream 获取进度、阶段、日志和结果。 |
| SSE 方法 | 为兼容 EventSource，允许单一 SSE URL 使用 `GET + text/event-stream`；该 GET 只表示流式订阅，不视为 REST CRUD 资源面。 |
| 断线恢复 | SSE 断线必须退避重连；必要时支持 `Last-Event-ID`、事件序号或单次终态补拉。 |
| 禁止伪流式 | 禁止用 Unary 周期轮询替代 Job chunk、AI 输出、实验阶段或回测进度流。 |
| 终态补拉 | 只有 SSE 多次重连仍无法确认终态时，才允许单次 Unary 读取终态；不得形成轮询循环。 |
| SSE 鉴权 | 不得把长期 `access_token` 作为 SSE 主路径暴露在 URL；需要 URL 参数时应使用短期 stream token 或等价一次性凭证。 |

#### 4.3.3 轮询和定时任务例外

仅在同时满足以下条件时，才允许轮询或定时任务：

1. 第三方系统客观只提供轮询接口，或部署环境明确禁止长连接且 SSE/Connect Stream 均不可用。
2. 在对应 PR 或设计文档中写明例外范围、频率上限、退出条件和替代方案。
3. 必须使用退避、单次补拉或低频补偿，禁止固定高频轮询。
4. 例外不得扩散为产品主路径。

#### 4.3.4 AI、策略实验和 Agent 安全边界

| 能力 | 继承约束 |
|------|----------|
| LLM 策略生成 | LLM 只能生成候选参数、候选草稿、解释和建议；不得直接发布模板、启用调度或下单。 |
| 策略实验 | 实验只产生候选参数、候选草稿、评分、报告和建议，不得直接转化为交易指令。 |
| 候选提升 | 候选可提升为草稿或模板版本；正式调度仍必须经过模板校验、复核回测、调度前检查和 RiskEngine。 |
| 评分与风控 | 策略评分、风险结论、Regime 结论必须由后端或 strategy-service 生成；前端不得自行计算权威结论。 |
| 参数空间 | 后端必须校验参数类型、候选总数上限、风险敏感参数和 schema 对齐；非法参数不得进入回测队列。 |
| Agent 数据访问 | Agent 只能读取后端整理后的上下文，不得直接访问数据库、交易适配器、账户密钥或原始凭证。 |
| Agent 写能力 | Agent 创建草稿、触发回测或实验必须具备对应 scope，并写入审计；默认不得拥有交易能力。 |
| Agent 调度建议 | Agent 可以生成调度草案或风控建议，但不能启用正式调度；用户确认后仍必须走后端校验和 RiskEngine。 |

#### 4.3.5 交易、风控与市场范围约束

| 方向 | 约束 |
|------|------|
| MT 优先 | 近期交易执行适配器抽象的目标是治理 MT4/MT5 内部边界，不是立即接入 Crypto、美股或其它非 MT 实盘市场。 |
| 非 MT 实盘 | 新增非 MT 市场实盘接入暂不纳入本方案首轮范围；若后续启动，必须同步扩展账户、订单、成交、资金、风控和审计模型。 |
| RiskEngine | 手动交易、自动交易、调度启用和 Agent 相关交易草案最终都必须经过 RiskEngine 或等价后端风控门禁。 |
| 交易指令 | 策略实验、Regime、AI 分析、Agent 建议和策略资产推荐均不得直接生成实盘交易指令。 |
| 策略资产 | 首轮策略共享应定位为内部策略资产库；不得直接实现公开策略市场、付费购买、跨租户分发或收益承诺。 |
| 合规文案 | 策略、回测、评分、Regime、AI 建议和策略资产页面不得暗示收益保证；必须提示历史表现不代表未来结果。 |

#### 4.3.6 文档与实施顺序约束

1. 涉及对外 API、实时推送、长任务、多 Agent 编排、交易执行或风控边界的变更，必须先更新本文或新增对应设计段落，再改代码。
2. 如实现中发现本文约束不可行，必须先修订文档并写明原因、例外范围和退出条件。
3. 不允许“先写代码再补文档”扩大接口、实时通道、Agent 权限或交易能力。
4. 每个 PR 必须说明是否触及本节约束；触及时必须列出验证方式。

---

## 5. 阶段路线图

| 阶段 | 名称 | 核心结果 | 优先级 |
|------|------|----------|--------|
| P0 | 产品主路径和新手入口 | 用户知道下一步做什么 | 最高 |
| P1 | Strategy IDE | 用户能在一个页面写策略、回测、保存 | 最高 |
| P2 | 回测和风控解释 | 用户相信回测结果，理解风控拒绝 | 高 |
| P3 | 策略实验与 Regime 闭环 | 用户能优化策略并解释为什么该候选更好 | 高 |
| P4 | Agent/MCP 产品化 | AI 工具能安全接入 Ant 能力 | 中高 |
| P5 | 视觉与品牌打磨 | 产品从后台感升级为专业交易工作台 | 中 |

建议先做 P0-P2，因为它们直接决定用户是否能顺利完成第一次策略闭环。

---

## 6. P0：产品主路径和新手入口

### 6.1 目标

让新用户进入系统后，不需要阅读工程文档，也能知道如何完成第一次量化策略闭环。

### 6.2 Dashboard 改造

首页第一屏改为任务工作台，而不是单纯数据展示。

建议任务卡：

| 卡片 | CTA | 完成判断 |
|------|-----|----------|
| 连接交易账户 | 绑定 MT4/MT5 账户 | 至少一个账户连接成功 |
| 配置 AI 能力 | 配置模型或跳过 | 至少一个可用模型或用户选择跳过 |
| 创建策略 | 打开 Strategy IDE | 至少一个策略模板草稿 |
| 运行回测 | 对策略跑一次回测 | 至少一个成功 BacktestRun |
| 优化参数 | 创建策略实验 | 至少一个实验完成或取消 |
| 启动调度 | 创建暂停状态调度 | 至少一个 schedule 草稿或暂停调度 |

### 6.3 新手任务状态

首期可前端组合现有接口判断，无需新表：

```text
hasAccount
hasAiConfig
hasStrategyDraft
hasSuccessfulBacktest
hasExperiment
hasSchedule
```

已落地（Connect，`proto/onboarding.proto`；表 `user_onboarding_dismissals`）：

```text
OnboardingService
  GetOnboardingProgress   → dismissed_task_keys（connect_account | ai_config | …）
  DismissOnboardingTask   → task_key 写入忽略态；完成态布尔仍由前端组合现有接口
```

部署需执行迁移 `069_user_onboarding_dismissals.up.sql`。

### 6.4 空状态规范

所有核心列表必须有空状态：

| 页面 | 空状态 CTA |
|------|------------|
| 账户列表 | 绑定 MT4/MT5 账户 |
| 策略模板 | 使用示例策略 / AI 生成策略 |
| 回测记录 | 打开 Strategy IDE 跑回测 |
| 实验列表 | 从一个策略创建实验 |
| 调度列表 | 从已验证策略创建调度 |
| Agent Token | 创建只读 Agent Token |

### 6.5 验收标准

- 新用户首屏能看到 3-6 个明确任务。
- 每个任务都能跳转到对应页面。
- 空列表不再只显示“暂无数据”。
- 调度创建默认安全，不直接启用真实交易。

---

## 7. P1：Strategy IDE

### 7.1 目标

建立 Ant 的核心策略开发工作台，让策略开发从“多个页面拼操作”变成“单页连续工作”。

### 7.2 路由

已落地路由（前端 `App.tsx` + `StrategyShell` IDE 全宽无 Tab）：

```text
/strategy/ide
/strategy/ide/:templateId
```

策略模板页主路径：**新建 / 编辑 / 回测** 进入 IDE；完整区间回测与结果抽屉仍在 `/strategy/templates`（Job + SSE）。

### 7.3 页面布局

```text
┌──────────────────────────────────────────────────────────────┐
│ 顶部上下文：账户 / 品种 / 周期 / 时间范围 / 初始资金 / 成本模型 │
├──────────────────────┬───────────────────────────────────────┤
│ 左：代码与 AI          │ 右：K线图 / 信号点 / Regime / 参数       │
│ - Python 编辑器        │ - K线与买卖点                           │
│ - 保存 / 另存          │ - 当前市场状态                          │
│ - AI 生成 / 修复       │ - 参数表单                              │
│ - 代码质检             │ - 策略类型说明                          │
├──────────────────────┴───────────────────────────────────────┤
│ 下：回测结果 / 交易明细 / 风控评估 / 日志 / 可复现信息          │
└──────────────────────────────────────────────────────────────┘
```

### 7.4 功能清单

| 功能 | 首期 | 后续 |
|------|------|------|
| Python 编辑器 | 是 | 增加 diff / 版本对比 |
| 参数识别 | 是 | 参数表单双向写回代码 |
| 代码质检 | 是 | AI 自动修复建议 |
| AI 生成策略 | 是 | 多轮生成和解释 |
| 单次回测 | 是 | 多窗口对比回测 |
| K线信号预览 | 是 | 拖拽区间、信号过滤 |
| 保存模板 | 是 | 模板版本树 |
| 创建实验 | 是 | 从当前上下文一键生成参数空间 |
| 创建调度 | 后置 | 必须经过调度前检查 |

### 7.5 建议接口

首期优先复用现有接口。若现有接口不足，再新增 Connect 服务：

```text
StrategyIdeService
  GetIdeContext
  ValidateDraft
  ExtractMetadata
  PreviewSignals
```

长耗时回测不放在 `StrategyIdeService` 内同步执行，仍使用 BacktestRun + Job/SSE。

### 7.6 策略 IDE 的完成定义

用户能在 `/strategy/ide` 完成：

1. 打开示例策略或已有策略。
2. 修改 Python 代码。
3. 自动识别参数。
4. 选择账户、品种、周期和窗口。
5. 运行回测。
6. 查看指标、交易明细和风险评估。
7. 保存为策略草稿或模板版本。
8. 从当前策略进入实验。

---

## 8. P1.5：策略模型升级

### 8.1 目标

建立清晰的策略开发心智，避免所有策略都只是“Python 字符串”。

### 8.2 策略类型

| 类型 | 定位 | 首期 |
|------|------|------|
| SignalStrategy | 输入 K线窗口，输出 buy/sell/hold/close 信号 | 必做 |
| ScriptStrategy | `on_init` / `on_bar` 事件驱动，有运行时状态 | 第二阶段 |
| PortfolioStrategy | 多品种、多信号、组合层调仓 | 暂缓 |

首期重点把 SignalStrategy 做完整，因为它最适合 AI 生成、快速回测和新手理解。

### 8.3 策略元数据

统一从代码解析：

```python
# @strategyType SignalStrategy
# @name MA Crossover Basic
# @description Moving average crossover example for EURUSD.
# @param fast_len int 20 Fast MA length
# @param slow_len int 60 Slow MA length
# @risk maxRiskPct 0.01
# @risk stopLossPct 0.02
# @risk takeProfitPct 0.04
```

解析结果：

```text
StrategyMetadata
  strategy_type
  name
  description
  parameters[]
  risk_defaults
  required_columns
  supported_timeframes
  warnings[]
```

### 8.4 策略运行上下文

首期 SignalStrategy 需要稳定上下文：

```text
ctx.account
ctx.symbol
ctx.timeframe
ctx.bars
ctx.position
ctx.params
ctx.runtime
ctx.risk
ctx.indicators
```

### 8.5 验收标准

- 策略列表可按策略类型筛选。
- IDE 能展示参数、默认值、风险默认值。
- AI 生成的策略必须包含 strategyType。
- 回测、实验、调度使用同一份 metadata。

---

## 9. P2：回测引擎与结果解释

### 9.1 目标

Ant 的回测引擎已有较好的专业基础，下一步要让用户看得懂、信得过、能复现。

### 9.2 回测配置显性化

回测面板必须展示：

| 配置 | 说明 |
|------|------|
| 账户 | 用于确定交易环境和品种约束 |
| 品种 | 如 EURUSD、XAUUSD |
| 周期 | M1/M5/M15/H1/H4/D1 |
| 时间范围 | 与 Regime 和实验保持同窗 |
| 初始资金 | 默认 10000，可配置 |
| 杠杆 | Forex 必须显式 |
| 合约大小 | 默认 100000，可被品种覆盖 |
| 点差 | 来自成本模型或账户配置 |
| 手续费 | 成本模型字段 |
| 滑点 | 成本模型字段 |
| 是否使用 bid/ask | 默认开启 |
| 是否平末仓 | 非 legacy 模式默认开启 |

### 9.3 回测结果分层

| 层级 | 展示内容 |
|------|----------|
| 概览 | 总收益、年化收益、最大回撤、Sharpe、胜率、盈亏比、交易数 |
| 权益曲线 | equity curve、drawdown curve |
| 交易明细 | 开仓、平仓、挂单触发、SL/TP、强平、取消 |
| 风险评估 | 风险分、等级、原因、警告 |
| 可复现信息 | 策略 hash、参数、数据窗口、成本模型、引擎版本 |

### 9.4 建议补充字段

```text
BacktestRun
  engine_version
  strategy_code_hash
  strategy_metadata_json
  parameter_snapshot_json
  cost_model_snapshot_json
  market_window_snapshot_json
  risk_assessment_json
  reproducibility_key
```

### 9.5 验收标准

- 单次回测可回看完整配置和结果。
- 实验候选能跳转到对应回测详情。
- 回测失败能区分代码错误、数据错误、账户品种错误、引擎错误。
- 同一策略、参数、窗口和成本模型能得到可复现结果。

---

## 10. P2.5：风控执行细节产品化

### 10.1 目标

让风控从“后端拒绝”升级为“用户可理解、管理员可审计、开发可排查”的安全系统。

### 10.2 风控分层

| 层级 | 时机 | 示例 |
|------|------|------|
| 模板级 | 保存/发布策略时 | 是否缺少止损、是否声明过高风险 |
| 回测级 | 回测完成后 | 样本量不足、回撤过高、Sharpe 为负 |
| 调度前 | 启用调度前 | 账户不可用、最近回测过期、Regime 不匹配 |
| 交易前 | 每笔下单前 | 最大仓位、最大手数、日亏损、回撤、重复订单 |
| 执行后 | 订单返回后 | 滑点异常、连续亏损、MT 返回异常 |

### 10.3 统一风控解释

建议 RiskDecision 结构：

```text
RiskDecision
  allowed
  source: template | backtest | schedule | manual | auto | execution
  code
  level: info | warning | reject
  message
  details_json
  retryable
  suggested_action
```

### 10.4 前端展示

| 场景 | 展示 |
|------|------|
| 回测结果 | 风险评分卡 + 原因列表 |
| 调度启用 | 风控门禁清单 |
| 手动下单 | 下单前风险确认 |
| 自动交易日志 | 风控拒绝原因和 code |
| 管理后台 | 风控拒绝统计 |

### 10.5 验收标准

- 用户知道订单为什么没发出去。
- 风控拒绝和交易通道拒绝明确区分。
- 每个 reject 都有稳定 code。
- 调度启用前必须经过门禁检查。
- 自动策略连续异常时可自动暂停或给出暂停建议。

---

## 11. P3：策略实验产品化

### 11.1 目标

把策略实验从“批量任务列表”升级为“可视化优化流水线”。

### 11.2 实验主路径

```text
选择基础策略
  -> 选择账户/品种/周期/窗口
  -> 设置参数空间
  -> 自动检测 Regime
  -> 批量回测候选
  -> 多因子评分
  -> 候选排名
  -> 提升为草稿或模板版本
```

### 11.3 实验阶段

Job/SSE 事件阶段建议固定：

```text
expand_space
regime_detect
candidate_enqueue
candidate_running
candidate_scored
ranking
completed
failed
cancelled
```

事件 payload 示例：

```json
{
  "payload_schema_version": 1,
  "phase": "candidate_running",
  "state": "running",
  "progress": 0.45,
  "candidate_index": 3,
  "candidate_total": 10,
  "summary": {}
}
```

### 11.4 候选评分

每个候选展示：

- 综合分。
- 等级。
- 收益分。
- 年化收益分。
- Sharpe 分。
- 盈亏比分。
- 胜率分。
- 回撤分。
- 稳定性分。
- 样本量惩罚。
- Regime Fit。
- 推荐动作。

### 11.5 LLM 多轮优化边界

| 阶段 | 能力 | 安全边界 |
|------|------|----------|
| L1 | LLM 生成参数候选 | 不改代码 |
| L2 | LLM 生成候选草稿 | 只能保存 draft |
| L3 | LLM 根据上一轮评分继续优化 | 需要 Job + SSE 和配额 |
| L4 | Agent 触发实验 | 需要 B/W scope 和审计 |

LLM 不得直接发布模板、启用调度或下单。

### 11.6 验收标准

- 实验页按阶段展示进度。
- 每个候选可跳转回测详情。
- 最佳候选可保存为草稿，不能直接实盘。
- 用户取消实验后，不再继续排队新候选。
- 评分公式和版本可追溯。

---

## 12. P3.5：市场状态 / Regime 闭环

### 12.1 目标

Regime 不只是独立检测页，而是策略开发、回测、实验、调度健康和 AI 提示词的统一上下文。

### 12.2 使用场景

| 场景 | Regime 用法 |
|------|-------------|
| Strategy IDE | 显示当前账户/品种/周期/窗口的市场状态和适用策略族 |
| 单次回测 | 记录回测窗口 Regime 快照 |
| 策略实验 | 自动检测 Regime，并用于 regime_fit |
| 调度健康 | 提示当前市场是否偏离策略适用环境 |
| AI 生成 | 作为受控上下文进入 prompt |
| Agent/MCP | 提供只读检测工具 |

### 12.3 Regime 快照

```text
DetectedRegimeSnapshot
  regime
  confidence
  features_json
  segments_json
  strategy_families
  model_version
  account_id
  symbol
  timeframe
  from
  to
  detected_at
  skipped
  skip_reason
```

### 12.4 产品边界

- Regime 不直接触发交易。
- Regime 不绕过 RiskEngine。
- Regime 检测失败时实验继续，regime_fit 使用中性分。
- Regime 由后端计算，前端只展示。

### 12.5 验收标准

- IDE、回测、实验、调度健康使用同一套 Regime 语言。
- 实验评分中的 regime_fit 只来自服务端自动检测。
- Regime 快照能追溯到账户、品种、周期、窗口和模型版本。

---

## 13. P4：Agent / MCP 产品化

### 13.1 目标

让 Codex、Cursor、Claude 等 AI 工具安全地使用 AntTrader 的行情、策略、回测和实验能力。

### 13.2 产品入口

建议新增或整合到 AI 设置：

```text
/ai/agent-tokens
/ai/mcp-tools
/ai/agent-audit
```

### 13.3 Agent Token

```text
AgentToken
  id
  name
  scopes
  paper_only
  account_allowlist
  symbol_allowlist
  rate_limit_per_minute
  expires_at
  last_used_at
  revoked_at
```

Scope：

| Scope | 能力 |
|-------|------|
| R | 读取行情、策略、回测、Regime |
| B | 启动回测、启动实验 |
| W | 创建/修改草稿、提升候选为草稿 |
| T | 交易相关能力；首阶段默认不开放 |

### 13.4 MCP 工具目录

首期工具：

```text
market.get_kline
market.detect_regime
strategy.list_templates
strategy.get_template
strategy.validate_draft
backtest.start_run
backtest.get_result
experiment.submit
experiment.get_candidates
```

每个工具必须声明：

- 所需 scope。
- 是否写操作。
- 是否长任务。
- 是否可能影响交易。
- 参数示例。
- 审计字段。

### 13.5 审计字段

```text
agent_token_id
user_id
tool_name
scope_used
request_hash
status
error_code
duration_ms
created_at
```

不得记录明文交易密钥、完整账户密码或不必要的完整策略代码。

### 13.6 验收标准

- 用户能创建、撤销、查看 Agent Token。
- 默认 token 不具备交易能力。
- 每次 Agent 调用可审计。
- MCP 工具文档与实际工具一致。
- Agent 触发长任务时走 Job + SSE 或等价流式机制。

---

## 14. P5：视觉与产品包装

### 14.1 目标

让 AntTrader 的专业能力被用户感知到，而不是埋在后台表格和工程术语里。

### 14.2 设计方向

| 页面 | 改造重点 |
|------|----------|
| Dashboard | 任务工作台 + 状态总览 |
| Strategy IDE | 专业开发工具，紧凑但清晰 |
| Backtest Detail | 指标、交易、风险、可复现信息分层 |
| Experiment | 流水线进度 + 候选排名 |
| Schedule | 调度状态、风控门禁、最近执行 |
| Agent/MCP | Token、scope、audit、安全说明 |

### 14.3 文案原则

- 面向交易用户，不暴露工程内部词。
- `job_id`、`payload`、`proto` 等只出现在诊断详情。
- 风控文案必须告诉用户“为什么”和“下一步怎么办”。
- AI 相关文案必须提醒：AI 只提供建议，实盘需要用户确认和风控通过。

### 14.4 视觉资产

建议补齐：

```text
frontend/src/assets/product/
  ant-logo.png 或 ant-logo.svg
  strategy-ide-empty.png
  backtest-empty.png
  experiment-empty.png
  agent-token-empty.png
```

首期可以用统一图标和插画风格替代图片，但不能继续只有默认空表格。

### 14.5 验收标准

- 首屏能表达 AntTrader 是外汇 AI 量化工作台。
- 核心页面空状态都有 CTA。
- 页面层级清楚，不靠长说明文字解释怎么用。
- 策略、回测、实验、调度的状态色和标签一致。

---

## 15. 数据与接口新增建议

### 15.1 Proto 新增候选

后续可按 PR 拆分，不要求一次性全部实现。

```text
StrategyIdeService
  GetIdeContext
  ValidateDraft
  ExtractMetadata
  PreviewSignals

OnboardingService
  GetOnboardingProgress
  DismissTask

AgentTokenService
  CreateAgentToken
  ListAgentTokens
  RevokeAgentToken
  ListAgentAuditLogs
```

### 15.2 模型新增候选

```text
StrategyMetadata
DetectedRegimeSnapshot
BacktestReproducibilitySnapshot
RiskDecisionExplanation
AgentToken
AgentAuditLog
OnboardingProgress
```

### 15.3 不建议新增

- 不新增 REST 版本的 IDE API。
- 不新增前端本地评分公式。
- 不新增绕过 Job 的同步长回测接口。
- 不新增绕过 RiskEngine 的 Agent 交易工具。

---

## 16. 测试与验收策略

### 16.1 后端测试

| 模块 | 测试重点 |
|------|----------|
| StrategyMetadata | 参数解析、风险默认值、非法注释 |
| BacktestRun | 可复现字段、失败分类、指标稳定性 |
| RiskEngine | reject code、suggested_action、边界值 |
| StrategyExperiment | 阶段事件、取消、评分、候选排序 |
| Regime | 快照字段、检测失败中性分 |
| AgentToken | scope、撤销、过期、审计 |

### 16.2 前端测试

| 页面 | 验收重点 |
|------|----------|
| Dashboard | 新手任务 CTA 正确 |
| Strategy IDE | 代码、参数、回测、保存闭环 |
| Backtest Detail | 指标、交易、风险展示完整 |
| Experiment | 阶段进度和候选列表 |
| Schedule | 调度前风控门禁 |
| Agent/MCP | Token 创建和审计列表 |

### 16.3 手工验收主流程

```text
新用户登录
  -> 绑定测试 MT 账户
  -> 打开示例策略
  -> 在 Strategy IDE 修改参数
  -> 运行回测
  -> 查看风险解释
  -> 创建参数实验
  -> 查看 Regime 和候选排名
  -> 提升候选为草稿
  -> 创建暂停状态调度
  -> 创建只读 Agent Token
  -> 用 MCP 查询一次行情或回测结果
```

---

## 17. 优先级清单

### 17.1 第一优先级

1. Dashboard 新手任务和空状态 CTA。
2. Strategy IDE 最小闭环。
3. 策略元数据解析。
4. 回测结果详情页。
5. 风控解释结构。

### 17.2 第二优先级

1. 实验流水线阶段展示。
2. Regime 快照贯穿回测和实验。
3. 候选提升为草稿。
4. 调度前风控门禁。
5. Agent Token 只读/回测 scope。

### 17.3 第三优先级

1. LLM 多轮参数优化。
2. ScriptStrategy 完整产品化。
3. MCP 工具目录页面。
4. Agent 审计统计。
5. 品牌资产与演示数据。

---

## 18. 明确不做

首轮不做：

- 不扩展 Crypto / IBKR。
- 不开放 Agent 实盘交易。
- 不让 LLM 自动启用调度。
- 不重写整个回测引擎。
- 不把旧过时文档作为验收依据。
- 不新增 REST 主业务面。
- 不新增 WebSocket。
- 不用轮询或定时任务承载实时主路径。
- 不用长期 access token 作为 SSE URL 主鉴权方式。
- 不让前端计算策略评分、风控结论或 Regime 结论。
- 不让 Agent 直接访问数据库、交易适配器或账户密钥。

---

## 19. 总验收清单

| 编号 | 验收项 |
|------|--------|
| A1 | 新用户能按产品内任务完成第一次策略闭环 |
| A2 | Strategy IDE 可完成代码、参数、回测、保存 |
| A3 | 回测结果包含指标、交易、风险、可复现信息 |
| A4 | 风控拒绝有 code、message、suggested_action |
| A5 | 策略实验按阶段展示，候选可跳转回测详情 |
| A6 | Regime 快照贯穿 IDE、回测、实验和调度健康 |
| A7 | Agent Token 可创建、撤销、审计，默认无交易权限 |
| A8 | MCP 工具有 scope 和安全说明 |
| A9 | 所有长任务使用 Job + SSE 或 Connect Stream |
| A10 | 新增功能均有 i18n、错误态、空状态和基础测试 |

---

## 20. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：全新方案，不继承旧 UX/工程化文档；形成 P0-P5 分阶段路线、九大短板工作包、接口边界和验收清单。 |
| 2026-05-06 | 补充 §4.3：继承过时目录中仍有效的架构红线与安全约束，包括禁止新增 WebSocket、禁止新增 REST 主业务面、禁止轮询主路径、Job + SSE、SSE 鉴权、AI/Agent/风控/交易边界。 |
