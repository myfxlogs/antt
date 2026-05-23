package connect

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "anttrader/gen/proto"
	"anttrader/internal/indicator/dsl"
	"anttrader/internal/repository"
	"anttrader/internal/service"
)

// IndicatorComposerService implements the Connect service for user-defined
// indicator packages (P2-P5: DSL composition, sandbox, asset library, marketplace).
type IndicatorComposerService struct {
	repo     *repository.IndicatorPackageRepository
	klineSvc *service.KlineService
}

func NewIndicatorComposerService(repo *repository.IndicatorPackageRepository, klineSvc *service.KlineService) *IndicatorComposerService {
	return &IndicatorComposerService{repo: repo, klineSvc: klineSvc}
}

// ValidateIndicatorDSL validates a DSL JSON without persisting.
func (s *IndicatorComposerService) ValidateIndicatorDSL(ctx context.Context, req *connect.Request[v1.ValidateIndicatorDSLRequest]) (*connect.Response[v1.ValidateIndicatorDSLResponse], error) {
	root, err := parseDSLRoot(req.Msg.GetDslJson())
	if err != nil {
		return connect.NewResponse(&v1.ValidateIndicatorDSLResponse{
			Valid: false,
			Errors: []*v1.DSLValidationError{
				{Path: "$", Message: fmt.Sprintf("failed to parse DSL: %v", err)},
			},
		}), nil
	}
	errs := dsl.ValidateDSLRoot(root)
	if len(errs) > 0 {
		out := make([]*v1.DSLValidationError, len(errs))
		for i, e := range errs {
			out[i] = &v1.DSLValidationError{Path: e.Path, Message: e.Message}
		}
		return connect.NewResponse(&v1.ValidateIndicatorDSLResponse{Valid: false, Errors: out}), nil
	}
	return connect.NewResponse(&v1.ValidateIndicatorDSLResponse{Valid: true}), nil
}

// CreateIndicatorPackage creates a new draft indicator package.
func (s *IndicatorComposerService) CreateIndicatorPackage(ctx context.Context, req *connect.Request[v1.CreateIndicatorPackageRequest]) (*connect.Response[v1.IndicatorPackage], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Msg.GetName())
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("name is required"))
	}
	// Parse and validate DSL
	dslRoot, err := parseDSLRoot(req.Msg.GetDslJson())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("invalid DSL: %w", err))
	}
	valErrs := dsl.ValidateDSLRoot(dslRoot)
	if len(valErrs) > 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("DSL validation failed: %v", valErrs[0].Message))
	}

	dslBytes, _ := json.Marshal(dslRoot)
	outputKeys := make([]string, 0, len(dslRoot.Outputs))
	for k := range dslRoot.Outputs {
		outputKeys = append(outputKeys, k)
	}

	visibility := "private"
	if v := strings.TrimSpace(req.Msg.GetVisibility()); v == "public" {
		visibility = "public"
	}

	version := fmt.Sprintf("dsl-%s", time.Now().Format("20060102-150405"))
	pkg := &repository.IndicatorPackage{
		UserID:       userID,
		Name:         name,
		Version:      version,
		DSLJSON:      dslBytes,
		OutputKeys:   outputKeys,
		Status:       "draft",
		ReviewStatus: "pending",
		Visibility:   visibility,
		LicenseType:  "free",
		Description:  req.Msg.GetDescription(),
		CreatedBy:    userID,
	}
	if err := s.repo.Create(ctx, pkg); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(indicatorPackageToProto(pkg)), nil
}

// ListIndicatorPackages lists the caller's packages, optionally including public ones.
func (s *IndicatorComposerService) ListIndicatorPackages(ctx context.Context, req *connect.Request[v1.ListIndicatorPackagesRequest]) (*connect.Response[v1.ListIndicatorPackagesResponse], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.repo.List(ctx, userID, req.Msg.GetIncludePublic(), int(req.Msg.GetLimit()), int(req.Msg.GetOffset()))
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	out := make([]*v1.IndicatorPackage, len(rows))
	for i := range rows {
		out[i] = indicatorPackageToProto(&rows[i])
	}
	return connect.NewResponse(&v1.ListIndicatorPackagesResponse{Packages: out}), nil
}

