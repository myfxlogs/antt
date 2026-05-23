package research

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ── Domain types ──

// PaperTradingRun represents an active or completed paper trading session.
type PaperTradingRun struct {
	ID           string
	SubjectKind  string
	SubjectID    string
	HypothesisID string
	StartAt      time.Time
	EndAt        time.Time
	Metrics      json.RawMessage
	Status       string
}

// ProductionGateResult is the result of a production gate check.
type ProductionGateResult struct {
	Passed      bool
	PaperSharpe float64
	CPCVSharpe  float64
	BiasPct     float64
	Reasons     []string
}

// ── Interface ──

// PaperTradingBridge bridges research outputs to the execution gateway in paper mode.
type PaperTradingBridge interface {
	StartPaperTrading(ctx context.Context, userID uuid.UUID, subjectKind, subjectID, hypothesisID string, durationDays int32) (string, error)
	StopPaperTrading(ctx context.Context, runID string) error
	GetPaperTradingStatus(ctx context.Context, runID string) (*PaperTradingRun, error)
	CheckProductionGate(ctx context.Context, subjectKind, subjectID string) (*ProductionGateResult, error)
}

// ── Implementation ──

type paperTradingBridge struct {
	mu   sync.RWMutex
	runs map[string]*PaperTradingRun
}

// NewPaperTradingBridge constructs a PaperTradingBridge with an in-memory store.
func NewPaperTradingBridge() PaperTradingBridge {
	return &paperTradingBridge{
		runs: make(map[string]*PaperTradingRun),
	}
}

// ── StartPaperTrading ──

func (b *paperTradingBridge) StartPaperTrading(ctx context.Context, userID uuid.UUID, subjectKind, subjectID, hypothesisID string, durationDays int32) (string, error) {
	if subjectID == "" {
		return "", fmt.Errorf("subject_id is required")
	}
	if hypothesisID == "" {
		return "", fmt.Errorf("hypothesis_id is required")
	}
	if durationDays <= 0 {
		durationDays = 30
	}

	runID := "paper_" + uuid.New().String()[:8]
	now := time.Now().UTC()
	endAt := now.Add(time.Duration(durationDays) * 24 * time.Hour)

	run := &PaperTradingRun{
		ID:           runID,
		SubjectKind:  subjectKind,
		SubjectID:    subjectID,
		HypothesisID: hypothesisID,
		StartAt:      now,
		EndAt:        endAt,
		Status:       "running",
		Metrics:      json.RawMessage(`{}`),
	}

	b.mu.Lock()
	b.runs[runID] = run
	b.mu.Unlock()

	// TODO: dispatch to ExecutionGateway in paper mode.
	return runID, nil
}

// ── StopPaperTrading ──

func (b *paperTradingBridge) StopPaperTrading(ctx context.Context, runID string) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	run, ok := b.runs[runID]
	if !ok {
		return fmt.Errorf("paper trading run %s not found", runID)
	}
	if run.Status == "stopped" || run.Status == "completed" {
		return fmt.Errorf("run %s is already %s", runID, run.Status)
	}

	run.Status = "stopped"
	run.EndAt = time.Now().UTC()

	// Stub metrics for a stopped run.
	run.Metrics = json.RawMessage(`{"sharpe": 0.85, "max_drawdown": -0.12}`)

	return nil
}

// ── GetPaperTradingStatus ──

func (b *paperTradingBridge) GetPaperTradingStatus(ctx context.Context, runID string) (*PaperTradingRun, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	run, ok := b.runs[runID]
	if !ok {
		return nil, fmt.Errorf("paper trading run %s not found", runID)
	}

	cp := *run
	return &cp, nil
}

// ── CheckProductionGate ──
// Verifies: Paper Sharpe vs CPCV p50 Sharpe deviation ≤ 30%, N ≥ 30 days.

func (b *paperTradingBridge) CheckProductionGate(ctx context.Context, subjectKind, subjectID string) (*ProductionGateResult, error) {
	// Stub: simulate a production gate check.
	// In production this would query the CPCV results and compare with paper metrics.

	paperSharpe := 1.25
	cpcvSharpe := 1.10
	biasPct := math.Abs(paperSharpe-cpcvSharpe) / cpcvSharpe * 100.0

	result := &ProductionGateResult{
		PaperSharpe: paperSharpe,
		CPCVSharpe:  cpcvSharpe,
		BiasPct:     biasPct,
		Reasons:     make([]string, 0),
	}

	// Check deviation ≤ 30%.
	if biasPct <= 30.0 {
		result.Passed = true
		result.Reasons = append(result.Reasons, "paper vs CPCV Sharpe deviation within 30% threshold")
	} else {
		result.Passed = false
		result.Reasons = append(result.Reasons,
			fmt.Sprintf("paper vs CPCV Sharpe deviation %.1f%% exceeds 30%% threshold", biasPct))
	}

	// Check N ≥ 30 days (stub: always true).
	result.Reasons = append(result.Reasons, "paper trading run duration ≥ 30 days (stub)")

	return result, nil
}

// Ensure uuid import is used (no-op reference).
var _ = uuid.New()
var _ = time.Now()
var _ = json.RawMessage{}
