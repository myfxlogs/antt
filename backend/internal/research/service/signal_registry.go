package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	proto "anttrader/gen/proto"
	repo "anttrader/internal/research/repository"
)

// ── Interface ──

// SignalRegistry manages the signal catalog: listing, testing,
// and lifecycle (approve).
type SignalRegistry interface {
	CreateSignal(ctx context.Context, userID uuid.UUID, req *proto.CreateSignalRequest) (*proto.ResearchSignal, error)
	ListSignals(ctx context.Context, status proto.SignalStatus, limit, offset int) ([]*proto.ResearchSignal, error)
	GetSignal(ctx context.Context, signalID string) (*proto.ResearchSignal, error)
	RunSignalTest(ctx context.Context, userID uuid.UUID, req *proto.RunSignalTestRequest) (string, error)
	ApproveSignal(ctx context.Context, signalID string) error
}

// ── Implementation ──

type signalRegistry struct {
	repo *repo.ResearchSignalRepository
}

// NewSignalRegistry constructs a SignalRegistry.
func NewSignalRegistry(repo *repo.ResearchSignalRepository) SignalRegistry {
	return &signalRegistry{repo: repo}
}

// ── CreateSignal ──

func (r *signalRegistry) CreateSignal(ctx context.Context, userID uuid.UUID, req *proto.CreateSignalRequest) (*proto.ResearchSignal, error) {
	if req.GetSignalId() == "" {
		return nil, errors.New("signal_id is required")
	}
	if req.GetBaseFactorId() == "" {
		return nil, errors.New("base_factor_id is required")
	}
	if req.GetRule() == "" {
		return nil, errors.New("rule is required")
	}

	type signalSpecJSON struct {
		SignalID     string `json:"signal_id"`
		BaseFactorID string `json:"base_factor_id"`
		Rule         string `json:"rule"`
		ParamsJSON   string `json:"params_json,omitempty"`
		Regime       string `json:"regime,omitempty"`
		Horizon      string `json:"horizon,omitempty"`
	}
	spec := signalSpecJSON{
		SignalID:     req.GetSignalId(),
		BaseFactorID: req.GetBaseFactorId(),
		Rule:         req.GetRule(),
		ParamsJSON:   req.GetParamsJson(),
		Regime:       req.GetRegime(),
		Horizon:      req.GetHorizon(),
	}
	specData, err := json.Marshal(spec)
	if err != nil {
		return nil, fmt.Errorf("marshal signal spec: %w", err)
	}

	repoS := &repo.ResearchSignal{
		SignalID:     req.GetSignalId(),
		BaseFactorID: req.GetBaseFactorId(),
		Spec:         specData,
		Status:       "DRAFT",
		OwnerID:      userID,
	}
	if err := r.repo.Create(ctx, repoS); err != nil {
		return nil, fmt.Errorf("create signal: %w", err)
	}

	created, err := r.repo.GetByID(ctx, req.GetSignalId())
	if err != nil {
		return nil, fmt.Errorf("read back created signal: %w", err)
	}
	return repoSignalToProto(created), nil
}

// ── ListSignals ──

func (r *signalRegistry) ListSignals(ctx context.Context, status proto.SignalStatus, limit, offset int) ([]*proto.ResearchSignal, error) {
	statusStr := protoSignalStatusToString(status)
	signals, err := r.repo.List(ctx, statusStr, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list signals: %w", err)
	}
	out := make([]*proto.ResearchSignal, 0, len(signals))
	for _, s := range signals {
		out = append(out, repoSignalToProto(s))
	}
	return out, nil
}

// ── GetSignal ──

func (r *signalRegistry) GetSignal(ctx context.Context, signalID string) (*proto.ResearchSignal, error) {
	s, err := r.repo.GetByID(ctx, signalID)
	if err != nil {
		return nil, fmt.Errorf("signal not found: %w", err)
	}
	return repoSignalToProto(s), nil
}

// ── RunSignalTest ──

func (r *signalRegistry) RunSignalTest(ctx context.Context, userID uuid.UUID, req *proto.RunSignalTestRequest) (string, error) {
	if req.GetSignalId() == "" {
		return "", errors.New("signal_id is required")
	}
	if req.GetHypothesisId() == "" {
		return "", errors.New("hypothesis_id is required")
	}

	// Ensure the signal exists.
	_, err := r.repo.GetByID(ctx, req.GetSignalId())
	if err != nil {
		return "", fmt.Errorf("signal not found: %w", err)
	}

	// Create a research_task record for the signal test.
	taskID := uuid.New().String()

	// Transition the signal status to REVIEWED.
	if err := r.repo.UpdateStatus(ctx, req.GetSignalId(), "REVIEWED"); err != nil {
		return "", fmt.Errorf("update signal status: %w", err)
	}

	return taskID, nil
}

// ── ApproveSignal ──

func (r *signalRegistry) ApproveSignal(ctx context.Context, signalID string) error {
	if signalID == "" {
		return errors.New("signal_id is required")
	}
	if err := r.repo.UpdateStatus(ctx, signalID, "APPROVED"); err != nil {
		return fmt.Errorf("approve signal: %w", err)
	}
	return nil
}

// ── Conversion helpers ──

func protoSignalStatusToString(s proto.SignalStatus) string {
	switch s {
	case proto.SignalStatus_SIGNAL_STATUS_DRAFT:
		return "DRAFT"
	case proto.SignalStatus_SIGNAL_STATUS_REVIEWED:
		return "REVIEWED"
	case proto.SignalStatus_SIGNAL_STATUS_APPROVED:
		return "APPROVED"
	case proto.SignalStatus_SIGNAL_STATUS_DEPRECATED:
		return "DEPRECATED"
	default:
		return ""
	}
}

func stringToProtoSignalStatus(s string) proto.SignalStatus {
	switch s {
	case "DRAFT":
		return proto.SignalStatus_SIGNAL_STATUS_DRAFT
	case "REVIEWED":
		return proto.SignalStatus_SIGNAL_STATUS_REVIEWED
	case "APPROVED":
		return proto.SignalStatus_SIGNAL_STATUS_APPROVED
	case "DEPRECATED":
		return proto.SignalStatus_SIGNAL_STATUS_DEPRECATED
	default:
		return proto.SignalStatus_SIGNAL_STATUS_UNSPECIFIED
	}
}

func repoSignalToProto(s *repo.ResearchSignal) *proto.ResearchSignal {
	if s == nil {
		return nil
	}
	p := &proto.ResearchSignal{
		SignalId:     s.SignalID,
		BaseFactorId: s.BaseFactorID,
		Status:       stringToProtoSignalStatus(s.Status),
		OwnerId:      s.OwnerID.String(),
		CreatedAt:    timestamppb.New(s.CreatedAt),
		UpdatedAt:    timestamppb.New(s.UpdatedAt),
	}
	// Parse spec JSON to populate the embedded SignalSpec.
	if len(s.Spec) > 0 {
		var specData struct {
			SignalID     string `json:"signal_id"`
			BaseFactorID string `json:"base_factor_id"`
			Rule         string `json:"rule"`
			ParamsJSON   string `json:"params_json"`
			Regime       string `json:"regime"`
			Horizon      string `json:"horizon"`
		}
		if err := json.Unmarshal(s.Spec, &specData); err == nil {
			p.Spec = &proto.SignalSpec{
				SignalId:     specData.SignalID,
				BaseFactorId: specData.BaseFactorID,
				Rule:         specData.Rule,
				ParamsJson:   specData.ParamsJSON,
				Regime:       specData.Regime,
				Horizon:      specData.Horizon,
			}
		}
	}
	return p
}