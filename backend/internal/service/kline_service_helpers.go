package service

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

func timeframeDuration(tf string) time.Duration {
	switch strings.ToLower(tf) {
	case "m1", "1m":
		return time.Minute
	case "m5", "5m":
		return 5 * time.Minute
	case "m15", "15m":
		return 15 * time.Minute
	case "m30", "30m":
		return 30 * time.Minute
	case "h1", "1h":
		return time.Hour
	case "h4", "4h":
		return 4 * time.Hour
	case "d1", "1d":
		return 24 * time.Hour
	case "w1", "1w":
		return 7 * 24 * time.Hour
	default:
		// MN1 and unknown timeframes: best-effort (30 days)
		return 30 * 24 * time.Hour
	}
}

func alignOpenTime(t time.Time, tf string) time.Time {
	if t.IsZero() {
		return t
	}
	d := timeframeDuration(tf)
	if d <= 0 {
		return t
	}

	// Use UTC for deterministic alignment across services.
	u := t.UTC()
	sec := u.Unix()
	step := int64(d.Seconds())
	if step <= 0 {
		return u
	}
	aligned := (sec / step) * step
	return time.Unix(aligned, 0).UTC()
}

func alignKlineResponseTimes(k *KlineResponse) {
	if k == nil {
		return
	}
	openAt, ok := parseKlineTime(k.OpenTime)
	if !ok {
		return
	}
	openAt = alignOpenTime(openAt, k.Timeframe)
	closeAt := openAt.Add(timeframeDuration(k.Timeframe))
	k.OpenTime = openAt.Format("2006-01-02T15:04:05Z")
	k.CloseTime = closeAt.Format("2006-01-02T15:04:05Z")
}

func isTradingSessionOpen(t time.Time) bool {
	if t.IsZero() {
		return true
	}
	wd := t.UTC().Weekday()
	if wd == time.Saturday || wd == time.Sunday {
		return false
	}
	return true
}

func shouldAttemptRemoteBackfill(to time.Time, tf string) bool {
	lastOpen := alignOpenTime(to, tf)
	return isTradingSessionOpen(lastOpen)
}

func klineBackfillWindow() time.Duration {
	v := strings.TrimSpace(os.Getenv("ANTRADER_KLINE_BACKFILL_WINDOW"))
	if v == "" {
		return 2 * time.Hour
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return 2 * time.Hour
	}
	return d
}

func parseKlineTime(s string) (time.Time, bool) {
	if s == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02T15:04:05", s); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, true
	}
	return time.Time{}, false
}

func computeRange(req *KlineRequest) (time.Time, time.Time, int) {
	limit := req.Count
	if limit <= 0 {
		limit = 500
	}

	to := time.Now()
	if t, ok := parseKlineTime(req.To); ok {
		to = t
	}

	from := time.Time{}
	if t, ok := parseKlineTime(req.From); ok {
		from = t
	} else {
		d := timeframeDuration(req.Timeframe)
		from = to.Add(-time.Duration(limit) * d)
	}

	return from, to, limit
}

// isMarketClosedAtTime is a convenience wrapper around isTradingSessionOpen.
func isMarketClosedAtTime(t time.Time) bool {
	return !isTradingSessionOpen(t)
}

// translateMTError translates known MT server error messages into
// user-friendly Chinese descriptions. For weekend/market-closed scenarios
// it prepends a human-readable explanation before the raw MT message.
func translateMTError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	lower := strings.ToLower(msg)

	// "Invalid time value" from MT typically means the requested time range
	// falls outside acceptable trading timestamps (weekend, holiday, or
	// outside the symbol's trading session).
	if strings.Contains(lower, "invalid time") || strings.Contains(lower, "invalid time value") {
		return fmt.Errorf("MT服务器拒绝了时间参数：%s（可能原因：节假日休市、该交易品种交易时段外、或服务器时区配置异常）", msg)
	}

	// MT "no history data" / "no data"
	if strings.Contains(lower, "no history") || strings.Contains(lower, "no data") ||
		strings.Contains(lower, "history not found") || strings.Contains(lower, "no kline") {
		return fmt.Errorf("MT服务器未返回历史K线数据：%s（可能是交易时段外或该交易品种数据不可用）", msg)
	}

	return err
}

func mergeKlines(a []*KlineResponse, b []*KlineResponse, limit int) []*KlineResponse {
	byOpen := make(map[string]*KlineResponse, len(a)+len(b))
	for _, k := range a {
		if k == nil || k.OpenTime == "" {
			continue
		}
		alignKlineResponseTimes(k)
		byOpen[k.OpenTime] = k
	}
	for _, k := range b {
		if k == nil || k.OpenTime == "" {
			continue
		}
		alignKlineResponseTimes(k)
		byOpen[k.OpenTime] = k
	}

	keys := make([]string, 0, len(byOpen))
	for k := range byOpen {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	res := make([]*KlineResponse, 0, len(keys))
	for _, k := range keys {
		res = append(res, byOpen[k])
	}
	if limit > 0 && len(res) > limit {
		res = res[len(res)-limit:]
	}
	return res
}
