package dsl

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"strconv"
	"strings"
	"time"

	"anttrader/internal/regime"
)

// Bar is the OHLCV input for DSL evaluation, compatible with regime.Bar.
type Bar = regime.Bar

// EvalContext holds the evaluation state for a single DSL execution.
type EvalContext struct {
	Bars      []Bar
	evalCache map[string]float64 // cache for indicator recomputation
	startTime time.Time
	timeout   time.Duration
}

// NewEvalContext creates an evaluation context with the given bars and a
// default 500ms timeout. Bars must have at least 2 entries.
func NewEvalContext(bars []Bar) *EvalContext {
	return &EvalContext{
		Bars:      bars,
		evalCache: make(map[string]float64),
		startTime: time.Now(),
		timeout:   500 * time.Millisecond,
	}
}

// EvaluateRoot evaluates all outputs in a DSLRoot and returns a map of
// output_key -> computed float value.
func (ctx *EvalContext) EvaluateRoot(root *DSLRoot) (map[string]float64, error) {
	if time.Since(ctx.startTime) > ctx.timeout {
		return nil, fmt.Errorf("dsl evaluation timeout after %v", ctx.timeout)
	}
	out := make(map[string]float64, len(root.Outputs))
	for key, node := range root.Outputs {
		v, err := ctx.evalNode(node)
		if err != nil {
			return nil, fmt.Errorf("output %q: %w", key, err)
		}
		out[key] = v
	}
	return out, nil
}

// evalNode recursively evaluates a single AST node to a scalar value.
func (ctx *EvalContext) evalNode(n *Node) (float64, error) {
	if time.Since(ctx.startTime) > ctx.timeout {
		return 0, fmt.Errorf("dsl evaluation timeout")
	}
	if n == nil {
		return 0, fmt.Errorf("nil node")
	}

	switch n.Op {
	case "indicator":
		return ctx.evalIndicator(n)
	case "price":
		return ctx.evalPrice(n)
	case "const":
		return n.Value, nil
	case "add":
		return ctx.evalBinary(n, func(a, b float64) float64 { return a + b })
	case "sub":
		return ctx.evalBinary(n, func(a, b float64) float64 { return a - b })
	case "mul":
		return ctx.evalBinary(n, func(a, b float64) float64 { return a * b })
	case "div":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if math.Abs(r) < 1e-12 {
			return 0, nil
		}
		return l / r, nil
	case "abs":
		v, err := ctx.evalNode(n.Left)
		if err != nil {
			return 0, err
		}
		return math.Abs(v), nil
	case "neg":
		v, err := ctx.evalNode(n.Left)
		if err != nil {
			return 0, err
		}
		return -v, nil
	case "gt":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if l > r {
			return 1, nil
		}
		return 0, nil
	case "lt":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if l < r {
			return 1, nil
		}
		return 0, nil
	case "gte":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if l >= r {
			return 1, nil
		}
		return 0, nil
	case "lte":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if l <= r {
			return 1, nil
		}
		return 0, nil
	case "eq":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if math.Abs(l-r) < 1e-9 {
			return 1, nil
		}
		return 0, nil
	case "and":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if l >= 0.5 && r >= 0.5 {
			return 1, nil
		}
		return 0, nil
	case "or":
		l, r, err := ctx.evalBoth(n)
		if err != nil {
			return 0, err
		}
		if l >= 0.5 || r >= 0.5 {
			return 1, nil
		}
		return 0, nil
	case "not":
		v, err := ctx.evalNode(n.Left)
		if err != nil {
			return 0, err
		}
		if v >= 0.5 {
			return 0, nil
		}
		return 1, nil
	case "if":
		cond, err := ctx.evalNode(n.Cond)
		if err != nil {
			return 0, err
		}
		if cond >= 0.5 {
			return ctx.evalNode(n.Then)
		}
		if n.Else != nil {
			return ctx.evalNode(n.Else)
		}
		return 0, nil
	case "sma":
		return ctx.evalMovingAvg(n, false)
	case "ema":
		return ctx.evalMovingAvg(n, true)
	case "expr":
		return ctx.evalExpr(n)
	default:
		return 0, fmt.Errorf("unknown operator: %q", n.Op)
	}
}

