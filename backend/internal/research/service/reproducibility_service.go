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

// ReproducibilityBundle captures everything needed to reproduce a research artifact.
type ReproducibilityBundle struct {
	ID            string
	SubjectKind   string
	SubjectID     string
	DatasetSHA256 string
	GitCommit     string
	ImageDigest   string
	Seed          string
	Params        json.RawMessage
	CreatedAt     time.Time
}

// ── Interface ──

// ReproducibilityService creates, retrieves, verifies, and replays reproducibility bundles.
type ReproducibilityService interface {
	Pack(ctx context.Context, subjectKind, subjectID string) (string, error)
	Get(ctx context.Context, bundleID string) (*ReproducibilityBundle, error)
	Verify(ctx context.Context, bundleID string) (bool, error)
	Replay(ctx context.Context, bundleID string) (string, error)
}

// ── Implementation ──

type reproducibilityService struct {
	mu      sync.RWMutex
	bundles map[string]*ReproducibilityBundle
}

// NewReproducibilityService constructs a ReproducibilityService with an in-memory store.
func NewReproducibilityService() ReproducibilityService {
	return &reproducibilityService{
		bundles: make(map[string]*ReproducibilityBundle),
	}
}

// ── Pack ──

func (s *reproducibilityService) Pack(ctx context.Context, subjectKind, subjectID string) (string, error) {
	if subjectKind == "" || subjectID == "" {
		return "", fmt.Errorf("subject_kind and subject_id are required")
	}

	bundleID := "bundle_" + uuid.New().String()[:8]
	now := time.Now().UTC()

	bundle := &ReproducibilityBundle{
		ID:            bundleID,
		SubjectKind:   subjectKind,
		SubjectID:     subjectID,
		DatasetSHA256: "stub-sha256-" + subjectID,
		GitCommit:     "HEAD",
		ImageDigest:   "stub-image-digest",
		Seed:          fmt.Sprintf("%d", now.UnixNano()),
		Params:        json.RawMessage(`{}`),
		CreatedAt:     now,
	}

	s.mu.Lock()
	s.bundles[bundleID] = bundle
	s.mu.Unlock()

	return bundleID, nil
}

// ── Get ──

func (s *reproducibilityService) Get(ctx context.Context, bundleID string) (*ReproducibilityBundle, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bundle, ok := s.bundles[bundleID]
	if !ok {
		return nil, fmt.Errorf("bundle %s not found", bundleID)
	}

	cp := *bundle
	return &cp, nil
}

// ── Verify ──

func (s *reproducibilityService) Verify(ctx context.Context, bundleID string) (bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, ok := s.bundles[bundleID]
	if !ok {
		return false, fmt.Errorf("bundle %s not found", bundleID)
	}

	// Stub: always passes verification.
	return true, nil
}

// ── Replay ──

func (s *reproducibilityService) Replay(ctx context.Context, bundleID string) (string, error) {
	s.mu.RLock()
	_, ok := s.bundles[bundleID]
	s.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("bundle %s not found", bundleID)
	}

	// Stub: return a synthetic task ID for the replay.
	taskID := "replay_" + uuid.New().String()[:8]
	return taskID, nil
}

// Ensure uuid import is used (no-op reference).
var _ = uuid.New()
var _ = time.Now()
