package connect

import (
	"context"
	"strings"

	"connectrpc.com/connect"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	proto "anttrader/gen/proto"
	researchsvc "anttrader/internal/research/service"
)

type researchDatasetHandler struct {
	svc researchsvc.DatasetBuilder
}

func (h *researchDatasetHandler) ListAccounts(
	ctx context.Context, req *connect.Request[proto.ListResearchAccountsRequest],
) (*connect.Response[proto.ListResearchAccountsResponse], error) {
	userID := mustUserID(ctx)
	accounts, err := h.svc.ListAccounts(ctx, userID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListResearchAccountsResponse{Accounts: accounts}), nil
}

func (h *researchDatasetHandler) ListSymbols(
	ctx context.Context, req *connect.Request[proto.ListSymbolsRequest],
) (*connect.Response[proto.ListSymbolsResponse], error) {
	userID := mustUserID(ctx)
	aid, _ := uuid.Parse(req.Msg.AccountId)
	symbols, err := h.svc.ListSymbols(ctx, userID, aid)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListSymbolsResponse{Symbols: symbols}), nil
}

func (h *researchDatasetHandler) BuildDataset(
	ctx context.Context, req *connect.Request[proto.BuildDatasetRequest],
	stream *connect.ServerStream[proto.BuildProgress],
) error {
	userID := mustUserID(ctx)
	send := func(p *proto.BuildProgress) {
		_ = stream.Send(p)
	}
	ds, err := h.svc.BuildStream(ctx, userID, req.Msg, send)
	if err != nil {
		_ = stream.Send(&proto.BuildProgress{Done: true, Error: err.Error()})
		return translateResearchError(err)
	}
	_ = stream.Send(&proto.BuildProgress{Done: true, Dataset: ds, Step: 7, TotalSteps: 7, Label: "done"})
	return nil
}

// translateResearchError maps backend errors to appropriate connect error codes
// with user-facing messages. Market-closed / data-unavailable errors become
// CodeFailedPrecondition so the frontend can display them as actionable warnings
// rather than raw "Internal" errors.
func translateResearchError(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	lower := strings.ToLower(msg)

	if strings.Contains(lower, "市场关闭") ||
		strings.Contains(lower, "市场已关闭") ||
		strings.Contains(lower, "market closed") ||
		strings.Contains(lower, "invalid time") ||
		strings.Contains(lower, "时间参数") ||
		strings.Contains(lower, "market_closed") ||
		strings.Contains(lower, "休市") {
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}

	if strings.Contains(lower, "primary_tf is required") ||
		strings.Contains(lower, "from is required") ||
		strings.Contains(lower, "to is required") ||
		strings.Contains(lower, "invalid from") ||
		strings.Contains(lower, "invalid to") ||
		strings.Contains(lower, "from must be before to") ||
		strings.Contains(lower, "min_bars must be greater than 0") {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}

	if strings.Contains(lower, "no kline data") ||
		strings.Contains(lower, "no history") ||
		strings.Contains(lower, "未返回历史") ||
		strings.Contains(lower, "数据不可用") ||
		strings.Contains(lower, "拒绝了时间参数") {
		return connect.NewError(connect.CodeFailedPrecondition, err)
	}

	// Unrecognized errors remain as Internal (default connect behavior).
	return connect.NewError(connect.CodeInternal, err)
}

func (h *researchDatasetHandler) GetDataset(
	ctx context.Context, req *connect.Request[proto.GetDatasetRequest],
) (*connect.Response[proto.GetDatasetResponse], error) {
	userID := mustUserID(ctx)
	dsID, _ := uuid.Parse(req.Msg.DatasetId)
	ds, err := h.svc.Get(ctx, userID, dsID)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.GetDatasetResponse{Dataset: ds}), nil
}