func (ctx *EvalContext) evalBoth(n *Node) (float64, float64, error) {
	l, err := ctx.evalNode(n.Left)
	if err != nil {
		return 0, 0, err
	}
	r, err := ctx.evalNode(n.Right)
	if err != nil {
		return 0, 0, err
	}
	return l, r, nil
}

func (ctx *EvalContext) evalBinary(n *Node, fn func(float64, float64) float64) (float64, error) {
	l, r, err := ctx.evalBoth(n)
	if err != nil {
		return 0, err
	}
	return fn(l, r), nil
}

// evalIndicator computes a built-in indicator value.
func (ctx *EvalContext) evalIndicator(n *Node) (float64, error) {
	cacheKey := "__builtin_indicators__"
	if _, ok := ctx.evalCache[cacheKey]; !ok {
		ind := regime.ComputeBuiltinIndicators(ctx.Bars)
		ctx.evalCache[cacheKey] = 1
		ctx.evalCache["adx"] = ind.ADX
		ctx.evalCache["atr"] = ind.ATR
		ctx.evalCache["atr_percent"] = ind.ATRPercent
		ctx.evalCache["rsi"] = ind.RSI
		ctx.evalCache["bollinger_bandwidth"] = ind.BollingerBandwidth
		ctx.evalCache["bollinger_percent_b"] = ind.BollingerPercentB
		ctx.evalCache["macd_line"] = ind.MACDLine
		ctx.evalCache["macd_signal"] = ind.MACDSignal
		ctx.evalCache["macd_histogram"] = ind.MACDHistogram
		ctx.evalCache["cci"] = ind.CCI
		ctx.evalCache["obv_trend"] = ind.OBVTrend
		ctx.evalCache["ma_trend_5"] = ind.MATrend5
		ctx.evalCache["ma_trend_10"] = ind.MATrend10
		ctx.evalCache["ma_trend_20"] = ind.MATrend20
		ctx.evalCache["keltner_width"] = ind.KeltnerWidth
		ctx.evalCache["support_proximity"] = ind.SupportProximity
		ctx.evalCache["resistance_proximity"] = ind.ResistanceProximity
		ctx.evalCache["pivot_count"] = float64(ind.PivotCount)
		ctx.evalCache["volume_ratio"] = ind.VolumeRatio
		// Also cache price fields from the last bar
		if len(ctx.Bars) > 0 {
			last := ctx.Bars[len(ctx.Bars)-1]
			ctx.evalCache["open"] = last.OpenPrice
			ctx.evalCache["high"] = last.HighPrice
			ctx.evalCache["low"] = last.LowPrice
			ctx.evalCache["close"] = last.ClosePrice
			ctx.evalCache["volume"] = float64(last.Volume)
		}
	}
	if v, ok := ctx.evalCache[n.Name]; ok {
		return v, nil
	}
	return 0, fmt.Errorf("unknown indicator: %q", n.Name)
}

// evalPrice extracts the last bar's OHLCV field.
func (ctx *EvalContext) evalPrice(n *Node) (float64, error) {
	if len(ctx.Bars) == 0 {
		return 0, nil
	}
	last := ctx.Bars[len(ctx.Bars)-1]
	switch n.Field {
	case "open":
		return last.OpenPrice, nil
	case "high":
		return last.HighPrice, nil
	case "low":
		return last.LowPrice, nil
	case "close":
		return last.ClosePrice, nil
	case "volume":
		return float64(last.Volume), nil
	default:
		return 0, fmt.Errorf("unknown price field: %q", n.Field)
	}
}

