# 策略 AI 上下文注入实施方案

## 一、目标

实验提交后，Worker 将 regime 检测结果注入到 AI 策略生成的 prompt 中，使 LLM 感知当前市场环境，生成更贴合行情的策略代码。

## 二、当前链路

```
debate_v2_service.go → runCodeGenerationWithFeedback()
  └─ 构建 system prompt: 沙箱约束 + StrategyParamCatalog
  └─ 构建 user prompt: 用户描述 + 策略参数
  └─ 调用 LLM → 生成 Python 策略代码
  └─ 未附带任何市场环境信息
```

相关文件：

| 文件 | 函数 | 作用 |
|------|------|------|
| `backend/internal/service/debate_v2_service.go` | `runCodeGenerationWithFeedback` | 构建 prompt，调用 LLM |
| `backend/internal/service/debate_v2_advance_async.go` | `advanceCodeGeneration` | 异步版本的策略生成 |
| `backend/internal/service/strategy_param_catalog.go` | `BuildPromptSection` | 生成指标参数列表 |
| `backend/internal/service/experiment_regime_detect.go` | `Detect` | Worker 内部的 regime 检测 |
| `backend/internal/service/strategy_experiment_worker.go` | `runRegimePhase` | Worker 调用 detect，产出 regime 结果 |

## 三、注入点

### 3.1 注入时机

实验 Worker 的 `runExperiment` 中：

```go
// 当前 (strategy_experiment_worker.go:149)
regimeOutcome := w.runRegimePhase(ctx, exp, symbol, tf, from, to)

// regimeOutcome 包含：
// - Regime: "trend_up" / "trend_down" / "high_volatile" / "range"
// - Confidence: 0.85
// - StrategyFamilies: ["trend_following", "momentum"]
// - Features: {"adx": 28.5, "atr": 0.0012, ...}
```

regimeOutcome 在当前代码中已经存在，且在后续候选评分中使用（第 262-280 行）。它只需要额外被传递到 AI 策略生成调用中。

### 3.2 Prompt 注入内容

在 LLM system prompt 中追加以下区块：

```text
[当前市场环境检测结果]
- 市场体制: {regime_label} (置信度 {confidence}%)
- 检测模型版本: {model_version}
- 推荐的策略族: {strategy_families}
- 关键指标快照: adx={adx}, atr={atr}, rsi={rsi}, volatility={vol}...

[体制适配建议]
- trend_up / trend_down: 优先使用趋势跟踪策略，重视夏普比率和收益率
- high_volatile: 优先使用波动率突破策略，严格控制回撤和止损
- range: 优先使用均值回归策略，关注胜率和盈亏比
```

### 3.3 代码注入位置

**方案 A**（推荐）：在 `strategy_experiment_worker.go` 的实验评分完成后，将 regime 上下文持久化到 `strategy_experiments.market_regime_ref` 字段（该字段已存在），然后在 `debate_v2_service.go` 的策略生成入口读取。

**方案 B**：直接在 Worker 中调用 AI 策略生成时传递 regime 上下文。

推荐方案 A，因为：
- 数据持久化，后续复用
- 解耦 Worker 和 AI 调用
- `market_regime_ref` 字段已被 `StartStrategyExperiment` handler 写入

## 四、实施步骤

### Step 1：StrategyParamCatalog 增加 regime 段落

`strategy_param_catalog.go` 的 `BuildPromptSection` 新增参数：

```go
func BuildPromptSection(regime *RegimeContext) string {
    if regime == nil || regime.Regime == "" {
        return "[Market regime information not available]"
    }
    // 构建 regime 提示段落...
}
```

### Step 2：debate_v2 读取 regime 上下文

`debate_v2_service.go` 的 `runCodeGenerationWithFeedback` 增加 regime 参数：

```go
func (s *DebateV2Service) runCodeGenerationWithFeedback(
    ctx context.Context,
    userID uuid.UUID,
    session *V2Session,
    feedback string,
    regime *RegimeContext,  // 新增
) (string, error) {
```

在 system prompt 中调用 `BuildPromptSection(regime)`，将市场环境信息注入。

### Step 3：实验 Worker 传递 regime 到 AI

`strategy_experiment_worker.go` 在 `FinalizeSuccess` 之前，将 regime context 写入 `exp.MarketRegimeRef`。AI 策略生成入口从该字段读取。

### Step 4：前端展示 AI 使用的 regime 信息

策略生成结果页展示：「AI 在以下市场环境下生成此策略：trend_up（置信度 85%）」

## 五、文件改动清单

| 文件 | 改动 |
|------|------|
| `backend/internal/service/strategy_param_catalog.go` | `BuildPromptSection` 新增 regime 参数 |
| `backend/internal/service/debate_v2_service.go` | `runCodeGenerationWithFeedback` 接收并注入 regime |
| `backend/internal/service/debate_v2_advance_async.go` | 同上 |
| `backend/internal/service/strategy_experiment_worker.go` | 评分完成后写入 `MarketRegimeRef` |
| `backend/internal/service/ai_code_assist_service.go` | `ReviseCode` 可选注入 regime 上下文 |

## 六、验收标准

1. 创建实验提交后，Worker 检测 regime → 写入 `market_regime_ref`
2. AI 生成策略时，prompt 中包含「当前市场体制: trend_up（置信度 85%）」
3. 前端策略生成结果页展示 AI 使用的市场环境信息
4. 回归测试：不影响非实验场景的策略生成（手动编写、模板导入）
