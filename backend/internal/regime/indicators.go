package regime

import (
	"math"
)

// BuiltinIndicators holds all computed technical indicators for a set of klines.
type BuiltinIndicators struct {
	ADX                 float64 `json:"adx"`
	ATR                 float64 `json:"atr"`
	ATRPercent          float64 `json:"atr_percent"`
	RSI                 float64 `json:"rsi"`
	BollingerBandwidth  float64 `json:"bollinger_bandwidth"`
	BollingerPercentB   float64 `json:"bollinger_percent_b"`
	MACDLine            float64 `json:"macd_line"`
	MACDSignal          float64 `json:"macd_signal"`
	MACDHistogram       float64 `json:"macd_histogram"`
	CCI                 float64 `json:"cci"`
	OBVTrend            float64 `json:"obv_trend"`
	MATrend5            float64 `json:"ma_trend_5"`
	MATrend10           float64 `json:"ma_trend_10"`
	MATrend20           float64 `json:"ma_trend_20"`
	KeltnerWidth        float64 `json:"keltner_width"`
	SupportProximity    float64 `json:"support_proximity"`
	ResistanceProximity float64 `json:"resistance_proximity"`
	PivotCount          int     `json:"pivot_count"`
	VolumeRatio         float64 `json:"volume_ratio"`
}

// ComputeBuiltinIndicators calculates all standard technical indicators from klines.
// Exported for use by the DSL evaluator (indicator/dsl package).
func ComputeBuiltinIndicators(klines []Bar) BuiltinIndicators {
	return computeBuiltinIndicators(klines)
}

// computeBuiltinIndicators calculates all standard technical indicators from klines.
func computeBuiltinIndicators(klines []Bar) BuiltinIndicators {
	closes := make([]float64, len(klines))
	highs := make([]float64, len(klines))
	lows := make([]float64, len(klines))
	volumes := make([]float64, len(klines))
	for i, k := range klines {
		closes[i] = k.ClosePrice
		highs[i] = k.HighPrice
		lows[i] = k.LowPrice
		volumes[i] = float64(k.Volume)
	}

	ind := BuiltinIndicators{}

	// ADX (14-period)
	ind.ADX = computeADX(highs, lows, closes, 14)

	// ATR (14-period)
	ind.ATR, ind.ATRPercent = computeATR(highs, lows, closes, 14)

	// RSI (14-period)
	ind.RSI = computeRSI(closes, 14)

	// Bollinger Bands (20-period, 2 stddev)
	ind.BollingerBandwidth, ind.BollingerPercentB = computeBollinger(closes, 20, 2.0)

	// MACD (12/26/9)
	ind.MACDLine, ind.MACDSignal, ind.MACDHistogram = computeMACD(closes, 12, 26, 9)

	// CCI (20-period)
	ind.CCI = computeCCI(highs, lows, closes, 20)

	// OBV trend
	ind.OBVTrend = computeOBVTrend(closes, volumes)

	// MA trends
	ind.MATrend5 = computeMATrend(closes, 5)
	ind.MATrend10 = computeMATrend(closes, 10)
	ind.MATrend20 = computeMATrend(closes, 20)

	// Keltner Channel width (20-period, 2 ATR)
	ind.KeltnerWidth = computeKeltnerWidth(highs, lows, closes, 20, 2.0)

	// Support/Resistance proximity
	ind.SupportProximity, ind.ResistanceProximity = computeSRProximity(highs, lows, closes)

	// Pivot count
	ind.PivotCount = countPivots(highs, lows, closes, 5)

	// Volume ratio
	ind.VolumeRatio = computeVolumeRatio(volumes, 20)

	return ind
}

func computeADX(highs, lows, closes []float64, period int) float64 {
	n := len(closes)
	if n < period+1 {
		return 0
	}
	tr := make([]float64, n)
	plusDM := make([]float64, n)
	minusDM := make([]float64, n)
	for i := 1; i < n; i++ {
		tr[i] = max3(highs[i]-lows[i], math.Abs(highs[i]-closes[i-1]), math.Abs(lows[i]-closes[i-1]))
		upMove := highs[i] - highs[i-1]
		downMove := lows[i-1] - lows[i]
		if upMove > downMove && upMove > 0 {
			plusDM[i] = upMove
		}
		if downMove > upMove && downMove > 0 {
			minusDM[i] = downMove
		}
	}
	atr := wilderSmooth(tr, period)
	sPlusDM := wilderSmooth(plusDM, period)
	sMinusDM := wilderSmooth(minusDM, period)
	if atr == 0 {
		return 0
	}
	plusDI := 100 * sPlusDM / atr
	minusDI := 100 * sMinusDM / atr
	dxSum := plusDI + minusDI
	if dxSum == 0 {
		return 0
	}
	dx := 100 * math.Abs(plusDI-minusDI) / dxSum
	// Smooth DX to get ADX
	adx := dx
	if n >= period*2 {
		sum := 0.0
		start := n - period
		for i := start; i < n; i++ {
			diPlus := 0.0
			diMinus := 0.0
			a := wilderSmooth(tr[:i+1], period)
			if a > 0 {
				diPlus = 100 * wilderSmooth(plusDM[:i+1], period) / a
				diMinus = 100 * wilderSmooth(minusDM[:i+1], period) / a
			}
			d := diPlus + diMinus
			if d > 0 {
				sum += 100 * math.Abs(diPlus-diMinus) / d
			}
		}
		adx = sum / float64(period)
	}
	return math.Round(adx*100) / 100
}