// evalMovingAvg computes SMA or EMA of the left child's value over the
// trailing N bars.
func (ctx *EvalContext) evalMovingAvg(n *Node, exponential bool) (float64, error) {
	if n.Period < 1 {
		n.Period = 1
	}
	if len(ctx.Bars) < n.Period {
		return 0, fmt.Errorf("not enough bars (%d) for period %d", len(ctx.Bars), n.Period)
	}

	origBars := ctx.Bars
	values := make([]float64, 0, n.Period)
	usable := 0
	for i := len(origBars) - n.Period; i < len(origBars); i++ {
		ctx.Bars = origBars[:i+1]
		v, err := ctx.evalNode(n.Left)
		if err != nil {
			ctx.Bars = origBars
			return 0, err
		}
		values = append(values, v)
		usable++
	}
	ctx.Bars = origBars

	if usable == 0 {
		return 0, nil
	}

	if exponential {
		return computeEMA(values), nil
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(usable), nil
}

func computeEMA(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	multiplier := 2.0 / float64(len(values)+1)
	ema := values[0]
	for i := 1; i < len(values); i++ {
		ema = (values[i]-ema)*multiplier + ema
	}
	return ema
}

// ==================== P3: Expression evaluator (sandbox) ====================

// evalExpr evaluates a limited formula expression string using Go's parser.
// The formula is parsed as a Go expression with access to indicator values
// via variable references. Only arithmetic, comparison, and built-in math
// functions are allowed. No loops, no IO, no reflection.
//
// Supported syntax:
//   - Arithmetic: + - * /
//   - Comparison: > < >= <= == !=  (returns 0 or 1)
//   - Functions: abs(x), min(x,y), max(x,y), sqrt(x), log(x), pow(x,y), round(x), floor(x), ceil(x)
//   - Variables: any known indicator name (e.g. rsi, atr, close, open)
//   - Numbers: decimal and integer literals
func (ctx *EvalContext) evalExpr(n *Node) (float64, error) {
	formula := strings.TrimSpace(n.Formula)
	if formula == "" {
		return 0, fmt.Errorf("expr formula is empty")
	}

	expr, err := parser.ParseExpr(formula)
	if err != nil {
		return 0, fmt.Errorf("syntax error in expr %q: %w", formula, err)
	}

	if err := validateExprAST(expr); err != nil {
		return 0, err
	}

	return evalExprAST(ctx, expr)
}

// validateExprAST checks that the expression only contains safe constructs.
func validateExprAST(node ast.Node) error {
	var errs []string
	ast.Inspect(node, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		switch x := n.(type) {
		case *ast.CallExpr:
			if ident, ok := x.Fun.(*ast.Ident); ok {
				name := ident.Name
				if !allowedExprFuncs[name] {
					errs = append(errs, fmt.Sprintf("unknown function: %q", name))
				}
			} else if _, ok := x.Fun.(*ast.SelectorExpr); ok {
				errs = append(errs, "method calls not allowed")
			} else {
				errs = append(errs, "complex function calls not allowed")
			}
		case *ast.ForStmt, *ast.RangeStmt:
			errs = append(errs, "loops not allowed")
		case *ast.FuncLit:
			errs = append(errs, "closures not allowed")
		case *ast.GoStmt, *ast.DeferStmt:
			errs = append(errs, "goroutines not allowed")
		case *ast.ChanType, *ast.MapType:
			errs = append(errs, "complex types not allowed")
		case *ast.StarExpr:
			errs = append(errs, "pointer operations not allowed")
		}
		return true
	})
	if len(errs) > 0 {
		return fmt.Errorf("unsafe expression: %s", strings.Join(errs, "; "))
	}
	return nil
}

// allowedExprFuncs lists the math functions available in expr nodes.
var allowedExprFuncs = map[string]bool{
	"abs": true, "sqrt": true, "min": true, "max": true,
	"pow": true, "log": true, "log10": true,
	"round": true, "floor": true, "ceil": true,
}

