# AntTrader 能力升级：P1 与 P1.5 实施任务书（Strategy IDE + 策略模型）

> **依据**：母方案 §7、§8、§15.1–§15.2（部分）、§17.1  
> **关联**：[任务总览与执行顺序](./AntTrader能力升级任务总览与执行顺序.md)

---

## 1. 目标

- **P1**：策略开发从「多页拼接」变为 **`/strategy/ide` 单页连续工作**：代码、参数、回测、保存、进入实验。  
- **P1.5**：策略不只是「Python 字符串」——建立 **SignalStrategy** 心智与统一 **StrategyMetadata**（解析自代码注释），供回测、实验、调度共用。

---

## 2. 先决条件

- **P0** 已提供进入 IDE 的明确主路径与空状态 CTA。  
- 长耗时回测仍走现有 **BacktestRun + Job/SSE**（母方案 §7.5），不在 IDE Service 内同步挂起。

---

## 3. P1 任务清单

### 3.1 路由与入口

- [x] 新增路由：`/strategy/ide`、`/strategy/ide/:templateId`（母方案 §7.2）。  
- [x] 策略模板列表页主 CTA：**新建 / 编辑 / 回测** 进入 IDE（母方案 §7.2）；`default-*` 示例走同路由。

### 3.2 布局与功能（首期）

- [x] 布局分区：顶栏回测上下文、左代码、右 StrategyMetadata + 说明卡、底栏快速回测（7 天 Job）与外链（母方案 §7.3，**K 线/Regime 深度图仍复用模板页**）。  
- [x] 功能：Python 编辑、**注释元数据解析（debounce）**、Unary **ValidateDraft** 质检、**PreviewSignals** 预览、**StartBacktestRun** 短窗回测、保存草稿/更新模板、进入实验链接；**创建调度仍后置**（母方案 §7.4）。  
- [x] **内嵌 AI 生成/修复**：IDE 内「AI 辅助」卡片（`debate_v2` → `/ai/debate?returnTo=…`；`ai` → CodeAssist `revise`）；辩论页展示 **返回 IDE**（`returnTo`）。

### 3.3 接口策略

- [x] Connect **`StrategyIdeService`**（`proto/strategy_ide.proto`）：`GetIdeContext`、`ValidateDraft`、`ExtractMetadata`、`PreviewSignals`；长回测不放入 Unary。  
- [x] 与 **strategy-service** `/api/strategy/extract-metadata` 及执行路径默认 `context` 键对齐；`ANTTRADER_DISABLED_FEATURES` 含 `strategy` 时一并禁用 `StrategyIdeService`。

### 3.4 IDE 完成定义（母方案 §7.6）

- [x] 核心闭环：打开模板或示例 → 改代码 → 元数据/参数展示 → 选账户/品种/周期 → **预览信号** / **短窗回测** → 保存草稿或更新代码 → 跳转实验。  
- [x] **完整**指标/明细/权益：IDE 内复用与模板页相同的 **BacktestRunDrawer** + Job/SSE（快速 7 天提交后自动打开；可再次打开）；完整区间仍引导至模板页。

---

## 4. P1.5 任务清单（策略模型）

### 4.1 策略类型

- [x] 首期 **SignalStrategy** 注释约定与筛选；ScriptStrategy / PortfolioStrategy 仍按母方案 §8.2 阶段边界（未实现运行时分支）。

### 4.2 元数据与注释规范

- [x] **strategy-service** `strategy_metadata.parse_strategy_metadata` + HTTP `POST /api/strategy/extract-metadata`；单测 `tests/test_strategy_metadata.py`。  
- [x] 后端 **`strategy_templates.strategy_type`**（迁移 `070_*.sql`）在创建/发布/更新代码时由 Python 元数据刷新；`ListTemplatesRequest.strategy_type` 筛选；前端列表 **类型筛选**（含内置示例的 `@strategyType` 文本解析）。  
- [x] AI 系统提示词强制 **`# @strategyType`**（`backend/internal/ai/prompt/strategy_prompt.go`）。

### 4.3 运行上下文

- [x] `execute` 合并默认 `position` / `params` / `runtime` / `risk` / `indicators`；Go `Execute` 注入 `account_id` / `account` / `symbol` / `timeframe`（母方案 §8.4 与代码侧 `context` 字典一致）。

---

## 5. 怎么做（实施要点）

| 步骤 | 说明 |
|------|------|
| Proto | `strategy_ide.proto` 与 `StrategyIdeService` 已落地；与 BacktestRun 边界：IDE 仅 Unary 预览/短窗提交。 |
| 前端 | 元数据来自 **ExtractMetadata**；质检 **ValidateDraft**；权威校验仍以 Python 为准。 |
| AI 生成 | 仅产出候选代码/草稿；发布、调度、下单仍走后端与风控（母方案 §4.3.4）。 |
| 测试 | 元数据解析单测见 `strategy-service/tests/test_strategy_metadata.py`。 |

---

## 6. 验收标准

- 母方案 §7.6 **主路径**已覆盖；完整结果解释仍以模板页 + Job 为准。  
- §8.5：列表可按 `SignalStrategy` 筛选；IDE 展示 metadata；持久化 `strategy_type` 与保存同步。  
- 总验收 **A2** 对齐本节（§3.2 / §3.4 已勾选闭环）。

---

## 7. 修订记录

| 日期 | 修订 |
|------|------|
| 2026-05-06 | 初版：P1 + P1.5 合并任务书。 |
| 2026-05-06 | 落地 IDE 路由与页、`StrategyIdeService`、元数据解析与 `strategy_type` 列、模板页入口与类型筛选；母方案 §7.2 路由说明更新。 |
| 2026-05-06 | §3.2 / §3.4：IDE 内 AI 辅助（辩论跳转 + CodeAssist 修订）、同模板页 **BacktestRunDrawer** 查看完整回测结果；辩论页 `returnTo` 返回 IDE。 |

---

## 8. 部署与迁移

- 数据库：执行 `backend/migrations/070_strategy_templates_strategy_type.up.sql`（与既有 `strategy_templates` 兼容）。  
- **strategy-service** 镜像需包含新路由（与后端 `ANTRADER_STRATEGY_SERVICE_URL` 指向实例一致）。
