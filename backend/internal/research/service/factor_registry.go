package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	proto "anttrader/gen/proto"
	repo "anttrader/internal/research/repository"
)

// ── Built-in factor definitions ──

type builtinFactorDef struct {
	FactorID string
	Kind     string
	Category string
}

var builtinFactors = []builtinFactorDef{
	{FactorID: "mom_20", Kind: "TIME_SERIES", Category: "momentum"},
	{FactorID: "rev_5", Kind: "TIME_SERIES", Category: "momentum"},
	{FactorID: "vol_20", Kind: "TIME_SERIES", Category: "volatility"},
	{FactorID: "atr_pct_14", Kind: "TIME_SERIES", Category: "volatility"},
	{FactorID: "rsi_dev_14", Kind: "TIME_SERIES", Category: "technical"},
	{FactorID: "xs_mom_20", Kind: "CROSS_SECTION", Category: "cross_sectional"},
	{FactorID: "xs_vol_20", Kind: "CROSS_SECTION", Category: "cross_sectional"},
}

// ── Interface ──

// FactorRegistry manages the factor catalog.
type FactorRegistry interface {
	CreateFactor(ctx context.Context, userID uuid.UUID, req *proto.CreateFactorRequest) (*proto.ResearchFactor, error)
	ListFactors(ctx context.Context, kind proto.FactorKind, status proto.FactorStatus, source, category string, limit, offset int) ([]*proto.ResearchFactor, error)
	GetFactor(ctx context.Context, factorID string) (*proto.ResearchFactor, error)
	RegisterBuiltinFactors(ctx context.Context, userID uuid.UUID) error
	RunSingleFactorTest(ctx context.Context, userID uuid.UUID, req *proto.RunSingleFactorTestRequest) (string, error)
	ApproveFactor(ctx context.Context, factorID string) error
	DeprecateFactor(ctx context.Context, factorID string) error

	// ── New methods ──
	ValidateFormula(ctx context.Context, req *proto.ValidateFactorFormulaRequest) (*proto.ValidateFactorFormulaResponse, error)
	ExplainFormula(ctx context.Context, req *proto.ExplainFactorFormulaRequest) (*proto.ExplainFactorFormulaResponse, error)
	SetTraceRepo(repo *repo.FactorAITraceRepository)
}

// ── Implementation ──

type factorRegistry struct {
	repo      *repo.ResearchFactorRepository
	traceRepo *repo.FactorAITraceRepository
}

// NewFactorRegistry constructs a FactorRegistry.
func NewFactorRegistry(repo *repo.ResearchFactorRepository) FactorRegistry {
	return &factorRegistry{repo: repo}
}

func (r *factorRegistry) SetTraceRepo(tr *repo.FactorAITraceRepository) {
	r.traceRepo = tr
}

// ── CreateFactor ──

