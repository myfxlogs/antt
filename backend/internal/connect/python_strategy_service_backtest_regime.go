package connect

import (
	"encoding/json"
	"math"
	"strconv"
	"time"

	"anttrader/internal/regime"
	"anttrader/internal/repository"
	"anttrader/internal/service"
)

// computeRegimeAnalysis runs market regime detection on klines, cross-references
// trades, and produces per-regime performance breakdown. Returns JSON-serialized
// analysis, or nil if klines are insufficient.
func computeRegimeAnalysis(klines []*service.KlineResponse, trades []service.BacktestTradePython) []byte {
	if len(klines) < 20 {
		return nil
	}
	cfg := repository.DefaultRegimeConfig()

	// Classify each 20-bar window
	type regimeSegment struct {
		Regime string  `json:"regime"`
		Start  int64   `json:"start_ts"`
		End    int64   `json:"end_ts"`
		Conf   float64 `json:"confidence"`
	}
	var segments []regimeSegment
	windowSize := 20
	for start := 0; start+windowSize <= len(klines); start++ {
		window := klines[start : start+windowSize]
		rLabel, conf, _ := regime.DetectRegimeFeatures(klinesToRegimeBars(window), cfg)
		startTs := parseKlineTimestamp(window[0].OpenTime)
		endTs := parseKlineTimestamp(window[windowSize-1].CloseTime)
		segments = append(segments, regimeSegment{
			Regime: rLabel,
			Start:  startTs,
			End:    endTs,
			Conf:   conf,
		})
	}

	// Merge adjacent same-regime segments
	var merged []regimeSegment
	for _, seg := range segments {
		if len(merged) > 0 && merged[len(merged)-1].Regime == seg.Regime {
			merged[len(merged)-1].End = seg.End
		} else {
			merged = append(merged, seg)
		}
	}

	// Cross-reference trades with regime segments
	type regimeStats struct {
		TradeCount    int     `json:"trade_count"`
		NetProfit     float64 `json:"net_profit"`
		WinCount      int     `json:"win_count"`
		LossCount     int     `json:"loss_count"`
		WinRate       float64 `json:"win_rate"`
		MaxDrawdown   float64 `json:"max_drawdown"`
		AvgHoldingSec float64 `json:"avg_holding_sec"`
		Sharpe        float64 `json:"sharpe"`
	}
	perRegime := map[string]*regimeStats{
		"trend_up":        {},
		"trend_down":      {},
		"high_volatility": {},
		"range":           {},
	}

	// Classify each trade into a regime based on its open timestamp
	tradeRegimes := make([]string, len(trades))
	for i, trade := range trades {
		for _, seg := range merged {
			if trade.OpenTs >= seg.Start && trade.OpenTs <= seg.End {
				tradeRegimes[i] = seg.Regime
				break
			}
		}
		// If no match, find closest segment
		if tradeRegimes[i] == "" {
			closest := ""
			minDist := int64(1<<63 - 1)
			for _, seg := range merged {
				dist := abs64(trade.OpenTs - seg.Start)
				if dist < minDist {
					minDist = dist
					closest = seg.Regime
				}
			}
			tradeRegimes[i] = closest
		}
	}

	// Aggregate per regime
	for i, trade := range trades {
		regime := tradeRegimes[i]
		if regime == "" {
			regime = "range"
		}
		s := perRegime[regime]
		if s == nil {
			s = &regimeStats{}
			perRegime[regime] = s
		}
		s.TradeCount++
		s.NetProfit += trade.PnL - trade.Commission
		if trade.PnL-trade.Commission > 0 {
			s.WinCount++
		} else {
			s.LossCount++
		}
		if trade.CloseTs > trade.OpenTs {
			s.AvgHoldingSec += float64(trade.CloseTs - trade.OpenTs)
		}
	}

	// Compute derived metrics per regime: win_rate, avg_holding, max_drawdown, sharpe
	for regime, s := range perRegime {
		if s.TradeCount > 0 {
			s.WinRate = math.Round(float64(s.WinCount)/float64(s.TradeCount)*10000) / 10000
			s.AvgHoldingSec = math.Round(s.AvgHoldingSec / float64(s.TradeCount))
		}
		// Per-regime max_drawdown via cumulative PnL tracking
		var pnls []float64
		cumPnL := 0.0
		peak := 0.0
		maxDD := 0.0
		for i, trade := range trades {
			if tradeRegimes[i] != regime {
				continue
			}
			pnl := trade.PnL - trade.Commission
			pnls = append(pnls, pnl)
			cumPnL += pnl
			if cumPnL > peak {
				peak = cumPnL
			}
			if dd := peak - cumPnL; dd > maxDD {
				maxDD = dd
			}
		}
		s.MaxDrawdown = math.Round(maxDD*100) / 100

		// Per-regime Sharpe ratio: mean(pnl) / std(pnl)
		if len(pnls) >= 2 {
			mean := 0.0
			for _, p := range pnls {
				mean += p
			}
			mean /= float64(len(pnls))
			variance := 0.0
			for _, p := range pnls {
				diff := p - mean
				variance += diff * diff
			}
			variance /= float64(len(pnls))
			if std := math.Sqrt(variance); std > 1e-12 {
				s.Sharpe = math.Round(mean/std*10000) / 10000
			}
		}
	}

	// Count bars per regime
	counts := map[string]int{}
	for _, seg := range merged {
		counts[seg.Regime]++
	}

	// Remove empty regimes
	for r, s := range perRegime {
		if s.TradeCount == 0 {
			delete(perRegime, r)
		}
	}

	result := map[string]any{
		"model_version":         "rule-v1",
		"segments":              merged,
		"bar_counts":            counts,
		"total_bars":            len(klines),
		"performance_by_regime": perRegime,
	}
	b, _ := json.Marshal(result)
	return b
}

func parseKlineTimestamp(s string) int64 {
	// Try Unix timestamp (seconds)
	if ts, err := strconv.Atoi(s); err == nil {
		return int64(ts)
	}
	// Try RFC3339 / ISO format
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.Unix()
	}
	return 0
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}