func wilderSmooth(data []float64, period int) float64 {
	if len(data) < period {
		return 0
	}
	sum := 0.0
	for i := 0; i < period; i++ {
		sum += data[i]
	}
	result := sum
	for i := period; i < len(data); i++ {
		result = result - result/float64(period) + data[i]
	}
	return result / float64(period)
}

func computeATR(highs, lows, closes []float64, period int) (float64, float64) {
	n := len(closes)
	if n < 2 {
		return 0, 0
	}
	tr := make([]float64, n)
	for i := 1; i < n; i++ {
		tr[i] = max3(highs[i]-lows[i], math.Abs(highs[i]-closes[i-1]), math.Abs(lows[i]-closes[i-1]))
	}
	atr := wilderSmooth(tr, period)
	lastClose := closes[n-1]
	atrPct := 0.0
	if lastClose > 0 {
		atrPct = atr / lastClose
	}
	return math.Round(atr*10000) / 10000, math.Round(atrPct*10000) / 10000
}

func computeRSI(closes []float64, period int) float64 {
	n := len(closes)
	if n < period+1 {
		return 50
	}
	gains, losses := 0.0, 0.0
	for i := n - period; i < n; i++ {
		diff := closes[i] - closes[i-1]
		if diff > 0 {
			gains += diff
		} else {
			losses += -diff
		}
	}
	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)
	if avgLoss == 0 {
		return 100
	}
	rs := avgGain / avgLoss
	return math.Round((100-100/(1+rs))*100) / 100
}

func computeBollinger(closes []float64, period int, multiplier float64) (float64, float64) {
	n := len(closes)
	if n < period {
		return 0, 0
	}
	slice := closes[n-period:]
	mean := 0.0
	for _, v := range slice {
		mean += v
	}
	mean /= float64(period)
	variance := 0.0
	for _, v := range slice {
		d := v - mean
		variance += d * d
	}
	stddev := math.Sqrt(variance / float64(period))
	upper := mean + multiplier*stddev
	lower := mean - multiplier*stddev
	lastClose := closes[n-1]
	bandwidth := 0.0
	percentB := 0.0
	if mean > 0 {
		bandwidth = (upper - lower) / mean
	}
	if upper-lower > 0 {
		percentB = (lastClose - lower) / (upper - lower)
	}
	return math.Round(bandwidth*10000) / 10000, math.Round(percentB*10000) / 10000
}

func computeMACD(closes []float64, fast, slow, signal int) (float64, float64, float64) {
	n := len(closes)
	if n < slow+signal {
		return 0, 0, 0
	}
	fastEMA := ema(closes, fast)
	slowEMA := ema(closes, slow)
	macdLine := fastEMA - slowEMA

	// Compute signal line from MACD values
	macdValues := make([]float64, n)
	for i := 0; i < n; i++ {
		f := ema(closes[:i+1], fast)
		s := ema(closes[:i+1], slow)
		macdValues[i] = f - s
	}
	signalLine := ema(macdValues[n-signal:], signal)
	histogram := macdLine - signalLine
	return math.Round(macdLine*10000) / 10000, math.Round(signalLine*10000) / 10000, math.Round(histogram*10000) / 10000
}

func ema(data []float64, period int) float64 {
	n := len(data)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return data[0]
	}
	multiplier := 2.0 / float64(period+1)
	emaVal := data[0]
	for i := 1; i < n; i++ {
		emaVal = (data[i]-emaVal)*multiplier + emaVal
	}
	return emaVal
}

