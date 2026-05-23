你现在的方向，其实已经进入了：

> “AI 辅助策略研究（AI-assisted quantitative research）”

这里最关键的问题不是：

“AI 会不会写策略”

而是：

## 你给 AI 的“市场状态信息”够不够完整。

如果输入信息不完整，AI 就会：

* 自由发挥
* 过拟合
* 编造逻辑
* 写出“看起来合理”的垃圾策略

真正专业的做法是：

# 把 AI 当成：

* 策略研究员
* 因子分析器
* 模式发现器

而不是：

* 神谕
* 预测未来的黑盒

---

# 一、你真正应该提供给 AI 的核心信息

你需要给 AI 的，不是“几十个指标”。

而是：

## 市场状态（Market State）

核心可以分成：

---

# 1. 价格结构（必须）

这是最基础输入。

必须：

* Open
* High
* Low
* Close

简称 OHLC。

---

建议再增加：

* candle body
* upper wick
* lower wick

例如：

```json
{
  "open": 3320.5,
  "high": 3328.2,
  "low": 3318.1,
  "close": 3325.6,
  "body_size": 5.1,
  "upper_wick": 2.6,
  "lower_wick": 2.4
}
```

因为：

K线结构本身就是信息。

---

# 2. 波动率（非常重要）

AI 不知道：

现在是：

* 平静市场
* 疯狂市场

所以必须给：

---

## ATR（最推荐）

ATR = \frac{1}{n}\sum_{i=1}^{n} TR_i

建议：

* ATR(14)
* ATR 相对值
* ATR / price

---

## 标准差波动率

例如：

```json
{
  "volatility_20": 0.012
}
```

---

# 3. 趋势状态（必须）

AI 不知道：

现在：

* 趋势
* 震荡
* 反转

所以要提供：

---

## MA 系列

最常用：

* MA20
* MA50
* MA200

以及：

```json
{
  "price_above_ma20": true,
  "ma20_slope": 0.42
}
```

---

## ADX（强烈推荐）

这是：

“趋势强度”

而不是方向。

例如：

```json
{
  "adx_14": 31.5
}
```

经验：

* <20 震荡
* > 25 趋势

这对 AI 很重要。

---

# 4. 成交量（必须）

很多 AI 策略失败：

因为没有 volume。

至少：

* volume
* volume_ma20
* relative_volume

例如：

```json
{
  "volume": 12500,
  "relative_volume": 1.8
}
```

---

# 5. 市场微观结构（黄金非常重要）

如果做 XAUUSD：

建议提供：

---

## spread

这是实盘核心。

```json
{
  "spread": 28
}
```

很多策略：

回测赚钱。

实盘亏：

spread 扩大。

---

## tick volatility

例如：

1分钟内 tick 变化次数。

新闻行情极重要。

---

## session

黄金非常依赖交易时段。

必须告诉 AI：

现在属于：

* 亚洲盘
* 欧洲盘
* 美盘

例如：

```json
{
  "session": "NY"
}
```

---

# 6. 时间信息（强烈推荐）

很多市场有时间规律。

例如黄金：

* 美盘最活跃
* 非农波动最大
* 周五特殊

建议：

```json
{
  "hour": 14,
  "day_of_week": 5
}
```

---

# 7. 新闻/宏观状态（高级但非常有价值）

黄金特别重要。

建议：

---

## 经济事件

例如：

```json
{
  "high_impact_news_in_30m": true
}
```

---

## 美元指数 DXY

黄金和美元负相关。

---

## 美债收益率

黄金高度相关。

---

# 二、哪些指标是“真正有价值”的

很多指标本质重复。

---

# AI 最值得输入的指标（核心）

我会优先：

| 类型   | 推荐              |
| ---- | --------------- |
| 趋势   | MA, EMA, ADX    |
| 波动率  | ATR, StdDev     |
| 动量   | RSI             |
| 成交量  | Relative Volume |
| 微观结构 | Spread          |
| 时间   | Session         |
| 风险   | Drawdown        |

---

# 三、很多指标其实是重复信息

例如：

---

## RSI / Stochastic / CCI

本质：

都在描述：

* 超买超卖
* 动量变化

没必要全给。

---

## MA / EMA / VWAP

本质：

都是趋势平滑。

---

## MACD

本质：

EMA 差值。

---

# 四、最关键的一点：

# 不要只给“指标值”

你更应该给：

# “市场状态标签”

例如：

```json
{
  "trend": "bullish",
  "volatility_regime": "high",
  "session": "NY",
  "spread_state": "normal",
  "market_structure": "breakout"
}
```

这比：

单纯 RSI=63

更重要。

---

# 五、职业量化真正给 AI 的是什么？

不是：

“预测涨跌”

而是：

# 特征（Features）

例如：

---

## 原始特征

* return_1m
* return_5m
* return_1h

---

## 波动率特征

* ATR ratio
* realized volatility

---

## 趋势特征

* MA slope
* distance from MA

---

## 微结构特征

* spread
* tick imbalance

---

## 时间特征

* session
* hour
* day_of_week

---

## 风险特征

* rolling drawdown
* rolling Sharpe

---

# 六、你现在最适合的 AI 工作流（非常重要）

你现在：

* 本地模型
* llama.cpp
* qwen3.5
* Ubuntu
* OpenClaw

非常适合：

---

# AI 不直接生成策略

而是：

# AI 做“策略研究员”

---

正确流程：

---

## Step 1

Python 计算市场特征：

```python
features = {
    "atr": atr,
    "adx": adx,
    "rsi": rsi,
    "spread": spread,
    "session": session,
    "trend": trend
}
```

---

## Step 2

把特征喂给 AI：

```json
{
  "market_state": {
    "trend": "strong_bull",
    "adx": 35,
    "atr_regime": "high",
    "session": "NY"
  }
}
```

---

## Step 3

让 AI：

* 分析
* 解释
* 提出逻辑

例如：

> 当前属于高波动强趋势市场，
> 更适合 breakout 而非 mean reversion。

---

## Step 4

真正的策略逻辑：

仍然由：

* Python
* 回测系统
* 统计验证

决定。

---

# 七、真正危险的做法（不要这样）

很多人：

直接：

```text
给我一个黄金交易策略
```

然后 AI：

* MACD 金叉
* RSI 超卖
* 盈亏比 1:3

这基本没意义。

因为：

AI 没看到：

* spread
* 波动率
* session
* regime

---

# 八、你最应该先建立的“AI输入特征”

如果是黄金量化。

我会建议：

---

# 第一优先级（必须）

```text
OHLC
ATR
MA20/50
ADX
Volume
Spread
Session
Hour
```

---

# 第二优先级（增强）

```text
RSI
DXY
Bond Yield
News Flag
Volatility Regime
```

---

# 第三优先级（高级）

```text
Tick imbalance
Order flow
Liquidity sweep
CVD
DOM
```

---

# 九、真正专业的核心思想

AI 不应该：

# “预测市场”

而应该：

# “识别市场状态”

因为：

不同市场状态：

适合不同策略。

例如：

| 市场状态  | 适合策略           |
| ----- | -------------- |
| 强趋势   | breakout       |
| 低波动震荡 | mean reversion |
| 高波动新闻 | momentum scalp |
| 点差扩大  | 停止交易           |

这才是专业量化的核心。
