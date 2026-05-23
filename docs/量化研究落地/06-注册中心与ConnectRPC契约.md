# 06 注册中心与 ConnectRPC 契约

> **版本**: v2 (2026-05-09)
> **变更摘要**: 新增 `ResearchUniverseService` / `ResearchFeatureSetService` / `ResearchLineageService` / `ResearchPaperTradingService`；RBAC 矩阵与服务级权限到方法级映射；明确“研究模式”回测字段 `ResearchBacktestRequest/Result`；公共消息补 `CostProfile/ExecutionModel/PortfolioRule/ResearchSubject`。

## 1. Proto 文件清单与拆分（每个 ≤ 800 行）

| Proto 文件 | 服务 | 主要 RPC |
|------------|------|---------|
| `proto/research_dataset.proto` | `ResearchDatasetService` | ListAccounts / ListSymbols / BuildDataset / GetDataset / ExportBars(stream) / InvalidateDataset |
| `proto/research_universe.proto` | `ResearchUniverseService` | Create / Update / Delete / List / Resolve |
| `proto/research_feature_set.proto` | `ResearchFeatureSetService` | Create / Update / List / Get / Approve / Deprecate |
| `proto/research_hypothesis.proto` | `ResearchHypothesisService` | Create / Get / List / Archive |
| `proto/research_factor.proto` | `ResearchFactorService` | List / Get / RunSingleFactorTest / Stream / Approve / Deprecate |
| `proto/research_signal.proto` | `ResearchSignalService` | List / Get / RunSignalTest / Approve |
| `proto/research_model.proto` | `ResearchModelService` | TrainModel / StreamTrain / List / Get / Promote / Rollback / Shadow / Compare |
| `proto/research_robustness.proto` | `ResearchRobustnessService` | RunRobustness / Stream / Get |
| `proto/research_lineage.proto` | `ResearchLineageService` | Trace / Subscribe / DetectDrift |
| `proto/research_paper_trading.proto` | `ResearchPaperTradingService` | Start / Stop / Get / List / Stream |
| `proto/research_report.proto` | `ResearchReportService` | List / Get / Export / Compare |
| `proto/research_task.proto` | `ResearchTaskService` | List / Get / Cancel / StreamEvents |

如某个 proto 接近 800 行，进一步按 `_messages.proto` / `_service.proto` 拆分（与项目既有 `debate_v2_*` 拆分约定一致）。

## 2. 公共消息约定

```proto
message ResearchTask {
  string task_id = 1;
  string kind = 2;           // 'dataset_build' | 'factor_test' | 'model_train' | 'robustness'
  string status = 3;         // 'queued|running|succeeded|failed|cancelled'
  string subject_kind = 4;   // 'factor'|'signal'|'model'
  string subject_id = 5;
  google.protobuf.Timestamp created_at = 6;
  google.protobuf.Timestamp finished_at = 7;
  string error = 8;
  bool is_terminal = 9;      // 后端权威
  bool is_succeeded = 10;    // 后端权威
}

message PerfMetrics {
  double cagr = 1;
  double sharpe = 2;
  double sortino = 3;
  double calmar = 4;
  double max_dd = 5;
  double win_rate = 6;
  double profit_factor = 7;
  double expectancy = 8;
  double turnover = 9;
}

message ResearchSubject {
  string kind = 1;        // 'factor'|'signal'|'model'|'composite'
  string id = 2;
  string version = 3;
}

message CostProfile {
  double fee_bps = 1;
  double slippage_bps = 2;
  double swap_long = 3;
  double swap_short = 4;
  string source = 5;      // 'symbol_meta'|'manual'|'historical_avg'
}

enum ExecutionModel {
  EXECUTION_CONST = 0;
  EXECUTION_SQRT = 1;
  EXECUTION_ALMGREN_CHRISS = 2;
}

enum PortfolioRule {
  PORTFOLIO_NONE = 0;     // 单标的
  PORTFOLIO_HRP = 1;
  PORTFOLIO_RP = 2;
  PORTFOLIO_MV_SHRINKAGE = 3;
  PORTFOLIO_BLACK_LITTERMAN = 4;
}

message ResearchBacktestRequest {
  string dataset_id = 1;
  ResearchSubject subject = 2;
  CostProfile cost_profile = 3;
  ExecutionModel execution_model = 4;
  PortfolioRule portfolio = 5;
  string rebalance = 6;
  string hypothesis_id = 7;
  string experiment_id = 8;
  string image_digest = 9;
}

message ResearchBacktestResult {
  PerfMetrics metrics = 1;
  bytes equity_curve_lttb = 2;
  string reproducibility_bundle = 3;
  bool is_terminal = 4;
  bool is_succeeded = 5;
}
```

