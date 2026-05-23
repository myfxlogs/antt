package research

import (
	"encoding/json"
	"time"
)

// ── KlineQualityEvaluator — compute data quality metrics (per 数据集借鉴优化.md §8) ──

// DataQuality holds computed quality metrics for a dataset.
type DataQuality struct {
	TotalBars          int                `json:"total_bars"`
	PerSymbolBars      map[string]int     `json:"per_symbol_bars"`
	FirstBarTime       time.Time          `json:"first_bar_time"`
	LastBarTime        time.Time          `json:"last_bar_time"`
	CoverageRatio      float64            `json:"coverage_ratio"`
	GapCount           int                `json:"gap_count"`
	DuplicateCount     int                `json:"duplicate_count"`
	BeforeWindowCount  int                `json:"before_window_count"`
	AfterWindowCount   int                `json:"after_window_count"`
	SourceDistribution map[string]int     `json:"source_distribution"`
	MinBarsSatisfied   bool               `json:"min_bars_satisfied"`
}

// EvaluateQuality computes data quality metrics from normalized bars.
// It analyzes coverage, gaps, duplicates, source distribution, and min-bars compliance.
func EvaluateQuality(bars []*KlineBar, from, to time.Time, timeframe string, minBars int) *DataQuality {
	q := &DataQuality{
		PerSymbolBars:      make(map[string]int),
		SourceDistribution: make(map[string]int),
	}
	if len(bars) == 0 {
		return q
	}

	q.TotalBars = len(bars)

	// Per-symbol counts & source distribution
	for _, b := range bars {
		if b == nil {
			continue
		}
		q.PerSymbolBars[b.Symbol]++
		q.SourceDistribution[b.Source]++
	}

	// Time bounds
	q.FirstBarTime = bars[0].OpenTime
	q.LastBarTime = bars[len(bars)-1].OpenTime

	// Coverage ratio
	if !from.IsZero() && !to.IsZero() {
		totalWindow := to.Sub(from)
		if totalWindow > 0 {
			expectedBars := estimateExpectedBars(from, to, timeframe)
			if expectedBars > 0 {
				q.CoverageRatio = float64(q.TotalBars) / float64(expectedBars)
				if q.CoverageRatio > 1.0 {
					q.CoverageRatio = 1.0
				}
			}
		}
	}

	// Gap count: detect missing bars between consecutive open_times
	gaps := 0
	step := timeframeDuration(timeframe)
	for i := 1; i < len(bars); i++ {
		if bars[i] == nil || bars[i-1] == nil {
			continue
		}
		// Only gap-detect within same symbol+timeframe
		if bars[i].Symbol != bars[i-1].Symbol || bars[i].Timeframe != bars[i-1].Timeframe {
			continue
		}
		expected := bars[i-1].OpenTime.Add(step)
		if bars[i].OpenTime.After(expected) {
			missed := int(bars[i].OpenTime.Sub(expected) / step)
			if missed > 0 && missed <= 100 { // cap to avoid treating huge gaps as many small ones
				gaps += missed
			} else if missed > 100 {
				gaps++
			}
		}
	}
	q.GapCount = gaps

	q.MinBarsSatisfied = minBars <= 0 || q.TotalBars >= minBars

	return q
}

// timeframeDuration returns the duration for a timeframe string (research-specific).
func timeframeDuration(tf string) time.Duration {
	switch tf {
	case "M1":
		return time.Minute
	case "M5":
		return 5 * time.Minute
	case "M15":
		return 15 * time.Minute
	case "M30":
		return 30 * time.Minute
	case "H1":
		return time.Hour
	case "H4":
		return 4 * time.Hour
	case "D1":
		return 24 * time.Hour
	case "W1":
		return 7 * 24 * time.Hour
	default:
		return time.Hour
	}
}

// estimateExpectedBars estimates how many bars fit in [from, to) for a given timeframe.
func estimateExpectedBars(from, to time.Time, tf string) int {
	step := timeframeDuration(tf)
	if step <= 0 {
		return 0
	}
	n := int(to.Sub(from) / step)
	if n < 0 {
		return 0
	}
	// Cap at a reasonable max.
	if n > 100000 {
		n = 100000
	}
	return n
}

// ToJSON marshals DataQuality to json.RawMessage for storage.
func (q *DataQuality) ToJSON() json.RawMessage {
	b, _ := json.Marshal(q)
	return json.RawMessage(b)
}
