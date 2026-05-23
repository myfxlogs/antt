package research

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// ── Formula validator ──

// ValidFields lists the built-in data fields available in factor formulas.
var ValidFields = map[string]string{
	"open":   "开盘价",
	"high":   "最高价",
	"low":    "最低价",
	"close":  "收盘价",
	"volume": "成交量",
}

// ValidFunctions lists the built-in functions available in factor formulas.
var ValidFunctions = map[string]int{ // name -> min arity
	"return": 2,
	"sma":    2,
	"ema":    2,
	"std":    2,
	"rank":   1,
	"zscore": 1,
	"rsi":    1,
	"atr":    1,
	"lag":    2,
	"delta":  2,
	"abs":    1,
	"log":    1,
	"min":    2,
	"max":    2,
}

// FieldRef represents a field reference found in a formula.
type FieldRef struct {
	Name   string
	Window int // 0 if no window specified; >0 for rolling window
}

// FormulaValidationResult holds the result of formula validation.
type FormulaValidationResult struct {
	Valid            bool
	NormalizedFormula string
	RequiredFields   []string
	MinLookback      int
	Warnings         []string
	Errors           []string
	Explanation      string
	Suggestions      []string
}

// ValidateFormula validates a factor formula against the DSL rules.
func ValidateFormula(formula, kind, category string) FormulaValidationResult {
	res := FormulaValidationResult{Valid: true}
	trimmed := strings.TrimSpace(formula)

	// 1. Non-empty
	if trimmed == "" {
		res.Valid = false
		res.Errors = append(res.Errors, "公式不能为空")
		res.Explanation = "请输入一个计算公式。"
		res.Suggestions = append(res.Suggestions, "可以从模板中选择或描述你的研究想法。")
		return res
	}

	res.NormalizedFormula = normalizeFormula(trimmed)

	// 2. Extract field references
	fields := extractFieldRefs(res.NormalizedFormula)
	for _, f := range fields {
		if _, ok := ValidFields[f.Name]; !ok {
			res.Valid = false
			res.Errors = append(res.Errors, fmt.Sprintf("字段 '%s' 不存在", f.Name))
			// Suggest alternatives
			if suggestion := suggestField(f.Name); suggestion != "" {
				res.Suggestions = append(res.Suggestions, suggestion)
			}
		}
		res.RequiredFields = append(res.RequiredFields, f.Name)
	}

	// 3. Extract function calls
	funcs := extractFuncCalls(res.NormalizedFormula)
	for _, fc := range funcs {
		expectedArity, ok := ValidFunctions[fc.name]
		if !ok {
			res.Valid = false
			res.Errors = append(res.Errors, fmt.Sprintf("未知函数 '%s'", fc.name))
			continue
		}
		if fc.arity < expectedArity {
			res.Valid = false
			res.Errors = append(res.Errors, fmt.Sprintf("函数 '%s' 需要至少 %d 个参数，当前仅有 %d 个", fc.name, expectedArity, fc.arity))
		}
	}

	// 4. Check window parameters are positive integers
	windows := extractWindowParams(res.NormalizedFormula)
	for _, w := range windows {
		if w <= 0 {
			res.Valid = false
			res.Errors = append(res.Errors, fmt.Sprintf("窗口参数 %d 必须为正整数", w))
		} else if w > 500 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("窗口参数 %d 较大，可能导致样本量不足", w))
		}
		if w > res.MinLookback {
			res.MinLookback = w
		}
	}

	// 5. Forbid future functions / back-references
	if containsFutureRef(res.NormalizedFormula) {
		res.Valid = false
		res.Errors = append(res.Errors, "公式包含未来函数或向后引用，禁止使用")
		res.Explanation = "未来函数使用还未发生的数据进行预测，会导致回测结果虚高。"
	}

	// 6. Cross-section factor must have sorting/grouping semantics
	if kind == "CROSS_SECTION" {
		if !containsCrossSectionSemantics(res.NormalizedFormula) {
			res.Warnings = append(res.Warnings, "横截面因子建议包含 rank、zscore 或分组比较语义")
		}
	}

	// Build explanation if valid
	if res.Valid {
		parts := []string{}
		if len(res.RequiredFields) > 0 {
			parts = append(parts, fmt.Sprintf("使用字段：%s", strings.Join(res.RequiredFields, "、")))
		}
		if res.MinLookback > 0 {
			parts = append(parts, fmt.Sprintf("最小回溯窗口：%d 根K线", res.MinLookback))
		}
		res.Explanation = strings.Join(parts, "；")
	}

	return res
}

