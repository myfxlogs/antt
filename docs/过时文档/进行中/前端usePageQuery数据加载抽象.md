# 前端 `usePageQuery` 数据加载抽象（WP3.3 / 专项 §9.3）

> **定位**：落实 **[项目用户体验与工程化落地计划.md](../未完成/项目用户体验与工程化落地计划.md)** **WP3.3**（Job/SSE 统一 hooks 的 **Unary 列表/首屏** 侧）与专项 **§9.3** 的**可复用第一步**。

## 1. 代码入口

| 能力 | 路径 |
|------|------|
| Hook | `frontend/src/hooks/usePageQuery.ts` |
| 已接入页面 | **策略域**：`StrategyAssetPage`；`MarketRegimeModelPage`；`StrategyExperimentPage`（首屏 unary；候选 / Job 仍独立；URL **`?templateId=`** 预选表单模板）；**`StrategySchedulePage`**（模板 + 账户 + 调度列表，`actionLoading` 与首屏 `listLoading` 分离）；**`StrategyTemplatePage`**（模板 + 账户；回测 runs 仍 **`useStrategyTemplateRuns`**）；**`StrategyTemplateAnchorPage`**（模板 unary + 生命周期 **`usePageQuery`**；健康弹窗 unary 在弹窗内触发）；**`StrategyScheduleLogsPage`**（调度详情、执行日志、订单历史 **三分离** `usePageQuery`）；**`MarketRegimePage`** / **`MarketRegimeIndicatorPage`**（`accountApi.list` + 按账户 `marketApi.getSymbols` **双** `usePageQuery`）。**系统与运营**：**`LogManagement`**（账户 unary；各 Tab 日志仍 `fetchLogs`）；**`OperationLogs`**；**`TradingMonitor`**；**`UserManagement`**；**`SystemConfig`**；**`admin/Dashboard`**（仪表盘 `Promise.all` 单 bundle）；**`AccountManagement`**（`usePageQuery` + **Zustand** 列表缓存；请求失败且无缓存时走 **`Alert`+重试**，有缓存则回退缓存数据）。**分析 / AI**：**`analytics/Summary`**（账户维度分析 + 宏观日历 **双** `usePageQuery`）；**`AISettings`**（`listAgents` + `listSystemAIConfigs` 并行；编辑态仍本地 `useState`，由 `data` 同步）。 |

## 2. 约定

- **`fetcher`**：必须 **`useCallback(() => Promise<T>, deps)`** 包装，闭包内捕获所有会影响请求结果的变量。
- **`refetch()`**：递增内部 tick，重新跑 `fetcher`；适用于提交/克隆成功后刷新。
- **不适用**：SSE、Connect 服务端流、Job 进度条等——仍用 **`useWatchBacktestRun`** 等专用抽象。

## 3. 后续（未在本迭代声称完成）

- 将 **`LogManagement`** 各 Tab 分页日志与筛选条件抽象为可组合 hook（或保持 `fetchLogs` + 文档化例外）。
- **`AccountManagement`**：已用 `usePageQuery`；与首屏「缓存命中即先展示」的 SWR 式体验若有产品差异，可再评估轻量 `prefetch` 选项（当前为失败回退缓存 + 成功写缓存）。
- 与 **Job/SSE** 共用的 **`useAsyncTask`** 或命名统一的 **`useJobStream`** 在辩论/回测域单独 PR。

## 4. 修订

| 日期 | 说明 |
|------|------|
| 2026-05-06 | 初版：`usePageQuery` + 策略资产页接入。 |
| 2026-05-06 | **市场状态模型管理**、**策略实验**页接入；错误区 **`Alert`+重试** 与 **`getErrorMessage`** 对齐 WP2.3。 |
| 2026-05-06 | **策略调度**、**策略模板**页首屏迁入 `usePageQuery`；调度页 **`listLoading`/`actionLoading`** 拆分避免与变更提交互抢状态。 |
| 2026-05-06 | **`StrategyScheduleLogsPage`** 三分离查询 + **`LogManagement`** 账户列表。 |
| 2026-05-06 | **管理后台**：`UserManagement`、`SystemConfig`、`admin/Dashboard`、`OperationLogs`、`TradingMonitor`；**分析**：`Summary`（分析 + 宏观双查询）；**AI**：`AISettings`；**市场状态**：`MarketRegimePage`、`MarketRegimeIndicatorPage`（账户 / 品种双查询）。 |
| 2026-05-06 | **`AccountManagement`** 迁入 `usePageQuery`（与 Zustand 缓存、变更后 `refetch` 并存）；上表「例外」表述删除。 |
| 2026-05-06 | 上表已接入页增 **`StrategyTemplateAnchorPage`**、**`StrategyExperimentPage`** 的 **`?templateId=`** 说明。 |
| 2026-05-06 | **`StrategyExperimentPage`**（`/strategy/experiments`）工作台 UX 与专项正文收口说明见 **`docs/已完成/策略实验与评分专项设计.md`** 文首；**`useJobStream` 全站统一**等仍属 §3「后续」。 |