func (r *factorRegistry) CreateFactor(ctx context.Context, userID uuid.UUID, req *proto.CreateFactorRequest) (*proto.ResearchFactor, error) {
	if req.GetFactorId() == "" {
		return nil, errors.New("factor_id is required")
	}
	if req.GetCategory() == "" {
		return nil, errors.New("category is required")
	}
	if req.GetFormula() == "" {
		return nil, errors.New("formula is required")
	}

	kindStr := protoFactorKindToString(req.GetKind())
	if kindStr == "" {
		return nil, errors.New("kind is required")
	}

	// Validate formula before saving
	valRes := ValidateFormula(req.GetFormula(), kindStr, req.GetCategory())
	if !valRes.Valid {
		return nil, fmt.Errorf("formula validation failed: %s", strings.Join(valRes.Errors, "; "))
	}

	// Validate assistant_trace_id ownership
	assistantTraceID := req.GetAssistantTraceId()
	aiAssisted := assistantTraceID != ""
	if aiAssisted && r.traceRepo != nil {
		trace, err := r.traceRepo.GetByID(ctx, assistantTraceID)
		if err != nil {
			return nil, fmt.Errorf("assistant_trace_id not found: %w", err)
		}
		if trace.OwnerID != userID.String() {
			return nil, errors.New("assistant_trace_id does not belong to current user")
		}
	}

	displayName := req.GetDisplayName()
	if displayName == "" {
		displayName = req.GetFactorId()
	}

	source := "manual"
	switch req.GetSource() {
	case proto.FactorSource_FACTOR_SOURCE_MANUAL:
		source = "manual"
	case proto.FactorSource_FACTOR_SOURCE_TEMPLATE:
		source = "template"
	case proto.FactorSource_FACTOR_SOURCE_AI_GENERATED:
		source = "ai_generated"
	case proto.FactorSource_FACTOR_SOURCE_AI_MODIFIED:
		source = "ai_modified"
	}

	// Build FactorSpec JSON
	type factorSpecJSON struct {
		FactorID      string    `json:"factor_id"`
		Kind          string    `json:"kind"`
		Category      string    `json:"category"`
		Formula       string    `json:"formula"`
		Horizon       string    `json:"horizon,omitempty"`
		ParamsJSON    string    `json:"params_json,omitempty"`
		Neutralization []string `json:"neutralization,omitempty"`
		Winsorize     []float64 `json:"winsorize,omitempty"`
		Standardize   string    `json:"standardize,omitempty"`
		Rationale     string    `json:"rationale,omitempty"`
		RequiresKind  string    `json:"requires_kind,omitempty"`
	}
	spec := factorSpecJSON{
		FactorID:      req.GetFactorId(),
		Kind:          kindStr,
		Category:      req.GetCategory(),
		Formula:       req.GetFormula(),
		Horizon:       req.GetHorizon(),
		ParamsJSON:    req.GetParamsJson(),
		Neutralization: req.GetNeutralization(),
		Winsorize:     req.GetWinsorize(),
		Standardize:   req.GetStandardize(),
		Rationale:     req.GetRationale(),
		RequiresKind:  req.GetRequiresKind(),
	}
	specData, err := json.Marshal(spec)
	if err != nil {
		return nil, fmt.Errorf("marshal factor spec: %w", err)
	}

	repoF := &repo.ResearchFactor{
		FactorID:         req.GetFactorId(),
		Kind:             kindStr,
		Category:         req.GetCategory(),
		Spec:             specData,
		Status:           "DRAFT",
		OwnerID:          userID,
		DisplayName:      displayName,
		Formula:          req.GetFormula(),
		Horizon:          req.GetHorizon(),
		ParamsJSON:       json.RawMessage(req.GetParamsJson()),
		Standardize:      req.GetStandardize(),
		Neutralization:   req.GetNeutralization(),
		Winsorize:        req.GetWinsorize(),
		RequiresKind:     req.GetRequiresKind(),
		Rationale:        req.GetRationale(),
		Source:           source,
		AIAssisted:       aiAssisted,
		AssistantTraceID: assistantTraceID,
		SchemaVersion:    "2.0",
	}
	if err := r.repo.Create(ctx, repoF); err != nil {
		return nil, fmt.Errorf("create factor: %w", err)
	}

	// If AI-assisted, link trace to factor_id
	if aiAssisted && r.traceRepo != nil {
		_ = r.traceRepo.UpdateFactorID(ctx, assistantTraceID, req.GetFactorId())
		if len(req.GetAcceptedFields()) > 0 {
			_ = r.traceRepo.UpdateAcceptedFields(ctx, assistantTraceID, req.GetAcceptedFields())
		}
	}

	// Re-read to get created_at / updated_at.
	created, err := r.repo.GetByID(ctx, req.GetFactorId())
	if err != nil {
		return nil, fmt.Errorf("read back created factor: %w", err)
	}
	return repoFactorToProto(created), nil
}

// ── ListFactors ──

func (r *factorRegistry) ListFactors(ctx context.Context, kind proto.FactorKind, status proto.FactorStatus, source, category string, limit, offset int) ([]*proto.ResearchFactor, error) {
	kindStr := protoFactorKindToString(kind)
	statusStr := protoFactorStatusToString(status)
	factors, err := r.repo.List(ctx, kindStr, statusStr, source, category, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list factors: %w", err)
	}
	out := make([]*proto.ResearchFactor, 0, len(factors))
	for _, f := range factors {
		out = append(out, repoFactorToProto(f))
	}
	return out, nil
}