// ── Tokenisation helpers ──

type funcCall struct {
	name  string
	arity int
}

var (
	reFieldRef = regexp.MustCompile(`\b(open|high|low|close|volume)\b`)
	reFuncCall = regexp.MustCompile(`\b(return|sma|ema|std|rank|zscore|rsi|atr|lag|delta|abs|log|min|max)\s*\(`)
	reNumber   = regexp.MustCompile(`\b(\d+)\b`)
)

func normalizeFormula(f string) string {
	// Remove extra whitespace, standardize operators
	f = strings.ReplaceAll(f, "（", "(")
	f = strings.ReplaceAll(f, "）", ")")
	f = strings.ReplaceAll(f, "，", ",")
	// Collapse whitespace
	f = strings.Join(strings.Fields(f), " ")
	return strings.TrimSpace(f)
}

func extractFieldRefs(formula string) []FieldRef {
	seen := map[string]bool{}
	var refs []FieldRef
	matches := reFieldRef.FindAllString(formula, -1)
	for _, m := range matches {
		if !seen[m] {
			seen[m] = true
			refs = append(refs, FieldRef{Name: m})
		}
	}
	return refs
}

func extractFuncCalls(formula string) []funcCall {
	var calls []funcCall
	matches := reFuncCall.FindAllStringSubmatch(formula, -1)
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		name := m[1]
		// Count arguments by finding the matching closing paren
		args := countArgs(formula, m[0])
		calls = append(calls, funcCall{name: name, arity: args})
	}
	return calls
}

func countArgs(formula, prefix string) int {
	// Find the matching ')' for this function call
	start := strings.Index(formula, prefix)
	if start < 0 {
		return 0
	}
	pos := start + len(prefix)
	depth := 1
	argStart := pos
	argCount := 0
	for i := pos; i < len(formula); i++ {
		switch formula[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				arg := strings.TrimSpace(formula[argStart:i])
				if arg != "" {
					argCount++
				}
				return argCount
			}
		case ',':
			if depth == 1 {
				arg := strings.TrimSpace(formula[argStart:i])
				if arg != "" {
					argCount++
				}
				argStart = i + 1
			}
		}
	}
	return argCount
}

func extractWindowParams(formula string) []int {
	var windows []int
	matches := reNumber.FindAllString(formula, -1)
	for _, m := range matches {
		n, err := strconv.Atoi(m)
		if err == nil && n > 0 && n <= 1000 {
			windows = append(windows, n)
		}
	}
	return windows
}

func containsFutureRef(formula string) bool {
	// Simple heuristic: detect lead/forward indicators
	forbidden := []string{"future", "forward", "lead(", "shift(-", "bars_since"}
	for _, f := range forbidden {
		if strings.Contains(strings.ToLower(formula), f) {
			return true
		}
	}
	return false
}

func containsCrossSectionSemantics(formula string) bool {
	xsFuncs := []string{"rank(", "zscore(", "cross_sectional", "group_rank"}
	for _, f := range xsFuncs {
		if strings.Contains(strings.ToLower(formula), f) {
			return true
		}
	}
	return false
}

func suggestField(wrong string) string {
	// Simple Levenshtein-based suggestion
	best := ""
	bestDist := 3
	for name, cn := range ValidFields {
		dist := levenshtein(wrong, name)
		if dist < bestDist {
			bestDist = dist
			best = fmt.Sprintf("请使用 '%s'（%s）替代 '%s'", name, cn, wrong)
		}
	}
	return best
}

func levenshtein(a, b string) int {
	la, lb := len(a), len(b)
	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
		d[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			d[i][j] = min3(d[i-1][j]+1, d[i][j-1]+1, d[i-1][j-1]+cost)
		}
	}
	return d[la][lb]
}

func min3(a, b, c int) int {
	if a < b {
		if a < c {
			return a
		}
		return c
	}
	if b < c {
		return b
	}
	return c
}
