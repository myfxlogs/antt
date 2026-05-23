package research

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ── Domain types ──

// LineageNode represents a node in a research lineage graph.
type LineageNode struct {
	ID           string
	Kind         string
	Name         string
	UpstreamHash string
	DataHash     string
	GitCommit    string
}

// LineageEdge represents a directed edge between two lineage nodes.
type LineageEdge struct {
	FromID string
	ToID   string
}

// LineageGraph is a full DAG of research lineage.
type LineageGraph struct {
	Nodes []LineageNode
	Edges []LineageEdge
}

// ── Interface ──

// LineageService provides full-chain lineage tracking and drift detection.
type LineageService interface {
	TraceLineage(ctx context.Context, subjectKind, subjectID string) (*LineageGraph, error)
	DetectDrift(ctx context.Context, subjectKind, subjectID string) (bool, []string, error)
}

// ── Implementation ──

type lineageService struct {
	mu    sync.RWMutex
	store map[string]*LineageGraph // key: subjectKind|subjectID
}

// NewLineageService constructs a LineageService with an in-memory store.
func NewLineageService() LineageService {
	return &lineageService{
		store: make(map[string]*LineageGraph),
	}
}

// ── TraceLineage ──
// Walks up the chain: model → signal → factor → feature → cleaned → raw.

var lineageChain = []string{"model", "signal", "factor", "feature", "cleaned", "raw"}

func (s *lineageService) TraceLineage(ctx context.Context, subjectKind, subjectID string) (*LineageGraph, error) {
	s.mu.RLock()
	key := subjectKind + "|" + subjectID
	if g, ok := s.store[key]; ok {
		s.mu.RUnlock()
		return g, nil
	}
	s.mu.RUnlock()

	// Stub: build a placeholder graph walking the chain.
	graph := &LineageGraph{
		Nodes: make([]LineageNode, 0),
		Edges: make([]LineageEdge, 0),
	}

	// Find the start index in the chain.
	startIdx := -1
	for i, k := range lineageChain {
		if k == subjectKind {
			startIdx = i
			break
		}
	}
	if startIdx < 0 {
		// Unknown kind: return a single-node graph.
		graph.Nodes = append(graph.Nodes, LineageNode{
			ID:        subjectID,
			Kind:      subjectKind,
			Name:      subjectKind + "/" + subjectID,
			DataHash:  "stub-hash-" + subjectID,
			GitCommit: "HEAD",
		})
		return graph, nil
	}

	// Walk upstream.
	for i := startIdx; i < len(lineageChain); i++ {
		kind := lineageChain[i]
		id := subjectID
		if i > startIdx {
			id = fmt.Sprintf("upstream-%s-%s", kind, subjectID)
		}
		node := LineageNode{
			ID:        id,
			Kind:      kind,
			Name:      fmt.Sprintf("%s/%s", kind, id),
			DataHash:  "stub-data-hash-" + id,
			GitCommit: "HEAD",
		}
		if i > startIdx {
			upstreamID := graph.Nodes[len(graph.Nodes)-1].ID
			node.UpstreamHash = graph.Nodes[len(graph.Nodes)-1].DataHash
			graph.Edges = append(graph.Edges, LineageEdge{
				FromID: upstreamID,
				ToID:   id,
			})
		}
		graph.Nodes = append(graph.Nodes, node)
	}

	// Cache and return.
	s.mu.Lock()
	s.store[key] = graph
	s.mu.Unlock()

	return graph, nil
}

// ── DetectDrift ──
// Compares current data_hash against stored upstream_hash.

func (s *lineageService) DetectDrift(ctx context.Context, subjectKind, subjectID string) (bool, []string, error) {
	graph, err := s.TraceLineage(ctx, subjectKind, subjectID)
	if err != nil {
		return false, nil, err
	}

	var drifted []string
	for _, node := range graph.Nodes {
		if node.UpstreamHash != "" && node.DataHash != "" && node.UpstreamHash != node.DataHash {
			drifted = append(drifted, fmt.Sprintf("%s/%s: upstream_hash=%s data_hash=%s",
				node.Kind, node.ID, node.UpstreamHash, node.DataHash))
		}
	}

	return len(drifted) > 0, drifted, nil
}

// ── Test helpers ──

// SeedLineage pre-populates the lineage store for testing.
func (s *lineageService) SeedLineage(subjectKind, subjectID string, graph *LineageGraph) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := subjectKind + "|" + subjectID
	s.store[key] = graph
}

// Ensure uuid import is used (no-op reference).
var _ = uuid.New()
var _ = time.Now()