func (h *researchDatasetHandler) ListDatasets(
	ctx context.Context, req *connect.Request[proto.ListDatasetsRequest],
) (*connect.Response[proto.ListDatasetsResponse], error) {
	userID := mustUserID(ctx)
	kind := proto.DatasetKind_DATASET_KIND_UNSPECIFIED
	if req.Msg.Kind != nil {
		kind = *req.Msg.Kind
	}
	hid := ""
	if req.Msg.HypothesisId != nil {
		hid = *req.Msg.HypothesisId
	}
	datasets, err := h.svc.List(ctx, userID, kind, hid, int(req.Msg.Limit), int(req.Msg.Offset))
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.ListDatasetsResponse{Datasets: datasets}), nil
}

func (h *researchDatasetHandler) ExportBars(
	ctx context.Context, req *connect.Request[proto.ExportBarsRequest], stream *connect.ServerStream[proto.BarBatch],
) error {
	dsID, err := uuid.Parse(req.Msg.DatasetId)
	if err != nil {
		return connect.NewError(connect.CodeInvalidArgument, err)
	}
	bars, err := h.svc.ExportBars(ctx, dsID)
	if err != nil {
		return connect.NewError(connect.CodeInternal, err)
	}
	// Group bars by symbol for streaming
	bySymbol := make(map[string][]*proto.Bar)
	for _, b := range bars {
		bySymbol[b.Symbol] = append(bySymbol[b.Symbol], &proto.Bar{
			Time: timestamppb.New(b.OpenTime),
			Open: b.OpenPrice, High: b.HighPrice, Low: b.LowPrice, Close: b.ClosePrice,
			Volume: uint64(b.TickVolume),
		})
	}
	for sym, bs := range bySymbol {
		if err := stream.Send(&proto.BarBatch{Symbol: sym, Bars: bs}); err != nil {
			return err
		}
	}
	return nil
}

func (h *researchDatasetHandler) GetBuildDiagnostics(
	ctx context.Context, req *connect.Request[proto.GetBuildDiagnosticsRequest],
) (*connect.Response[proto.GetBuildDiagnosticsResponse], error) {
	userID := mustUserID(ctx)
	dsID, err := uuid.Parse(req.Msg.DatasetId)
	if err != nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, err)
	}
	diag, err := h.svc.GetBuildDiagnostics(ctx, userID, dsID)
	if err != nil {
		return nil, connect.NewError(connect.CodeNotFound, err)
	}
	if diag == nil {
		return connect.NewResponse(&proto.GetBuildDiagnosticsResponse{}), nil
	}
	return connect.NewResponse(&proto.GetBuildDiagnosticsResponse{
		Diagnostics: &proto.BuildDiagnostics{
			Id: diag.ID.String(), DatasetId: diag.DatasetID.String(),
			Symbol: diag.Symbol, Timeframe: diag.Timeframe,
			RequestedFrom: timestamppb.New(diag.RequestedFrom),
			RequestedTo:   timestamppb.New(diag.RequestedTo),
			SourcePath:    diag.SourcePath,
			DbRows:        int32(diag.DBRows),
			RemoteAttempted: diag.RemoteAttempted,
			RemoteRows:    int32(diag.RemoteRows),
			Status:        diag.Status,
			ErrorCode:     diag.ErrorCode,
			ErrorMessage:  diag.ErrorMessage,
			DiagnosticsJson: string(diag.DiagnosticsJSON),
			CreatedAt:     timestamppb.New(diag.CreatedAt),
		},
	}), nil
}

func (h *researchDatasetHandler) InvalidateDataset(
	ctx context.Context, req *connect.Request[proto.InvalidateDatasetRequest],
) (*connect.Response[proto.InvalidateDatasetResponse], error) {
	userID := mustUserID(ctx)
	dsID, _ := uuid.Parse(req.Msg.DatasetId)
	ds, err := h.svc.Invalidate(ctx, userID, dsID, req.Msg.Reason)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&proto.InvalidateDatasetResponse{Dataset: ds}), nil
}

// NewResearchDatasetHandler exports the handler for server wiring.
type ResearchDatasetHandler = researchDatasetHandler

// NewResearchDatasetHandler creates a handler for server wiring.
func NewResearchDatasetHandler(svc researchsvc.DatasetBuilder) *researchDatasetHandler {
	return &researchDatasetHandler{svc: svc}
}
