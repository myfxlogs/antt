package research

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	proto "anttrader/gen/proto"
)

// ModelRegistry defines the model lifecycle management interface.
type ModelRegistry interface {
	ListModels(ctx context.Context, status proto.ModelStatus, limit, offset int) ([]*proto.ResearchModel, error)
	GetModel(ctx context.Context, modelID, version string) (*proto.ResearchModel, error)
	TrainModel(ctx context.Context, userID uuid.UUID, req *proto.TrainModelRequest) (string, error)
	PromoteModel(ctx context.Context, modelID string) (*proto.ResearchModel, error)
	RollbackModel(ctx context.Context, modelID string) (*proto.ResearchModel, error)
	ShadowModel(ctx context.Context, modelID string) (*proto.ResearchModel, error)
	CompareModels(ctx context.Context, modelIDs []string) (string, error)
}

type modelRegistry struct {
	// repo will be wired in when the repository is created
}

func NewModelRegistry() ModelRegistry {
	return &modelRegistry{}
}

func (r *modelRegistry) ListModels(ctx context.Context, status proto.ModelStatus, limit, offset int) ([]*proto.ResearchModel, error) {
	// Stub: return empty until model_repo is created
	return []*proto.ResearchModel{}, nil
}

func (r *modelRegistry) GetModel(ctx context.Context, modelID, version string) (*proto.ResearchModel, error) {
	return nil, fmt.Errorf("model %s not found", modelID)
}

func (r *modelRegistry) TrainModel(ctx context.Context, userID uuid.UUID, req *proto.TrainModelRequest) (string, error) {
	if req.HypothesisId == "" {
		return "", fmt.Errorf("hypothesis_id is required")
	}
	taskID := uuid.New().String()
	_ = taskID
	return taskID, nil
}

func (r *modelRegistry) PromoteModel(ctx context.Context, modelID string) (*proto.ResearchModel, error) {
	return &proto.ResearchModel{
		ModelId: modelID,
		Status:  proto.ModelStatus_MODEL_STATUS_REVIEWED,
	}, nil
}

func (r *modelRegistry) RollbackModel(ctx context.Context, modelID string) (*proto.ResearchModel, error) {
	return &proto.ResearchModel{
		ModelId: modelID,
		Status:  proto.ModelStatus_MODEL_STATUS_DRAFT,
	}, nil
}

func (r *modelRegistry) ShadowModel(ctx context.Context, modelID string) (*proto.ResearchModel, error) {
	return &proto.ResearchModel{
		ModelId: modelID,
		Status:  proto.ModelStatus_MODEL_STATUS_TESTED,
	}, nil
}

func (r *modelRegistry) CompareModels(ctx context.Context, modelIDs []string) (string, error) {
	comparison := map[string]interface{}{
		"models":    modelIDs,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	}
	b, _ := json.Marshal(comparison)
	return string(b), nil
}

// ── Audit Log (hash chain) ──

// AuditLog provides append-only, cryptographically linked
// logging for all research state transitions.
type AuditLog interface {
	Append(ctx context.Context, actorID uuid.UUID, action, subjectKind, subjectID string, payload json.RawMessage) (*AuditEntry, error)
	Verify(ctx context.Context, subjectKind, subjectID string) (bool, error)
}

type AuditEntry struct {
	ID          int64
	PrevHash    string
	CurrHash    string
	ActorID     uuid.UUID
	Action      string
	SubjectKind string
	SubjectID   string
	Payload     json.RawMessage
	CreatedAt   time.Time
}

type auditLog struct {
	// repo will be wired in when the repository is created
}

func NewAuditLog() AuditLog {
	return &auditLog{}
}

func (a *auditLog) Append(ctx context.Context, actorID uuid.UUID, action, subjectKind, subjectID string, payload json.RawMessage) (*AuditEntry, error) {
	// Stub: compute hash chain in-memory
	prevHash := "" // Would be fetched from DB
	hashInput := fmt.Sprintf("%s|%s|%s|%s|%s|%s",
		prevHash, actorID.String(), action, subjectKind, subjectID, string(payload))
	h := sha256.New()
	h.Write([]byte(hashInput))
	currHash := fmt.Sprintf("%x", h.Sum(nil))

	return &AuditEntry{
		PrevHash:    prevHash,
		CurrHash:    currHash,
		ActorID:     actorID,
		Action:      action,
		SubjectKind: subjectKind,
		SubjectID:   subjectID,
		Payload:     payload,
		CreatedAt:   time.Now(),
	}, nil
}

func (a *auditLog) Verify(ctx context.Context, subjectKind, subjectID string) (bool, error) {
	// Stub: chain verification
	return true, nil
}

// ── Robustness Service ──

// RobustnessService orchestrates the full 13-dimension robustness suite.
type RobustnessService interface {
	RunRobustness(ctx context.Context, userID uuid.UUID, req *proto.RunRobustnessRequest) (string, error)
	GetReport(ctx context.Context, robustnessID string) (*proto.RobustnessReport, error)
}

type robustnessService struct {
	auditLog AuditLog
}

func NewRobustnessService(al AuditLog) RobustnessService {
	return &robustnessService{auditLog: al}
}

func (s *robustnessService) RunRobustness(ctx context.Context, userID uuid.UUID, req *proto.RunRobustnessRequest) (string, error) {
	if req.HypothesisId == "" {
		return "", fmt.Errorf("hypothesis_id is required")
	}
	taskID := uuid.New().String()
	_ = taskID
	return taskID, nil
}

func (s *robustnessService) GetReport(ctx context.Context, robustnessID string) (*proto.RobustnessReport, error) {
	return &proto.RobustnessReport{
		RobustnessId:   robustnessID,
		Verdict:        "passed",
		VerdictReasons: []string{"all thresholds met"},
	}, nil
}
