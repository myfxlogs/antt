package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"regexp"
	"strings"

	"anttrader/internal/repository"

	"github.com/google/uuid"
)

// Backtest failure coarse categories (母方案 §9.5). Stored as TEXT on backtest_runs.failure_category.
const (
	FailureCategoryNone             = "NONE"
	FailureCategoryCodeError        = "CODE_ERROR"
	FailureCategoryDataError        = "DATA_ERROR"
	FailureCategoryAccountSymbolErr = "ACCOUNT_SYMBOL_ERROR"
	FailureCategoryEngineError      = "ENGINE_ERROR"
	FailureCategoryUnknown          = "UNKNOWN"
)

// ClassifyBacktestFailure maps a terminal error string to a stable coarse category.
func ClassifyBacktestFailure(msg string) string {
	m := strings.ToLower(msg)
	switch {
	case m == "":
		return FailureCategoryUnknown
	case strings.Contains(m, "syntax") || strings.Contains(m, "traceback") ||
		strings.Contains(m, "indentation") || strings.Contains(m, "nameerror") ||
		strings.Contains(m, "typeerror") || strings.Contains(m, "strategy code not found"):
		return FailureCategoryCodeError
	case strings.Contains(m, "kline") || strings.Contains(m, "no data") ||
		strings.Contains(m, "dataset") || strings.Contains(m, "bars"):
		return FailureCategoryDataError
	case strings.Contains(m, "account") || strings.Contains(m, "symbol") ||
		strings.Contains(m, "investor") || strings.Contains(m, "permission"):
		return FailureCategoryAccountSymbolErr
	case strings.Contains(m, "python") || strings.Contains(m, "http") ||
		strings.Contains(m, "timeout") || strings.Contains(m, "unavailable") ||
		strings.Contains(m, "deadline") || strings.Contains(m, "canceled"):
		return FailureCategoryEngineError
	default:
		return FailureCategoryUnknown
	}
}

// ResolveEngineVersion returns a short reproducibility label for the stack (best-effort).
func ResolveEngineVersion() string {
	py := strings.TrimSpace(os.Getenv("ANTRADER_PYTHON_SERVICE_VERSION"))
	if py == "" {
		py = "python-svc-unknown"
	}
	return py
}

var metaCommentRe = regexp.MustCompile(`(?m)^\s*#\s*@(strategyType|name|description|param|risk|requiredColumns|supportedTimeframes|warning)\s+(.+?)\s*$`)

// SnapshotStrategyMetadataFromCode extracts strategy metadata from code comments.
// Output JSON matches the proto StrategyMetadata shape (Sprint A: unified metadata).
func SnapshotStrategyMetadataFromCode(code string) []byte {
	if strings.TrimSpace(code) == "" {
		return nil
	}
	out := map[string]interface{}{}
	params := []map[string]string{}
	riskDefaults := map[string]string{}

	for _, m := range metaCommentRe.FindAllStringSubmatch(code, -1) {
		if len(m) != 3 {
			continue
		}
		tag := strings.TrimSpace(m[1])
		val := strings.TrimSpace(m[2])
		if tag == "" || val == "" {
			continue
		}
		lowerTag := strings.ToLower(tag)
		switch lowerTag {
		case "strategytype":
			out["strategy_type"] = val
		case "name":
			out["name"] = val
		case "description":
			out["description"] = val
		case "param":
			// Format: @param key type default description
			parts := strings.Fields(val)
			if len(parts) >= 1 {
				p := map[string]string{"key": parts[0]}
				if len(parts) >= 2 {
					p["type"] = parts[1]
				}
				if len(parts) >= 3 {
					p["default"] = parts[2]
				}
				if len(parts) >= 4 {
					p["description"] = strings.Join(parts[3:], " ")
				}
				params = append(params, p)
			}
		case "risk":
			// Format: @risk key value
			parts := strings.Fields(val)
			if len(parts) >= 2 {
				riskDefaults[parts[0]] = parts[1]
			}
		case "requiredcolumns":
			cols := strings.Split(val, ",")
			strCols := make([]string, 0, len(cols))
			for _, c := range cols {
				c = strings.TrimSpace(c)
				if c != "" {
					strCols = append(strCols, c)
				}
			}
			out["required_columns"] = strCols
		case "supportedtimeframes":
			tfs := strings.Split(val, ",")
			strTfs := make([]string, 0, len(tfs))
			for _, t := range tfs {
				t = strings.TrimSpace(strings.ToUpper(t))
				if t != "" {
					strTfs = append(strTfs, t)
				}
			}
			out["supported_timeframes"] = strTfs
		case "warning":
			warnings, _ := out["warnings"].([]string)
			out["warnings"] = append(warnings, val)
		}
	}
	if len(params) > 0 {
		out["parameters"] = params
	}
	if len(riskDefaults) > 0 {
		out["risk_defaults"] = riskDefaults
	}
	if len(out) == 0 {
		return nil
	}
	b, _ := json.Marshal(out)
	return b
}