> **关键**：所有"是否终态"、"是否成功"统一由后端字段表达（沿用项目里 `BacktestRun` 的 `is_terminal`/`is_succeeded` 模式），前端不在客户端推断。

## 3. 后端服务结构（Go）

```
backend/internal/research/
  service/
    research_service.go        ≤ 300 行（聚合门面，仅做编排与权限）
    dataset_builder.go         ≤ 300 行
    universe_service.go        ≤ 250 行
    feature_set_service.go     ≤ 250 行
    hypothesis_service.go      ≤ 250 行
    factor_registry.go         ≤ 300 行
    signal_registry.go         ≤ 300 行
    model_registry.go          ≤ 300 行（含 Promote/Rollback/Shadow）
    robustness_service.go      ≤ 300 行
    report_registry.go         ≤ 200 行
    lineage_service.go         ≤ 300 行
    experiment_tracker.go      ≤ 300 行
    audit_log.go               ≤ 200 行（hash chain）
    paper_trading_bridge.go    ≤ 300 行
    context_assembler.go       ≤ 250 行
  repository/
    research_dataset_repo.go、research_universe_repo.go、research_feature_set_repo.go
    research_factor_repo.go、research_signal_repo.go、research_model_repo.go
    research_report_repo.go、research_hypothesis_repo.go
    research_lineage_repo.go、research_experiment_repo.go
    research_audit_log_repo.go、research_paper_trading_repo.go
  transport/connect/
    research_dataset_service.go、research_universe_service.go
    research_feature_set_service.go、research_hypothesis_service.go
    research_factor_service.go、research_signal_service.go
    research_model_service.go、research_robustness_service.go
    research_lineage_service.go、research_paper_trading_service.go
    research_report_service.go、research_task_service.go
```

注册位置：`backend/internal/transport/connect/register.go`（已存在），逐项追加。

## 4. 任务编排

首期使用现有 `Server.Start` 中已存在的 worker 模式：

- `research/runner` — 后台 goroutine，从 `research_task` 表取 `queued` 任务
- 通过 ConnectRPC 调用 strategy-service 的研究端点（同 backtest 现有桥接模式）
- 任务事件以 `StreamEvents` 推送到前端（沿用 stream_events 拆分）

## 5. 与策略生成器对接（ContextAssembler）

新增 `proto/strategy_ai_context.proto`（在策略生成器侧消费）：

```proto
service StrategyAIContextService {
  rpc Assemble(AssembleContextRequest) returns (StrategyAIContext);
}

message StrategyAIContext {
  Instrument instrument = 1;
  Regime regime = 2;
  repeated string indicators_whitelist = 3;
  Account account = 4;
  RiskBudget risk_budget = 5;
  repeated FactorCard available_factors = 6;
  repeated SignalCard available_signals = 7;
  repeated ModelCard available_models = 8;
  repeated string evaluation_metrics = 9;
}
```

- `available_factors/signals/models` 仅来自 `status=approved`
- AI 输出策略时只能引用上下文中提供的 ID，后端机器校验，越权直接拒绝

## 6. 鉴权与权限

- 所有 RPC 走现有 JWT 中间件
- 资源按 `owner_id` 隔离；管理员全局可见

### 6.1 角色 × RPC 矩阵（节选，完整表见 05 §4.6）

| RPC | researcher | reviewer | risk_officer | production_approver |
|-----|------------|----------|--------------|---------------------|
| Build/List/Get 各资源 | ✓ | ✓ | ✓（只读） | ✓（只读） |
| Run* / Train* / RunRobustness | ✓ | ✓ | ✗ | ✗ |
| Approve* (factor/signal/model) | ✗ | ✓ | ✗ | ✗ |
| ResearchPaperTradingService.Start | ✗ | ✓ | ✓ | ✓ |
| Production approval (升级到可下真单) | ✗ | ✗ | ✓ | ✓ |
| Deprecate* | ✗ | ✓ | ✓ | ✓ |

- 后端在中间件中将 `ctx.user.role` 与 RPC 名照表检查；不匹配返回 `permission_denied`。
- `Approve` 与 Production approval 的操作人不允许为同人（后端检查同产物历史记录）。
- 新增权限 key：`research.approve`、`research.risk_approve`、`research.deprecate`、`research.paper_trading.manage`。

## 7. 验收标准

- 12 个 proto 文件都 ≤ 800 行，无单文件超限
- 全部 RPC 默认走 ConnectRPC，未引入新业务 REST
- 注册到 `register.go` 后 `make verify` + `npm run build` + `make check-lines` 均通过
- ContextAssembler 输出可被策略生成器无感消费（覆盖现有上下文 §8 字段）
