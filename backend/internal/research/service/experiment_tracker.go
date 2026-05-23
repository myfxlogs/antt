package research

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ── Domain types ──

// ExperimentRun records a single ML experiment execution.
type ExperimentRun struct {
	ID           string
	ExperimentID string
	TaskID       string
	Params       json.RawMessage
	Metrics      json.RawMessage
	DataHash     string
	ImageDigest  string
	GitCommit    string
	CreatedAt    time.Time
}

// ── Interface ──

// ExperimentTracker manages ML experiment runs.
type ExperimentTracker interface {
	StartRun(ctx context.Context, experimentID, taskID string, params, metrics json.RawMessage, dataHash, imageDigest, gitCommit string) (string, error)
	LogMetrics(ctx context.Context, runID string, metrics json.RawMessage) error
	GetRun(ctx context.Context, runID string) (*ExperimentRun, error)
}

// ── Implementation ──

type experimentTracker struct {
	mu   sync.RWMutex
	runs map[string]*ExperimentRun
}

// NewExperimentTracker constructs an ExperimentTracker with an in-memory store.
func NewExperimentTracker() ExperimentTracker {
	return &experimentTracker{
		runs: make(map[string]*ExperimentRun),
	}
}

// ── StartRun ──

func (t *experimentTracker) StartRun(ctx context.Context, experimentID, taskID string, params, metrics json.RawMessage, dataHash, imageDigest, gitCommit string) (string, error) {
	if experimentID == "" {
		return "", fmt.Errorf("experiment_id is required")
	}

	runID := "run_" + uuid.New().String()[:8]
	now := time.Now().UTC()

	run := &ExperimentRun{
		ID:           runID,
		ExperimentID: experimentID,
		TaskID:       taskID,
		Params:       params,
		Metrics:      metrics,
		DataHash:     dataHash,
		ImageDigest:  imageDigest,
		GitCommit:    gitCommit,
		CreatedAt:    now,
	}

	t.mu.Lock()
	t.runs[runID] = run
	t.mu.Unlock()

	return runID, nil
}

// ── LogMetrics ──

func (t *experimentTracker) LogMetrics(ctx context.Context, runID string, metrics json.RawMessage) error {
	t.mu.Lock()
	defer t.mu.Unlock()

	run, ok := t.runs[runID]
	if !ok {
		return fmt.Errorf("run %s not found", runID)
	}

	// Merge new metrics into existing.
	if len(run.Metrics) == 0 {
		run.Metrics = metrics
	} else {
		var existing map[string]interface{}
		var incoming map[string]interface{}
		if err := json.Unmarshal(run.Metrics, &existing); err != nil {
			existing = make(map[string]interface{})
		}
		if err := json.Unmarshal(metrics, &incoming); err != nil {
			return fmt.Errorf("invalid metrics JSON: %w", err)
		}
		for k, v := range incoming {
			existing[k] = v
		}
		merged, err := json.Marshal(existing)
		if err != nil {
			return fmt.Errorf("merge metrics: %w", err)
		}
		run.Metrics = merged
	}

	return nil
}

// ── GetRun ──

func (t *experimentTracker) GetRun(ctx context.Context, runID string) (*ExperimentRun, error) {
	t.mu.RLock()
	defer t.mu.RUnlock()

	run, ok := t.runs[runID]
	if !ok {
		return nil, fmt.Errorf("run %s not found", runID)
	}

	// Return a copy to avoid races.
	cp := *run
	return &cp, nil
}

// Ensure uuid import is used (no-op reference).
var _ = uuid.New()
var _ = time.Now()