// ── GetFactor ──

func (r *factorRegistry) GetFactor(ctx context.Context, factorID string) (*proto.ResearchFactor, error) {
	f, err := r.repo.GetByID(ctx, factorID)
	if err != nil {
		return nil, fmt.Errorf("factor not found: %w", err)
	}
	return repoFactorToProto(f), nil
}

// ── RegisterBuiltinFactors ──

func (r *factorRegistry) RegisterBuiltinFactors(ctx context.Context, userID uuid.UUID) error {
	for _, def := range builtinFactors {
		existing, err := r.repo.GetByID(ctx, def.FactorID)
		if err == nil && existing != nil {
			continue
		}

		specData, _ := json.Marshal(map[string]string{
			"factor_id": def.FactorID,
			"kind":      def.Kind,
			"category":  def.Category,
		})

		repoF := &repo.ResearchFactor{
			FactorID: def.FactorID,
			Kind:     def.Kind,
			Category: def.Category,
			Spec:     specData,
			Status:   "DRAFT",
			OwnerID:  userID,
			Source:   "manual",
		}

		if err := r.repo.Create(ctx, repoF); err != nil {
			return fmt.Errorf("register builtin factor %s: %w", def.FactorID, err)
		}
	}
	return nil
}

// ── RunSingleFactorTest ──

func (r *factorRegistry) RunSingleFactorTest(ctx context.Context, userID uuid.UUID, req *proto.RunSingleFactorTestRequest) (string, error) {
	if req.GetFactorId() == "" {
		return "", errors.New("factor_id is required")
	}
	if req.GetHypothesisId() == "" {
		return "", errors.New("hypothesis_id is required")
	}

	_, err := r.repo.GetByID(ctx, req.GetFactorId())
	if err != nil {
		return "", fmt.Errorf("factor not found: %w", err)
	}

	taskID := uuid.New().String()

	if err := r.repo.UpdateStatus(ctx, req.GetFactorId(), "TESTED"); err != nil {
		return "", fmt.Errorf("update factor status: %w", err)
	}

	return taskID, nil
}

// ── ApproveFactor ──

func (r *factorRegistry) ApproveFactor(ctx context.Context, factorID string) error {
	if factorID == "" {
		return errors.New("factor_id is required")
	}
	if err := r.repo.UpdateStatus(ctx, factorID, "APPROVED"); err != nil {
		return fmt.Errorf("approve factor: %w", err)
	}
	return nil
}

// ── DeprecateFactor ──

func (r *factorRegistry) DeprecateFactor(ctx context.Context, factorID string) error {
	if factorID == "" {
		return errors.New("factor_id is required")
	}
	if err := r.repo.UpdateStatus(ctx, factorID, "DEPRECATED"); err != nil {
		return fmt.Errorf("deprecate factor: %w", err)
	}
	return nil
}

// ── ValidateFormula ──

func (r *factorRegistry) ValidateFormula(ctx context.Context, req *proto.ValidateFactorFormulaRequest) (*proto.ValidateFactorFormulaResponse, error) {
	kindStr := protoFactorKindToString(req.GetKind())
	res := ValidateFormula(req.GetFormula(), kindStr, req.GetCategory())
	return &proto.ValidateFactorFormulaResponse{
		Valid:            res.Valid,
		NormalizedFormula: res.NormalizedFormula,
		RequiredFields:   res.RequiredFields,
		MinLookback:      int32(res.MinLookback),
		Warnings:         res.Warnings,
		Errors:           res.Errors,
		Explanation:      res.Explanation,
		Suggestions:      res.Suggestions,
	}, nil
}

// ── ExplainFormula ──

func (r *factorRegistry) ExplainFormula(ctx context.Context, req *proto.ExplainFactorFormulaRequest) (*proto.ExplainFactorFormulaResponse, error) {
	res := ValidateFormula(req.GetFormula(), "TIME_SERIES", "")
	explanation := res.Explanation
	if !res.Valid {
		explanation = fmt.Sprintf("公式存在以下问题：%s", strings.Join(res.Errors, "；"))
	}
	return &proto.ExplainFactorFormulaResponse{
		Explanation: explanation,
		Warnings:    res.Warnings,
		Suggestions: res.Suggestions,
	}, nil
}