func computeCCI(highs, lows, closes []float64, period int) float64 {
	n := len(closes)
	if n < period {
		return 0
	}
	tp := make([]float64, n)
	for i := 0; i < n; i++ {
		tp[i] = (highs[i] + lows[i] + closes[i]) / 3.0
	}
	slice := tp[n-period:]
	mean := 0.0
	for _, v := range slice {
		mean += v
	}
	mean /= float64(period)
	mad := 0.0
	for _, v := range slice {
		mad += math.Abs(v - mean)
	}
	mad /= float64(period)
	if mad == 0 {
		return 0
	}
	cci := (tp[n-1] - mean) / (0.015 * mad)
	return math.Round(cci*100) / 100
}

func computeOBVTrend(closes, volumes []float64) float64 {
	n := len(closes)
	if n < 2 {
		return 0
	}
	obv := make([]float64, n)
	for i := 1; i < n; i++ {
		obv[i] = obv[i-1]
		if closes[i] > closes[i-1] {
			obv[i] += volumes[i]
		} else if closes[i] < closes[i-1] {
			obv[i] -= volumes[i]
		}
	}
	// OBV trend: ratio of recent OBV change to total
	first := obv[0]
	last := obv[n-1]
	if first == 0 && last == 0 {
		return 0
	}
	trend := 1.0
	if math.Abs(first) > 0.01 {
		trend = last / first
	}
	return math.Round(trend*10000) / 10000
}

func computeMATrend(closes []float64, period int) float64 {
	n := len(closes)
	if n < period {
		return 0
	}
	sum := 0.0
	for i := n - period; i < n; i++ {
		sum += closes[i]
	}
	ma := sum / float64(period)
	lastClose := closes[n-1]
	if ma == 0 {
		return 0
	}
	// Ratio of price to MA (1.0 = at MA, >1 = above, <1 = below)
	return math.Round((lastClose/ma)*10000) / 10000
}

func computeKeltnerWidth(highs, lows, closes []float64, period int, atrMult float64) float64 {
	n := len(closes)
	if n < period {
		return 0
	}
	sum := 0.0
	for i := n - period; i < n; i++ {
		sum += closes[i]
	}
	emaMid := sum / float64(period)
	atr, _ := computeATR(highs, lows, closes, period)
	upper := emaMid + atrMult*atr
	lower := emaMid - atrMult*atr
	if emaMid > 0 {
		return math.Round(((upper-lower)/emaMid)*10000) / 10000
	}
	return 0
}

func computeSRProximity(highs, lows, closes []float64) (float64, float64) {
	n := len(closes)
	if n < 10 {
		return 1, 1
	}
	// Simple support/resistance: recent swing highs/lows
	lookback := 10
	if n < lookback {
		lookback = n
	}
	recentHigh := highs[n-lookback]
	recentLow := lows[n-lookback]
	for i := n - lookback; i < n; i++ {
		if highs[i] > recentHigh {
			recentHigh = highs[i]
		}
		if lows[i] < recentLow {
			recentLow = lows[i]
		}
	}
	lastClose := closes[n-1]
	supportProx := 1.0
	resistanceProx := 1.0
	if recentLow > 0 {
		supportProx = lastClose / recentLow
	}
	if recentHigh > 0 {
		resistanceProx = lastClose / recentHigh
	}
	return math.Round(supportProx*10000) / 10000, math.Round(resistanceProx*10000) / 10000
}

func countPivots(highs, lows, closes []float64, window int) int {
	n := len(closes)
	if n < window*2+1 {
		return 0
	}
	count := 0
	// Use highs for pivot highs
	for i := window; i < n-window; i++ {
		isPivotHigh := true
		isPivotLow := true
		for j := i - window; j <= i+window; j++ {
			if j == i {
				continue
			}
			if highs[j] >= highs[i] {
				isPivotHigh = false
			}
			if lows[j] <= lows[i] {
				isPivotLow = false
			}
		}
		if isPivotHigh || isPivotLow {
			count++
		}
	}
	return count
}

func computeVolumeRatio(volumes []float64, period int) float64 {
	n := len(volumes)
	if n < period {
		return 1
	}
	recentSum := 0.0
	olderSum := 0.0
	for i := n - period; i < n; i++ {
		recentSum += volumes[i]
	}
	start := n - period*2
	if start < 0 {
		start = 0
	}
	count := 0
	for i := start; i < n-period; i++ {
		olderSum += volumes[i]
		count++
	}
	recentAvg := recentSum / float64(period)
	var olderAvg float64
	if count > 0 {
		olderAvg = olderSum / float64(count)
	}
	if olderAvg == 0 {
		return 1
	}
	return math.Round((recentAvg/olderAvg)*10000) / 10000
}

func max3(a, b, c float64) float64 {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}
