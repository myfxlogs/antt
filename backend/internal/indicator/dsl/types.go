// Package dsl implements the JSON DSL parser, validator, and evaluator
// for user-defined technical indicator composition (P2/P3).
//
// DSL version: v1
//   - Operators: indicator, price, const, add, sub, mul, div, abs, neg,
//     gt, lt, gte, lte, eq, and, or, not, sma, ema, if
//   - Max nesting depth: 8
//   - Max output count: 20
package dsl

import "fmt"

// Version is the current DSL schema version understood by the parser.
const Version = "v1"

const (
	MaxNestingDepth = 8
	MaxOutputs      = 20
)

// Node is a single node in the DSL AST.
type Node struct {
	Op string `json:"op"`

	// Operator-specific fields
	Name    string         `json:"name,omitempty"`    // for "indicator" op
	Field   string         `json:"field,omitempty"`   // for "price" op
	Value   float64        `json:"value,omitempty"`   // for "const" op
	Params  map[string]any `json:"params,omitempty"`  // for "indicator" op
	Period  int            `json:"period,omitempty"`  // for "sma"/"ema" op
	Formula string         `json:"formula,omitempty"` // for "expr" op (P3)

	// Child nodes
	Left  *Node `json:"left,omitempty"`
	Right *Node `json:"right,omitempty"`
	Cond  *Node `json:"cond,omitempty"` // for "if" op
	Then  *Node `json:"then,omitempty"` // for "if" op
	Else  *Node `json:"else,omitempty"` // for "if" op
}

// DSLRoot is the top-level structure of a DSL definition.
type DSLRoot struct {
	Version string           `json:"version"`
	Outputs map[string]*Node `json:"outputs"`
}

// ValidateDSLRoot performs basic structural validation: version check,
// output count limit, and per-node depth checks.
func ValidateDSLRoot(root *DSLRoot) []DSLValidationError {
	var errs []DSLValidationError
	if root.Version != Version {
		errs = append(errs, DSLValidationError{Path: "$.version", Message: fmt.Sprintf("unsupported DSL version: got %q, want %q", root.Version, Version)})
	}
	if len(root.Outputs) == 0 {
		errs = append(errs, DSLValidationError{Path: "$.outputs", Message: "at least one output is required"})
	}
	if len(root.Outputs) > MaxOutputs {
		errs = append(errs, DSLValidationError{Path: "$.outputs", Message: fmt.Sprintf("too many outputs: %d, max %d", len(root.Outputs), MaxOutputs)})
	}
	for key, node := range root.Outputs {
		errs = append(errs, validateNode(node, fmt.Sprintf("$.outputs.%s", key), 0)...)
	}
	return errs
}

// DSLValidationError represents a single validation failure.
type DSLValidationError struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// AllowedOps is the set of valid operator names in v1.
var AllowedOps = map[string]bool{
	"indicator": true,
	"price":     true,
	"const":     true,
	"add":       true,
	"sub":       true,
	"mul":       true,
	"div":       true,
	"abs":       true,
	"neg":       true,
	"gt":        true,
	"lt":        true,
	"gte":       true,
	"lte":       true,
	"eq":        true,
	"and":       true,
	"or":        true,
	"not":       true,
	"sma":       true,
	"ema":       true,
	"expr":      true,
	"if":        true,
}

// AllowedPriceFields lists the valid "price" node field values.
var AllowedPriceFields = map[string]bool{
	"open": true, "high": true, "low": true, "close": true, "volume": true,
}

// BinaryOps lists ops that require both Left and Right children.
var BinaryOps = map[string]bool{
	"add": true, "sub": true, "mul": true, "div": true,
	"gt": true, "lt": true, "gte": true, "lte": true, "eq": true,
	"and": true, "or": true,
}

// UnaryOps lists ops that require exactly one child (Left).
var UnaryOps = map[string]bool{
	"abs": true, "neg": true, "not": true, "sma": true, "ema": true,
}

func validateNode(n *Node, path string, depth int) []DSLValidationError {
	var errs []DSLValidationError
	if depth > MaxNestingDepth {
		errs = append(errs, DSLValidationError{Path: path, Message: fmt.Sprintf("max nesting depth %d exceeded", MaxNestingDepth)})
		return errs
	}
	if n == nil {
		errs = append(errs, DSLValidationError{Path: path, Message: "node is null"})
		return errs
	}
	if !AllowedOps[n.Op] {
		errs = append(errs, DSLValidationError{Path: path + ".op", Message: fmt.Sprintf("unknown operator: %q", n.Op)})
		return errs
	}

	switch n.Op {
	case "indicator":
		if n.Name == "" {
			errs = append(errs, DSLValidationError{Path: path + ".name", Message: "indicator name is required"})
		}
	case "expr":
		if n.Formula == "" {
			errs = append(errs, DSLValidationError{Path: path + ".formula", Message: "expr formula is required"})
		}
	case "price":
		if n.Field == "" {
			errs = append(errs, DSLValidationError{Path: path + ".field", Message: "price field is required"})
		} else if !AllowedPriceFields[n.Field] {
			errs = append(errs, DSLValidationError{Path: path + ".field", Message: fmt.Sprintf("unknown price field: %q", n.Field)})
		}
	case "const":
		// const is always valid
	case "if":
		if n.Cond == nil {
			errs = append(errs, DSLValidationError{Path: path + ".cond", Message: "if requires a cond node"})
		} else {
			errs = append(errs, validateNode(n.Cond, path+".cond", depth+1)...)
		}
		if n.Then == nil {
			errs = append(errs, DSLValidationError{Path: path + ".then", Message: "if requires a then node"})
		} else {
			errs = append(errs, validateNode(n.Then, path+".then", depth+1)...)
		}
		if n.Else != nil {
			errs = append(errs, validateNode(n.Else, path+".else", depth+1)...)
		}
		return errs
	}

	// Check children for binary/unary ops
	if BinaryOps[n.Op] {
		if n.Left == nil {
			errs = append(errs, DSLValidationError{Path: path + ".left", Message: fmt.Sprintf("operator %q requires left child", n.Op)})
		} else {
			errs = append(errs, validateNode(n.Left, path+".left", depth+1)...)
		}
		if n.Right == nil {
			errs = append(errs, DSLValidationError{Path: path + ".right", Message: fmt.Sprintf("operator %q requires right child", n.Op)})
		} else {
			errs = append(errs, validateNode(n.Right, path+".right", depth+1)...)
		}
	}
	if UnaryOps[n.Op] {
		if n.Left == nil {
			errs = append(errs, DSLValidationError{Path: path + ".left", Message: fmt.Sprintf("operator %q requires left child", n.Op)})
		} else {
			errs = append(errs, validateNode(n.Left, path+".left", depth+1)...)
		}
	}

	return errs
}