// ── Conversion helpers ──

func protoFactorKindToString(k proto.FactorKind) string {
	switch k {
	case proto.FactorKind_FACTOR_KIND_TIME_SERIES:
		return "TIME_SERIES"
	case proto.FactorKind_FACTOR_KIND_CROSS_SECTION:
		return "CROSS_SECTION"
	default:
		return ""
	}
}

func stringToProtoFactorKind(s string) proto.FactorKind {
	switch s {
	case "TIME_SERIES":
		return proto.FactorKind_FACTOR_KIND_TIME_SERIES
	case "CROSS_SECTION":
		return proto.FactorKind_FACTOR_KIND_CROSS_SECTION
	default:
		return proto.FactorKind_FACTOR_KIND_UNSPECIFIED
	}
}

func protoFactorStatusToString(s proto.FactorStatus) string {
	switch s {
	case proto.FactorStatus_FACTOR_STATUS_DRAFT:
		return "DRAFT"
	case proto.FactorStatus_FACTOR_STATUS_TESTED:
		return "TESTED"
	case proto.FactorStatus_FACTOR_STATUS_REVIEWED:
		return "REVIEWED"
	case proto.FactorStatus_FACTOR_STATUS_APPROVED:
		return "APPROVED"
	case proto.FactorStatus_FACTOR_STATUS_PAPER_PENDING:
		return "PAPER_PENDING"
	case proto.FactorStatus_FACTOR_STATUS_PRODUCTION_APPROVED:
		return "PRODUCTION_APPROVED"
	case proto.FactorStatus_FACTOR_STATUS_DEPRECATED:
		return "DEPRECATED"
	default:
		return ""
	}
}

func stringToProtoFactorStatus(s string) proto.FactorStatus {
	switch s {
	case "DRAFT":
		return proto.FactorStatus_FACTOR_STATUS_DRAFT
	case "TESTED":
		return proto.FactorStatus_FACTOR_STATUS_TESTED
	case "REVIEWED":
		return proto.FactorStatus_FACTOR_STATUS_REVIEWED
	case "APPROVED":
		return proto.FactorStatus_FACTOR_STATUS_APPROVED
	case "PAPER_PENDING":
		return proto.FactorStatus_FACTOR_STATUS_PAPER_PENDING
	case "PRODUCTION_APPROVED":
		return proto.FactorStatus_FACTOR_STATUS_PRODUCTION_APPROVED
	case "DEPRECATED":
		return proto.FactorStatus_FACTOR_STATUS_DEPRECATED
	default:
		return proto.FactorStatus_FACTOR_STATUS_UNSPECIFIED
	}
}

func sourceToProtostr(s string) proto.FactorSource {
	switch s {
	case "manual":
		return proto.FactorSource_FACTOR_SOURCE_MANUAL
	case "template":
		return proto.FactorSource_FACTOR_SOURCE_TEMPLATE
	case "ai_generated":
		return proto.FactorSource_FACTOR_SOURCE_AI_GENERATED
	case "ai_modified":
		return proto.FactorSource_FACTOR_SOURCE_AI_MODIFIED
	default:
		return proto.FactorSource_FACTOR_SOURCE_UNSPECIFIED
	}
}

func repoFactorToProto(f *repo.ResearchFactor) *proto.ResearchFactor {
	if f == nil {
		return nil
	}
	return &proto.ResearchFactor{
		FactorId:         f.FactorID,
		Category:         f.Category,
		SpecJson:         string(f.Spec),
		Status:           stringToProtoFactorStatus(f.Status),
		OwnerId:          f.OwnerID.String(),
		DisplayName:      f.DisplayName,
		Source:           sourceToProtostr(f.Source),
		Formula:          f.Formula,
		Horizon:          f.Horizon,
		Rationale:        f.Rationale,
		AiAssisted:       f.AIAssisted,
		AssistantTraceId: f.AssistantTraceID,
		CreatedAt:        timestamppb.New(f.CreatedAt),
		UpdatedAt:        timestamppb.New(f.UpdatedAt),
	}
}
