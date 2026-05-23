package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"anttrader/internal/regime"
	"anttrader/internal/repository"
)

// ExperimentRegimeDetector runs the same regime classification and feature bundle as
// Connect DetectMarketRegime (internal/regime shared implementation).
type ExperimentRegimeDetector struct {
	klineSvc  *KlineService
	modelRepo *repository.MarketRegimeModelRepository
}

// NewExperimentRegimeDetector returns a detector backed by klines + optional active model config.
func NewExperimentRegimeDetector(klineSvc *KlineService, modelRepo *repository.MarketRegimeModelRepository) *ExperimentRegimeDetector {
	return &ExperimentRegimeDetector{klineSvc: klineSvc, modelRepo: modelRepo}
}

// ExperimentRegimeOutcome is the per-experiment regime context used for scoring (QD-style).
type ExperimentRegimeOutcome struct {
	Regime           string         `json:"regime"`
	Confidence       float64        `json:"confidence"`
	Features         map[string]any `json:"features"`
	StrategyFamilies []string       `json:"strategyFamilies"`
	ModelVersion     string         `json:"modelVersion,omitempty"`
	Skipped          bool           `json:"skipped,omitempty"`
	SkipReason       string         `json:"skipReason,omitempty"`
	FromRFC3339      string         `json:"from,omitempty"`
	ToRFC3339        string         `json:"to,omitempty"`
}

// Detect loads klines for [from,to], classifies regime, and returns outcome (never nil).
func (d *ExperimentRegimeDetector) Detect(ctx context.Context, userID, accountID uuid.UUID, symbol, timeframe string, from, to time.Time) *ExperimentRegimeOutcome {
	out := &ExperimentRegimeOutcome{Features: map[string]any{}, StrategyFamilies: []string{}}
	if d == nil || d.klineSvc == nil {
		out.Skipped = true
		out.SkipReason = "detector_unconfigured"
		return out
	}
	out.FromRFC3339 = from.UTC().Format(time.RFC3339)
	out.ToRFC3339 = to.UTC().Format(time.RFC3339)
	klines, err := d.klineSvc.GetKlines(ctx, userID, accountID, &KlineRequest{
		AccountID: accountID.String(),
		Symbol:    symbol,
		Timeframe: timeframe,
		From:      out.FromRFC3339,
		To:        out.ToRFC3339,
		Count:     500,
	})
	if err != nil {
		out.Skipped = true
		out.SkipReason = "klines_error: " + err.Error()
		return out
	}
	if len(klines) < 2 {
		out.Skipped = true
		out.SkipReason = "insufficient_klines"
		return out
	}
	cfg := repository.DefaultRegimeConfig()
	out.ModelVersion = "rule-default"
	if d.modelRepo != nil {
		if row, err := d.modelRepo.GetActive(ctx, &userID); err == nil && row != nil {
			if c, err := repository.ParseRegimeConfig(row.ConfigJSON); err == nil {
				cfg = c
				out.ModelVersion = row.Version
			}
		}
	}
	rLabel, confidence, features := regime.DetectRegimeFeatures(serviceKlinesToRegimeBars(klines), cfg)
	out.Regime = rLabel
	out.Confidence = confidence
	out.Features = features
	out.StrategyFamilies = regime.StrategyFamilies(rLabel)
	return out
}

// MarshalSnapshotJSON returns JSON for strategy_experiments.detected_regime_snapshot.
func (o *ExperimentRegimeOutcome) MarshalSnapshotJSON() ([]byte, error) {
	if o == nil {
		return []byte(`{}`), nil
	}
	return json.Marshal(o)
}

func serviceKlinesToRegimeBars(k []*KlineResponse) []regime.Bar {
	out := make([]regime.Bar, 0, len(k))
	for _, x := range k {
		if x == nil {
			continue
		}
		out = append(out, regime.Bar{
			OpenTime:   x.OpenTime,
			CloseTime:  x.CloseTime,
			OpenPrice:  x.OpenPrice,
			HighPrice:  x.HighPrice,
			LowPrice:   x.LowPrice,
			ClosePrice: x.ClosePrice,
			Volume:     x.Volume,
		})
	}
	return out
}