// GetIndicatorPackage returns a single package (caller-owned only).
func (s *IndicatorComposerService) GetIndicatorPackage(ctx context.Context, req *connect.Request[v1.GetIndicatorPackageRequest]) (*connect.Response[v1.IndicatorPackage], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	packageID, err := parseRequestUUID(req.Msg.GetPackageId())
	if err != nil {
		return nil, err
	}
	pkg, err := s.repo.Get(ctx, userID, packageID)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(indicatorPackageToProto(pkg)), nil
}

// UpdateIndicatorPackageDSL updates the DSL of a draft package.
func (s *IndicatorComposerService) UpdateIndicatorPackageDSL(ctx context.Context, req *connect.Request[v1.UpdateIndicatorPackageDSLRequest]) (*connect.Response[v1.IndicatorPackage], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	packageID, err := parseRequestUUID(req.Msg.GetPackageId())
	if err != nil {
		return nil, err
	}
	dslRoot, err := parseDSLRoot(req.Msg.GetDslJson())
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("invalid DSL: %w", err))
	}
	valErrs := dsl.ValidateDSLRoot(dslRoot)
	if len(valErrs) > 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("DSL validation failed: %v", valErrs[0].Message))
	}
	dslBytes, _ := json.Marshal(dslRoot)
	outputKeys := make([]string, 0, len(dslRoot.Outputs))
	for k := range dslRoot.Outputs {
		outputKeys = append(outputKeys, k)
	}
	version := fmt.Sprintf("dsl-%s", time.Now().Format("20060102-150405"))
	pkg, err := s.repo.UpdateDSL(ctx, packageID, userID, dslBytes, outputKeys, version)
	if err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	return connect.NewResponse(indicatorPackageToProto(pkg)), nil
}

// EvaluateIndicatorPackage evaluates a package's DSL against kline data.
func (s *IndicatorComposerService) EvaluateIndicatorPackage(ctx context.Context, req *connect.Request[v1.EvaluateIndicatorPackageRequest]) (*connect.Response[v1.EvaluateIndicatorPackageResponse], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	packageID, err := parseRequestUUID(req.Msg.GetPackageId())
	if err != nil {
		return nil, err
	}
	pkg, err := s.repo.Get(ctx, userID, packageID)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}

	// Load klines
	accountID, err := parseRequestUUID(req.Msg.GetAccountId())
	if err != nil {
		return nil, err
	}
	count := int(req.Msg.GetCount())
	if count <= 0 {
		count = 120
	}
	if count > 500 {
		count = 500
	}

	klineReq := &service.KlineRequest{
		AccountID: accountID.String(),
		Symbol:    req.Msg.GetSymbol(),
		Timeframe: req.Msg.GetTimeframe(),
		Count:     count,
	}
	klines, err := s.klineSvc.GetKlines(ctx, userID, accountID, klineReq)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to load klines: %w", err))
	}
	bars := klinesToRegimeBars(klines)
	if len(bars) < 2 {
		return nil, connect.NewError(connect.CodeFailedPrecondition, fmt.Errorf("not enough klines"))
	}

	// Parse DSL and evaluate
	var root dsl.DSLRoot
	if err := json.Unmarshal(pkg.DSLJSON, &root); err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("failed to parse stored DSL: %w", err))
	}
	evalCtx := dsl.NewEvalContext(bars)
	features, err := evalCtx.EvaluateRoot(&root)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, fmt.Errorf("evaluation failed: %w", err))
	}

	return connect.NewResponse(&v1.EvaluateIndicatorPackageResponse{Features: features}), nil
}

// SubmitIndicatorForReview submits a package for review.
func (s *IndicatorComposerService) SubmitIndicatorForReview(ctx context.Context, req *connect.Request[v1.SubmitIndicatorForReviewRequest]) (*connect.Response[v1.IndicatorPackage], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	packageID, err := parseRequestUUID(req.Msg.GetPackageId())
	if err != nil {
		return nil, err
	}
	pkg, err := s.repo.SubmitForReview(ctx, packageID, userID)
	if err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	return connect.NewResponse(indicatorPackageToProto(pkg)), nil
}