// evalExprAST recursively evaluates a Go AST node to a float64.
func evalExprAST(ctx *EvalContext, node ast.Node) (float64, error) {
	switch n := node.(type) {
	case *ast.BinaryExpr:
		left, err := evalExprAST(ctx, n.X)
		if err != nil {
			return 0, err
		}
		right, err := evalExprAST(ctx, n.Y)
		if err != nil {
			return 0, err
		}
		switch n.Op {
		case token.ADD:
			return left + right, nil
		case token.SUB:
			return left - right, nil
		case token.MUL:
			return left * right, nil
		case token.QUO:
			if math.Abs(right) < 1e-12 {
				return 0, nil
			}
			return left / right, nil
		case token.GTR:
			if left > right {
				return 1, nil
			}
			return 0, nil
		case token.LSS:
			if left < right {
				return 1, nil
			}
			return 0, nil
		case token.GEQ:
			if left >= right {
				return 1, nil
			}
			return 0, nil
		case token.LEQ:
			if left <= right {
				return 1, nil
			}
			return 0, nil
		case token.EQL:
			if math.Abs(left-right) < 1e-9 {
				return 1, nil
			}
			return 0, nil
		case token.NEQ:
			if math.Abs(left-right) >= 1e-9 {
				return 1, nil
			}
			return 0, nil
		default:
			return 0, fmt.Errorf("unsupported binary operator: %s", n.Op)
		}
	case *ast.UnaryExpr:
		v, err := evalExprAST(ctx, n.X)
		if err != nil {
			return 0, err
		}
		if n.Op == token.SUB {
			return -v, nil
		}
		return v, nil
	case *ast.ParenExpr:
		return evalExprAST(ctx, n.X)
	case *ast.BasicLit:
		if n.Kind == token.INT || n.Kind == token.FLOAT {
			v, err := strconv.ParseFloat(n.Value, 64)
			if err != nil {
				return 0, fmt.Errorf("invalid number: %q", n.Value)
			}
			return v, nil
		}
		return 0, fmt.Errorf("unsupported literal: %q", n.Value)
	case *ast.Ident:
		return ctx.evalIndicator(&Node{Name: n.Name})
	case *ast.CallExpr:
		return evalExprCall(ctx, n)
	default:
		return 0, fmt.Errorf("unsupported expression node: %T", node)
	}
}

func evalExprCall(ctx *EvalContext, n *ast.CallExpr) (float64, error) {
	ident, ok := n.Fun.(*ast.Ident)
	if !ok {
		return 0, fmt.Errorf("only simple function calls allowed")
	}
	args := make([]float64, len(n.Args))
	for i, a := range n.Args {
		v, err := evalExprAST(ctx, a)
		if err != nil {
			return 0, err
		}
		args[i] = v
	}
	switch ident.Name {
	case "abs":
		if len(args) != 1 {
			return 0, fmt.Errorf("abs() requires 1 argument")
		}
		return math.Abs(args[0]), nil
	case "sqrt":
		if len(args) != 1 {
			return 0, fmt.Errorf("sqrt() requires 1 argument")
		}
		if args[0] < 0 {
			return 0, fmt.Errorf("sqrt() of negative number")
		}
		return math.Sqrt(args[0]), nil
	case "min":
		if len(args) != 2 {
			return 0, fmt.Errorf("min() requires 2 arguments")
		}
		return math.Min(args[0], args[1]), nil
	case "max":
		if len(args) != 2 {
			return 0, fmt.Errorf("max() requires 2 arguments")
		}
		return math.Max(args[0], args[1]), nil
	case "pow":
		if len(args) != 2 {
			return 0, fmt.Errorf("pow() requires 2 arguments")
		}
		return math.Pow(args[0], args[1]), nil
	case "log":
		if len(args) != 1 {
			return 0, fmt.Errorf("log() requires 1 argument")
		}
		if args[0] <= 0 {
			return 0, fmt.Errorf("log() of non-positive number")
		}
		return math.Log(args[0]), nil
	case "log10":
		if len(args) != 1 {
			return 0, fmt.Errorf("log10() requires 1 argument")
		}
		if args[0] <= 0 {
			return 0, fmt.Errorf("log10() of non-positive number")
		}
		return math.Log10(args[0]), nil
	case "round":
		if len(args) != 1 {
			return 0, fmt.Errorf("round() requires 1 argument")
		}
		return math.Round(args[0]), nil
	case "floor":
		if len(args) != 1 {
			return 0, fmt.Errorf("floor() requires 1 argument")
		}
		return math.Floor(args[0]), nil
	case "ceil":
		if len(args) != 1 {
			return 0, fmt.Errorf("ceil() requires 1 argument")
		}
		return math.Ceil(args[0]), nil
	default:
		return 0, fmt.Errorf("unknown function: %q", ident.Name)
	}
}
