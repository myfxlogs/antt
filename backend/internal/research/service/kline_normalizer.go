package research

import (
	"sort"
	"time"
)

// ── KlineNormalizer — sort, dedup, clip to [from, to) ──

// NormalizedBars holds the output of the normalization pipeline.
type NormalizedBars struct {
	Bars              []*KlineBar
	DuplicateCount    int
	OutOfOrderFixes   int
	BeforeWindowCount int // bars with open_time < from, clipped
	AfterWindowCount  int // bars with open_time >= to, clipped
}

// NormalizeBars applies the normalization rules (per 数据集借鉴优化.md §7):
// 1. Sort by symbol, timeframe, open_time (ascending)
// 2. Deduplicate by (symbol, timeframe, open_time) — source priority: mt_gateway > db > external
// 3. Clip to [from, to) window
func NormalizeBars(bars []*KlineBar, from, to time.Time) *NormalizedBars {
	if len(bars) == 0 {
		return &NormalizedBars{}
	}

	// Step 1: sort
	sort.Slice(bars, func(i, j int) bool {
		a, b := bars[i], bars[j]
		if a == nil {
			return true
		}
		if b == nil {
			return false
		}
		if a.Symbol != b.Symbol {
			return a.Symbol < b.Symbol
		}
		if a.Timeframe != b.Timeframe {
			return a.Timeframe < b.Timeframe
		}
		return a.OpenTime.Before(b.OpenTime)
	})

	// Step 2: dedup (source priority: mt_gateway > db > external)
	seen := make(map[string]*KlineBar, len(bars))
	dups := 0
	for _, b := range bars {
		if b == nil {
			continue
		}
		key := klineBarKey(b)
		existing, ok := seen[key]
		if !ok {
			seen[key] = b
			continue
		}
		dups++
		// Higher-priority source wins.
		if sourcePriority(b.Source) > sourcePriority(existing.Source) {
			seen[key] = b
		}
	}

	// Collect deduplicated bars, maintaining sort order.
	deduped := make([]*KlineBar, 0, len(seen))
	// Re-scan to preserve order after dedup.
	for _, b := range bars {
		if b == nil {
			continue
		}
		key := klineBarKey(b)
		if seen[key] == b {
			deduped = append(deduped, b)
			delete(seen, key) // mark as consumed
		}
	}

	// Step 3: clip to [from, to)
	result := &NormalizedBars{DuplicateCount: dups}
	for _, b := range deduped {
		if !from.IsZero() && b.OpenTime.Before(from) {
			result.BeforeWindowCount++
			continue
		}
		if !to.IsZero() && !b.OpenTime.Before(to) { // open_time >= to
			result.AfterWindowCount++
			continue
		}
		result.Bars = append(result.Bars, b)
	}

	return result
}

// klineBarKey creates a unique key for deduplication.
func klineBarKey(b *KlineBar) string {
	return b.Symbol + "|" + b.Timeframe + "|" + b.OpenTime.Format(time.RFC3339)
}

// sourcePriority returns numeric priority (higher = preferred).
func sourcePriority(source string) int {
	switch source {
	case "mt_gateway":
		return 3
	case "db":
		return 2
	case "external_research":
		return 1
	default:
		return 0
	}
}