// ReviewIndicatorPackage is an admin operation to approve or reject a package.
func (s *IndicatorComposerService) ReviewIndicatorPackage(ctx context.Context, req *connect.Request[v1.ReviewIndicatorPackageRequest]) (*connect.Response[v1.IndicatorPackage], error) {
	if _, err := getUserIDFromContext(ctx); err != nil {
		return nil, err
	}
	// TODO: add admin role check via interceptor
	packageID, err := parseRequestUUID(req.Msg.GetPackageId())
	if err != nil {
		return nil, err
	}
	reviewStatus := req.Msg.GetReviewStatus()
	if reviewStatus != "approved" && reviewStatus != "rejected" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("review_status must be 'approved' or 'rejected'"))
	}
	var ratingSummary *string
	if s := strings.TrimSpace(req.Msg.GetRatingSummary()); s != "" {
		ratingSummary = &s
	}
	pkg, err := s.repo.Review(ctx, packageID, reviewStatus, ratingSummary)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	return connect.NewResponse(indicatorPackageToProto(pkg)), nil
}

// CloneIndicatorPackage clones a public package into the caller's workspace.
func (s *IndicatorComposerService) CloneIndicatorPackage(ctx context.Context, req *connect.Request[v1.CloneIndicatorPackageRequest]) (*connect.Response[v1.IndicatorPackage], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	packageID, err := parseRequestUUID(req.Msg.GetPackageId())
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Msg.GetName())
	if name == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, fmt.Errorf("name is required"))
	}
	pkg, err := s.repo.Clone(ctx, packageID, userID, name)
	if err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	return connect.NewResponse(indicatorPackageToProto(pkg)), nil
}

// ArchiveIndicatorPackage archives a non-active package.
func (s *IndicatorComposerService) ArchiveIndicatorPackage(ctx context.Context, req *connect.Request[v1.ArchiveIndicatorPackageRequest]) (*connect.Response[v1.IndicatorPackage], error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	packageID, err := parseRequestUUID(req.Msg.GetPackageId())
	if err != nil {
		return nil, err
	}
	pkg, err := s.repo.Archive(ctx, packageID, userID)
	if err != nil {
		return nil, connect.NewError(connect.CodeFailedPrecondition, err)
	}
	return connect.NewResponse(indicatorPackageToProto(pkg)), nil
}

// ==================== Helpers ====================

func parseDSLRoot(s *structpb.Struct) (*dsl.DSLRoot, error) {
	if s == nil || len(s.GetFields()) == 0 {
		return &dsl.DSLRoot{Version: dsl.Version, Outputs: map[string]*dsl.Node{}}, nil
	}
	bytes, err := json.Marshal(s.AsMap())
	if err != nil {
		return nil, err
	}
	var root dsl.DSLRoot
	if err := json.Unmarshal(bytes, &root); err != nil {
		return nil, err
	}
	if root.Version == "" {
		root.Version = dsl.Version
	}
	if root.Outputs == nil {
		root.Outputs = map[string]*dsl.Node{}
	}
	return &root, nil
}

func indicatorPackageToProto(pkg *repository.IndicatorPackage) *v1.IndicatorPackage {
	dslJSON := &structpb.Struct{}
	if len(pkg.DSLJSON) > 0 {
		var m map[string]interface{}
		if err := json.Unmarshal(pkg.DSLJSON, &m); err == nil {
			s, _ := structpb.NewStruct(m)
			dslJSON = s
		}
	}
	outputKeys := make([]string, len(pkg.OutputKeys))
	copy(outputKeys, pkg.OutputKeys)

	out := &v1.IndicatorPackage{
		Id:           pkg.ID.String(),
		UserId:       pkg.UserID.String(),
		Name:         pkg.Name,
		Version:      pkg.Version,
		DslJson:      dslJSON,
		OutputKeys:   outputKeys,
		Status:       pkg.Status,
		ReviewStatus: pkg.ReviewStatus,
		Visibility:   pkg.Visibility,
		LicenseType:  pkg.LicenseType,
		Description:  pkg.Description,
		CloneCount:   int32(pkg.CloneCount),
		CreatedAt:    timestamppb.New(pkg.CreatedAt),
		UpdatedAt:    timestamppb.New(pkg.UpdatedAt),
	}
	if pkg.Price != nil {
		out.Price = *pkg.Price
	}
	if pkg.RatingSummary != nil {
		out.RatingSummary = *pkg.RatingSummary
	}
	if pkg.ActivatedAt != nil {
		out.ActivatedAt = timestamppb.New(*pkg.ActivatedAt)
	}
	return out
}