// SnapshotParameterJSON serializes persisted run parameters (母方案 §9.2 子集).
func SnapshotParameterJSON(run *repository.BacktestRun) []byte {
	if run == nil {
		return nil
	}
	m := map[string]interface{}{
		"mode":               run.Mode,
		"symbol":             run.Symbol,
		"timeframe":          run.Timeframe,
		"account_id":         run.AccountID.String(),
		"extra_symbols":      []string(run.ExtraSymbols),
		"strategy_code_hash": run.StrategyCodeHash,
	}
	if run.InitialCapital != nil {
		m["initial_capital"] = *run.InitialCapital
	}
	if run.DatasetID != nil && *run.DatasetID != uuid.Nil {
		m["dataset_id"] = run.DatasetID.String()
	}
	if run.TemplateID != nil {
		m["template_id"] = run.TemplateID.String()
	}
	if run.TemplateDraftID != nil {
		m["template_draft_id"] = run.TemplateDraftID.String()
	}
	if run.FromTs != nil {
		m["from"] = run.FromTs.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if run.ToTs != nil {
		m["to"] = run.ToTs.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	b, _ := json.Marshal(m)
	return b
}

// SnapshotMarketWindowJSON summarizes the kline window actually fed to the engine.
func SnapshotMarketWindowJSON(run *repository.BacktestRun, klines []*KlineResponse) []byte {
	if run == nil {
		return nil
	}
	m := map[string]interface{}{
		"requested_from": nil,
		"requested_to":   nil,
		"bars_used":      len(klines),
	}
	if run.FromTs != nil {
		m["requested_from"] = run.FromTs.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if run.ToTs != nil {
		m["requested_to"] = run.ToTs.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if len(klines) > 0 {
		m["first_bar_open_time"] = klines[0].OpenTime
		m["last_bar_open_time"] = klines[len(klines)-1].OpenTime
	}
	b, _ := json.Marshal(m)
	return b
}

// MarshalCostModelSnapshot extends persisted cost model with §9.2 display defaults (产品显性化).
func MarshalCostModelSnapshot(c *BacktestCostModel) []byte {
	if c == nil {
		return nil
	}
	m := map[string]interface{}{
		"commission_rate":     c.CommissionRate,
		"spread_rate":         c.SpreadRate,
		"swap_rate":           c.SwapRate,
		"server_timezone":     c.ServerTimezone,
		"rollover_hour":       c.RolloverHour,
		"triple_swap_weekday": c.TripleSwapWeekday,
		"slippage_mode":       c.SlippageMode,
		"slippage_rate":       c.SlippageRate,
		"slippage_seed":       c.SlippageSeed,
		// Defaults documented for UI until账户级覆盖落地
		"leverage":               100,
		"contract_size":          100000,
		"use_bid_ask":            true,
		"close_positions_at_end": true,
	}
	b, _ := json.Marshal(m)
	return b
}

type riskWire struct {
	Engine    *RiskAssessmentPython `json:"engine,omitempty"`
	Decisions []map[string]any      `json:"decisions"`
}

// MarshalRiskAssessmentWire merges Python engine assessment with RiskDecision-shaped rows (P2.5).
func MarshalRiskAssessmentWire(ra *RiskAssessmentPython) []byte {
	w := riskWire{Decisions: []map[string]any{}}
	if ra != nil {
		w.Engine = ra
		{
			if !ra.IsReliable {
				w.Decisions = append(w.Decisions, map[string]any{
					"allowed":          true,
					"source":           2, // BACKTEST
					"code":             "BT_SAMPLE_LOW_RELIABILITY",
					"level":            2, // WARNING
					"message":          "回测样本或统计可信度偏低，请勿单独作为实盘依据。",
					"details_json":     `{"is_reliable":false}`,
					"retryable":        true,
					"suggested_action": "延长窗口或提高交易样本后再评估。",
				})
			}
			lev := strings.ToLower(strings.TrimSpace(ra.Level))
			if lev == "high" || ra.Score <= 30 {
				w.Decisions = append(w.Decisions, map[string]any{
					"allowed":          true,
					"source":           2,
					"code":             "BT_RISK_SCORE_LOW",
					"level":            2,
					"message":          "引擎给出的综合风险分偏低。",
					"details_json":     "",
					"retryable":        false,
					"suggested_action": "结合 reasons 调整参数或策略逻辑。",
				})
			}
		}
	}
	b, _ := json.Marshal(w)
	return b
}

// ComputeReproducibilityKey hashes code hash + snapshots + engine label (母方案 §9.4).
func ComputeReproducibilityKey(codeHash string, paramJSON, marketJSON, costJSON []byte, engineVer string) string {
	h := sha256.New()
	for _, p := range []string{codeHash, string(paramJSON), string(marketJSON), string(costJSON), engineVer} {
		h.Write([]byte{0})
		h.Write([]byte(p))
	}
	return hex.EncodeToString(h.Sum(nil))
}
