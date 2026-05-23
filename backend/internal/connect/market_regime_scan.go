package connect

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"connectrpc.com/connect"

	v1 "anttrader/gen/proto"
	"anttrader/internal/interceptor"
	"anttrader/internal/regime"
	"anttrader/internal/repository"
	"anttrader/internal/service"
)

// ScanRegimeThresholds performs synchronous grid search over threshold parameters
func (s *MarketRegimeService) ScanRegimeThresholds(ctx context.Context, req *connect.Request[v1.ScanRegimeThresholdsRequest]) (*connect.Response[v1.ScanRegimeThresholdsResponse], error) {
	if s == nil || s.klineSvc == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("market regime service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	accountID, err := parseRequestUUID(req.Msg.GetAccountId())
	if err != nil {
		return nil, err
	}
	// Sprint C: enforce agent token account/symbol allowlist.
	if err := interceptor.RequireAgentAccountAllowed(ctx, req.Msg.GetAccountId()); err != nil {
		return nil, err
	}
	if err := interceptor.RequireAgentSymbolAllowed(ctx, req.Msg.GetSymbol()); err != nil {
		return nil, err
	}
	count := int(req.Msg.GetCount())
	if count <= 0 {
		count = 120
	}
	if count > 500 {
		count = 500
	}
	from := ""
	to := ""
	if req.Msg.GetFrom() != nil {
		from = req.Msg.GetFrom().AsTime().Format(time.RFC3339)
	}
	if req.Msg.GetTo() != nil {
		to = req.Msg.GetTo().AsTime().Format(time.RFC3339)
	}
	topN := int(req.Msg.GetTopN())
	if topN <= 0 {
		topN = 10
	}

	klines, err := s.klineSvc.GetKlines(ctx, userID, accountID, &service.KlineRequest{
		AccountID: accountID.String(),
		Symbol:    req.Msg.GetSymbol(),
		Timeframe: req.Msg.GetTimeframe(),
		From:      from,
		To:        to,
		Count:     count,
	})
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if len(klines) < 10 {
		return nil, connect.NewError(connect.CodeFailedPrecondition, errors.New("not enough klines for scanning"))
	}

	// Generate scan grid and score each combination
	type scoredCombo struct {
		cfg   repository.RegimeConfig
		score float64
		label string
	}
	var results []scoredCombo

	grid := scanGrid()
	for _, cfg := range grid {
		score := scoreConfig(klines, cfg)
		label := summarizeConfig(cfg, klines)
		results = append(results, scoredCombo{cfg: cfg, score: score, label: label})
	}

	// Sort descending by score
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[j].score > results[i].score {
				results[i], results[j] = results[j], results[i]
			}
		}
	}

	// Return top N
	if topN > len(results) {
		topN = len(results)
	}
	results = results[:topN]

	out := make([]*v1.ScannedThreshold, len(results))
	for i, r := range results {
		out[i] = &v1.ScannedThreshold{
			TrendEfficiencyThreshold:   r.cfg.TrendEfficiencyThreshold,
			TrendReturnThreshold:       r.cfg.TrendReturnThreshold,
			HighVolatilityThreshold:    r.cfg.HighVolatilityThreshold,
			AverageRangeThreshold:      r.cfg.AverageRangeThreshold,
			ConfidenceBase:             r.cfg.ConfidenceBase,
			ConfidenceEfficiencyWeight: r.cfg.ConfidenceEfficiencyWeight,
			ConfidenceVolatilityWeight: r.cfg.ConfidenceVolatilityWeight,
			ConfidenceCap:              r.cfg.ConfidenceCap,
			Score:                      r.score,
			Label:                      r.label,
		}
	}
	return connect.NewResponse(&v1.ScanRegimeThresholdsResponse{
		Symbol:    req.Msg.GetSymbol(),
		Timeframe: req.Msg.GetTimeframe(),
		Bars:      int32(len(klines)),
		Results:   out,
	}), nil
}

// scanGrid generates a grid of parameter combinations to test
func scanGrid() []repository.RegimeConfig {
	defaults := repository.DefaultRegimeConfig()
	var grid []repository.RegimeConfig

	// Key parameters to vary (only the 4 main thresholds, keep confidence params stable)
	trendEfficiencies := []float64{0.30, 0.35, 0.40, 0.45, 0.50, 0.55, 0.60}
	trendReturns := []float64{0.005, 0.01, 0.015, 0.02, 0.025}
	volThresholds := []float64{0.012, 0.015, 0.018, 0.021, 0.025}
	rangeThresholds := []float64{0.015, 0.020, 0.025, 0.030, 0.035}

	for _, te := range trendEfficiencies {
		for _, tr := range trendReturns {
			for _, hv := range volThresholds {
				for _, ar := range rangeThresholds {
					cfg := defaults
					cfg.TrendEfficiencyThreshold = te
					cfg.TrendReturnThreshold = tr
					cfg.HighVolatilityThreshold = hv
					cfg.AverageRangeThreshold = ar
					grid = append(grid, cfg)
				}
			}
		}
	}
	return grid
}

// scoreConfig evaluates a parameter combination's ability to discriminate regimes.
// Higher score = better discrimination (balanced distribution across regime types).
func scoreConfig(klines []*service.KlineResponse, cfg repository.RegimeConfig) float64 {
	counts := map[string]int{"trend_up": 0, "trend_down": 0, "high_volatility": 0, "range": 0}
	total := 0

	// Rolling window classification
	windowSize := 20
	if len(klines) < windowSize {
		windowSize = len(klines)
	}
	for start := 0; start+windowSize <= len(klines); start++ {
		window := klines[start : start+windowSize]
		rLabel, _, _ := regime.DetectRegimeFeatures(klinesToRegimeBars(window), cfg)
		counts[rLabel]++
		total++
	}

	if total == 0 {
		return 0
	}

	// Compute entropy of regime distribution (higher entropy = more balanced = better)
	entropy := 0.0
	for _, c := range counts {
		if c > 0 {
			p := float64(c) / float64(total)
			entropy -= p * math.Log(p)
		}
	}
	// Normalize entropy by log(4) (max entropy for 4 categories)
	maxEntropy := math.Log(4.0)
	if maxEntropy > 0 {
		entropy /= maxEntropy
	}

	// Bonus: penalize configs where all windows produce the same regime
	if counts["range"] == total || counts["trend_up"] == total || counts["trend_down"] == total || counts["high_volatility"] == total {
		entropy *= 0.3
	}

	return math.Round(entropy*10000) / 10000
}

// summarizeConfig returns a human-readable summary of the configuration's behavior
func summarizeConfig(cfg repository.RegimeConfig, klines []*service.KlineResponse) string {
	rLabel, _, _ := regime.DetectRegimeFeatures(klinesToRegimeBars(klines), cfg)
	counts := map[string]int{}
	windowSize := 20
	if len(klines) < windowSize {
		windowSize = len(klines)
	}
	for start := 0; start+windowSize <= len(klines); start++ {
		r, _, _ := regime.DetectRegimeFeatures(klinesToRegimeBars(klines[start:start+windowSize]), cfg)
		counts[r]++
	}
	return fmt.Sprintf("主要: %s | trend:%.0f%% range:%.0f%% vol:%.0f%%",
		rLabel,
		float64(counts["trend_up"]+counts["trend_down"])/float64(len(klines)-windowSize+1)*100,
		float64(counts["range"])/float64(len(klines)-windowSize+1)*100,
		float64(counts["high_volatility"])/float64(len(klines)-windowSize+1)*100,
	)
}
