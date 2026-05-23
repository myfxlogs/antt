# 回测 Job 资源配额说明

> **定位**：与 **`docs/未完成/项目用户体验与工程化落地计划.md`** **WP4.4** 及 **`docs/已完成/项目用户体验与工程化优化改进方案全文完成度清单.md`** §10.2 对齐——说明 **PythonStrategyService.StartBacktestRun** 路径上**已存在**的限流维度（无需新增 REST；配置走动态配置服务）。

## 1. 生效位置

- 文件：**`backend/internal/connect/python_strategy_service_backtest_runs.go`**  
- 在创建 pending run 之前依次检查下列条件；不满足时返回 Connect **`ResourceExhausted`**。

## 2. 动态配置键（`DynamicConfigService`）

| 键 | 默认值（代码内 fallback） | 含义 |
|----|--------------------------|------|
| `backtest.max_active_per_user` | 2 | 该用户处于「活跃」状态的回测数量上限 |
| `backtest.max_active_per_account` | 1 | 单账户活跃回测上限 |
| `backtest.max_pending_per_user` | 10 | 用户 pending 队列长度上限 |
| `backtest.max_start_per_minute` | 6 | 每用户 **1 分钟内** 发起回测次数上限 |

计数实现见 **`internal/repository/backtest_run_repository.go`** 及 **`BacktestRunService`** 相关方法。

## 3. 运维说明

- 若 `dynamicCfg` 不可用，各键使用上表默认值。  
- 调大前请评估 **strategy-service** 与宿主 CPU/内存；与 **`docs/进行中/ops/strategy-service容器权限说明.md`** 中的网络隔离策略一并评审。

## 4. 修订

| 日期 | 说明 |
|------|------|
| 2026-05-06 | 初版：登记现有键与语义，与 WP4.4 全文清单对齐。 |
