package research

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	proto "anttrader/gen/proto"
	repo "anttrader/internal/research/repository"
)

// SymbolLister provides distinct symbol names for an account.
type SymbolLister interface {
	GetDistinctSymbols(ctx context.Context) ([]string, error)
}

// AccountRecord is a lightweight account record for ownership checks.
type AccountRecord struct {
	ID            uuid.UUID
	UserID        uuid.UUID
	Broker        string
	AccountNumber string
	IsDisabled    bool
	IsConnected   bool
}

// AccountRepo provides account data. Defined here to avoid circular imports.
type AccountRepo interface {
	GetByID(ctx context.Context, id uuid.UUID) (*AccountRecord, error)
	ListByUser(ctx context.Context, userID uuid.UUID) ([]*AccountRecord, error)
}

// DatasetBuilder builds and manages immutable research datasets.
type DatasetBuilder interface {
	Build(ctx context.Context, userID uuid.UUID, req *proto.BuildDatasetRequest) (*proto.ResearchDataset, error)
	BuildStream(ctx context.Context, userID uuid.UUID, req *proto.BuildDatasetRequest, send func(*proto.BuildProgress)) (*proto.ResearchDataset, error)
	Get(ctx context.Context, userID, datasetID uuid.UUID) (*proto.ResearchDataset, error)
	List(ctx context.Context, userID uuid.UUID, kind proto.DatasetKind, hypothesisID string, limit, offset int) ([]*proto.ResearchDataset, error)
	Invalidate(ctx context.Context, userID, datasetID uuid.UUID, reason string) (*proto.ResearchDataset, error)
	ListAccounts(ctx context.Context, userID uuid.UUID) ([]*proto.AccountSummary, error)
	ListSymbols(ctx context.Context, userID, accountID uuid.UUID) ([]string, error)
	ExportBars(ctx context.Context, datasetID uuid.UUID) ([]*repo.ResearchDatasetBar, error)
	GetBuildDiagnostics(ctx context.Context, userID, datasetID uuid.UUID) (*repo.BuildDiagnostics, error)
	Delete(ctx context.Context, userID, datasetID uuid.UUID) error
}

type datasetBuilder struct {
	datasetRepo  *repo.ResearchDatasetRepository
	universeRepo *repo.ResearchUniverseRepository
	diagRepo     *repo.BuildDiagnosticsRepository
	marketData   MarketDataService
	symbolLister SymbolLister
	accountRepo  AccountRepo
}

func NewDatasetBuilder(
	dr *repo.ResearchDatasetRepository,
	ur *repo.ResearchUniverseRepository,
	dgr *repo.BuildDiagnosticsRepository,
	mds MarketDataService,
	sl SymbolLister,
	ar AccountRepo,
) DatasetBuilder {
	return &datasetBuilder{datasetRepo: dr, universeRepo: ur, diagRepo: dgr, marketData: mds, symbolLister: sl, accountRepo: ar}
}

func (s *datasetBuilder) Build(ctx context.Context, userID uuid.UUID, req *proto.BuildDatasetRequest) (*proto.ResearchDataset, error) {
	return s.build(ctx, userID, req, nil)
}

func (s *datasetBuilder) BuildStream(ctx context.Context, userID uuid.UUID, req *proto.BuildDatasetRequest, send func(*proto.BuildProgress)) (*proto.ResearchDataset, error) {
	return s.build(ctx, userID, req, send)
}

func (s *datasetBuilder) build(ctx context.Context, userID uuid.UUID, req *proto.BuildDatasetRequest, send func(*proto.BuildProgress)) (*proto.ResearchDataset, error) {
	emit := func(step, totalSteps int32, label string, current, subTotal int32, detail string) {
		if send != nil {
			send(&proto.BuildProgress{
				Step: step, TotalSteps: totalSteps,
				Label: label, Current: current, SubTotal: subTotal, Detail: detail,
			})
		}
	}
	const totalSteps int32 = 7
	if req.GetAccountId() == "" {
		return nil, errors.New("account_id is required")
	}
	acct, err := s.authorizeAccount(ctx, userID, req.GetAccountId())
	if err != nil {
		return nil, err
	}
	accountID, _ := uuid.Parse(req.GetAccountId())
	_ = acct // ownership verified by authorizeAccount

	symbols, err := s.resolveSymbols(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("resolve symbols: %w", err)
	}
	if len(symbols) == 0 {
		return nil, errors.New("no symbols resolved for dataset")
	}
	emit(1, totalSteps, "resolve_symbols", int32(len(symbols)), int32(len(symbols)), fmt.Sprintf("resolved %d symbols", len(symbols)))

	tf, from, to, minB, err := validateBuildDatasetRange(req)
	if err != nil {
		return nil, err
	}
	emit(2, totalSteps, "validate_range", 1, 1, fmt.Sprintf("timeframe=%s from=%s to=%s", tf, from.Format("2006-01-02"), to.Format("2006-01-02")))

	var allBars []*KlineBar
	var warns []string
	for i, sym := range symbols {
		emit(3, totalSteps, "fetch_klines", int32(i+1), int32(len(symbols)), fmt.Sprintf("fetching klines for %s (%d/%d)", sym, i+1, len(symbols)))
		freq := &KlineFetchRequest{
			UserID: userID, AccountID: accountID, Symbol: sym, Timeframe: tf,
			From: from, To: to, MinBars: minB, Purpose: KlineFetchPurposeDatasetBuild,
		}
		res, ke := s.marketData.FetchKlines(ctx, freq)
		if ke != nil {
			warns = append(warns, fmt.Sprintf("symbol %s: %v", sym, ke))
			continue
		}
		if res != nil {
			allBars = append(allBars, res.Bars...)
		}
	}

	// ── Normalize: sort, dedup, clip ──
	emit(4, totalSteps, "normalize", 1, 1, fmt.Sprintf("normalizing %d bars", len(allBars)))
	norm := NormalizeBars(allBars, from, to)
	if norm.DuplicateCount > 0 {
		warns = append(warns, fmt.Sprintf("normalizer: %d duplicate bars resolved", norm.DuplicateCount))
	}
	if norm.BeforeWindowCount > 0 {
		warns = append(warns, fmt.Sprintf("normalizer: %d bars before window clipped", norm.BeforeWindowCount))
	}
	if norm.AfterWindowCount > 0 {
		warns = append(warns, fmt.Sprintf("normalizer: %d bars after window clipped", norm.AfterWindowCount))
	}

	// ── Quality evaluation ──
	emit(5, totalSteps, "evaluate_quality", 1, 1, "evaluating data quality")
	quality := EvaluateQuality(norm.Bars, from, to, tf, minB)
	quality.DuplicateCount = norm.DuplicateCount
	quality.BeforeWindowCount = norm.BeforeWindowCount
	quality.AfterWindowCount = norm.AfterWindowCount

	total := quality.TotalBars
	if total == 0 {
		return nil, fmt.Errorf("no kline data found for any symbol in the selected time range: %v", warns)
	}
	if !quality.MinBarsSatisfied {
		warns = append(warns, fmt.Sprintf("min_bars not satisfied: %d < %d", total, minB))
	}

	psr := make(map[string]int32)
	for sym, cnt := range quality.PerSymbolBars {
		psr[sym] = int32(cnt)
	}
	psrJSON, _ := json.Marshal(psr)
	warnJSON, _ := json.Marshal(warns)

	// ── Hash only normalized bars ──
	h := sha256.New()
	var repoBars []*repo.ResearchDatasetBar
	for _, k := range norm.Bars {
		if k == nil {
			continue
		}
		fmt.Fprintf(h, "%s|%s|%d|%f|%f|%f|%f|%d",
			k.Symbol, k.Timeframe, k.OpenTime.Unix(), k.Open, k.High, k.Low, k.Close, k.Volume)
		repoBars = append(repoBars, &repo.ResearchDatasetBar{
			Symbol: k.Symbol, Timeframe: k.Timeframe,
			OpenTime: k.OpenTime, CloseTime: k.CloseTime,
			OpenPrice: k.Open, HighPrice: k.High, LowPrice: k.Low, ClosePrice: k.Close,
			TickVolume: int64(k.Volume),
		})
	}
	stfs := req.GetSecondaryTfs()
	if stfs == nil {
		stfs = []string{}
	}
	ds := &repo.ResearchDataset{
		ID: uuid.New(), UserID: userID, Kind: protoDatasetKindToString(req.GetKind()),
		AccountID: accountID, Symbols: symbols, Timeframe: tf,
		SecondaryTFs: stfs, RangeFrom: from, RangeTo: to,
		RowCount: total, PerSymbolRows: psrJSON, SHA256: fmt.Sprintf("%x", h.Sum(nil)),
		DataQuality:    quality.ToJSON(),
		CostProfile:    json.RawMessage("{}"),
		CanonicalClock: "utc",
		Warnings:       warnJSON, BuiltAt: time.Now(),
	}
	if req.UniverseId != nil {
		uid, _ := uuid.Parse(*req.UniverseId)
		ds.UniverseID = &uid
	}
	if req.HypothesisId != nil {
		ds.HypothesisID = req.HypothesisId
	}
	emit(6, totalSteps, "create_dataset", 1, 1, fmt.Sprintf("creating dataset record, %d bars", total))
	if _, err := s.datasetRepo.Create(ctx, ds); err != nil {
		return nil, fmt.Errorf("dataset create: %w", err)
	}

	// ── Save build diagnostics ──
	s.saveBuildDiagnostics(ctx, userID, accountID, ds, symbols, tf, from, to, quality)

	// Freeze bars into immutable snapshot
	for i := range repoBars {
		repoBars[i].DatasetID = ds.ID
	}
	emit(7, totalSteps, "save_bars", 1, 1, fmt.Sprintf("saving %d bar snapshots", len(repoBars)))
	if len(repoBars) > 0 {
		if err := s.datasetRepo.BatchInsertBars(ctx, repoBars); err != nil {
			return nil, fmt.Errorf("bar snapshot insert: %w", err)
		}
	}
	return repoDatasetToProto(ds), nil
}

// ── saveBuildDiagnostics persists per-symbol fetch diagnostics ──
func (s *datasetBuilder) saveBuildDiagnostics(ctx context.Context, userID, accountID uuid.UUID, ds *repo.ResearchDataset, symbols []string, tf string, from, to time.Time, quality *DataQuality) {
	if s.diagRepo == nil {
		return
	}
	status := "ok"
	if !quality.MinBarsSatisfied {
		status = "partial"
	}
	srcPath := firstKey(quality.SourceDistribution)
	diagRec := &repo.BuildDiagnostics{
		UserID:          userID,
		AccountID:       accountID,
		DatasetID:       ds.ID,
		Symbol:          strings.Join(symbols, ","),
		Timeframe:       tf,
		RequestedFrom:   from,
		RequestedTo:     to,
		SourcePath:      srcPath,
		DBRows:          quality.SourceDistribution["db"],
		RemoteAttempted: quality.SourceDistribution["mt_gateway"] > 0,
		RemoteRows:      quality.SourceDistribution["mt_gateway"],
		Status:          status,
		DiagnosticsJSON: quality.ToJSON(),
	}
	if err := s.diagRepo.Create(ctx, diagRec); err == nil {
		ds.BuildDiagnosticsID = &diagRec.ID
		_ = s.datasetRepo.UpdateDiagnosticsID(ctx, ds.ID, diagRec.ID)
	}
}

func firstKey(m map[string]int) string {
	for k := range m {
		return k
	}
	return ""
}

// ── Auth helpers ──

func (s *datasetBuilder) authorizeDataset(ctx context.Context, userID, datasetID uuid.UUID) (*repo.ResearchDataset, error) {
	ds, err := s.datasetRepo.GetByID(ctx, datasetID)
	if err != nil {
		return nil, fmt.Errorf("dataset not found: %w", err)
	}
	if ds.UserID != userID {
		return nil, errors.New("unauthorized")
	}
	return ds, nil
}

func (s *datasetBuilder) authorizeAccount(ctx context.Context, userID uuid.UUID, accountID string) (*AccountRecord, error) {
	aid, err := uuid.Parse(accountID)
	if err != nil {
		return nil, fmt.Errorf("invalid account_id: %w", err)
	}
	acct, err := s.accountRepo.GetByID(ctx, aid)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	if acct.UserID != userID {
		return nil, errors.New("unauthorized: account does not belong to user")
	}
	return acct, nil
}

func (s *datasetBuilder) Get(ctx context.Context, userID, datasetID uuid.UUID) (*proto.ResearchDataset, error) {
	ds, err := s.authorizeDataset(ctx, userID, datasetID)
	if err != nil {
		return nil, err
	}
	return repoDatasetToProto(ds), nil
}

func (s *datasetBuilder) List(ctx context.Context, userID uuid.UUID, kind proto.DatasetKind, hypothesisID string, limit, offset int) ([]*proto.ResearchDataset, error) {
	var ks *string
	if kind != proto.DatasetKind_DATASET_KIND_UNSPECIFIED {
		v := protoDatasetKindToString(kind)
		ks = &v
	}
	var hid *string
	if hypothesisID != "" {
		hid = &hypothesisID
	}
	datasets, err := s.datasetRepo.List(ctx, userID, ks, hid, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list datasets: %w", err)
	}
	out := make([]*proto.ResearchDataset, 0, len(datasets))
	for _, d := range datasets {
		out = append(out, repoDatasetToProto(d))
	}
	return out, nil
}

func (s *datasetBuilder) Invalidate(ctx context.Context, userID, datasetID uuid.UUID, reason string) (*proto.ResearchDataset, error) {
	if _, err := s.authorizeDataset(ctx, userID, datasetID); err != nil {
		return nil, err
	}
	if err := s.datasetRepo.Invalidate(ctx, datasetID, reason); err != nil {
		return nil, fmt.Errorf("invalidate dataset: %w", err)
	}
	ds, _ := s.datasetRepo.GetByID(ctx, datasetID)
	return repoDatasetToProto(ds), nil
}

func (s *datasetBuilder) Delete(ctx context.Context, userID, datasetID uuid.UUID) error {
	if _, err := s.authorizeDataset(ctx, userID, datasetID); err != nil {
		return err
	}
	return s.datasetRepo.Delete(ctx, datasetID)
}

func (s *datasetBuilder) ExportBars(ctx context.Context, datasetID uuid.UUID) ([]*repo.ResearchDatasetBar, error) {
	return s.datasetRepo.ListBars(ctx, datasetID, 0)
}

func (s *datasetBuilder) GetBuildDiagnostics(ctx context.Context, userID, datasetID uuid.UUID) (*repo.BuildDiagnostics, error) {
	if _, err := s.authorizeDataset(ctx, userID, datasetID); err != nil {
		return nil, err
	}
	if s.diagRepo == nil {
		return nil, errors.New("diagnostics not available")
	}
	return s.diagRepo.GetByDatasetID(ctx, datasetID)
}

func (s *datasetBuilder) ListAccounts(ctx context.Context, userID uuid.UUID) ([]*proto.AccountSummary, error) {
	recs, err := s.accountRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	out := make([]*proto.AccountSummary, 0, len(recs))
	for _, r := range recs {
		out = append(out, &proto.AccountSummary{
			AccountId: r.ID.String(), Broker: r.Broker,
			AccountNumber: r.AccountNumber, IsDisabled: r.IsDisabled, IsConnected: r.IsConnected,
		})
	}
	return out, nil
}

func (s *datasetBuilder) ListSymbols(ctx context.Context, userID, accountID uuid.UUID) ([]string, error) {
	if _, err := s.authorizeAccount(ctx, userID, accountID.String()); err != nil {
		return nil, err
	}
	if s.symbolLister != nil {
		return s.symbolLister.GetDistinctSymbols(ctx)
	}
	return nil, nil
}

func (s *datasetBuilder) resolveSymbols(ctx context.Context, req *proto.BuildDatasetRequest) ([]string, error) {
	switch req.GetKind() {
	case proto.DatasetKind_DATASET_KIND_SINGLE:
		if req.GetSymbol() == "" {
			return nil, errors.New("symbol required for SINGLE dataset")
		}
		return []string{req.GetSymbol()}, nil
	case proto.DatasetKind_DATASET_KIND_PANEL:
		if len(req.GetSymbols()) == 0 {
			return nil, errors.New("symbols required for PANEL dataset")
		}
		return req.GetSymbols(), nil
	case proto.DatasetKind_DATASET_KIND_UNIVERSE:
		if req.UniverseId == nil || *req.UniverseId == "" {
			return nil, errors.New("universe_id required for UNIVERSE dataset")
		}
		uid, _ := uuid.Parse(*req.UniverseId)
		uni, err := s.universeRepo.GetByID(ctx, uid)
		if err != nil {
			return nil, fmt.Errorf("universe not found: %w", err)
		}
		var spec struct {
			Symbols []string `json:"symbols"`
		}
		if err := json.Unmarshal(uni.Spec, &spec); err != nil {
			return nil, fmt.Errorf("universe spec parse: %w", err)
		}
		return spec.Symbols, nil
	default:
		return nil, errors.New("unknown dataset kind")
	}
}

func validateBuildDatasetRange(req *proto.BuildDatasetRequest) (string, time.Time, time.Time, int, error) {
	tf := strings.TrimSpace(req.GetPrimaryTf())
	if tf == "" {
		return "", time.Time{}, time.Time{}, 0, errors.New("primary_tf is required")
	}
	if req.From == nil {
		return "", time.Time{}, time.Time{}, 0, errors.New("from is required")
	}
	if req.To == nil {
		return "", time.Time{}, time.Time{}, 0, errors.New("to is required")
	}
	if err := req.From.CheckValid(); err != nil {
		return "", time.Time{}, time.Time{}, 0, fmt.Errorf("invalid from: %w", err)
	}
	if err := req.To.CheckValid(); err != nil {
		return "", time.Time{}, time.Time{}, 0, fmt.Errorf("invalid to: %w", err)
	}
	from := req.From.AsTime().UTC()
	to := req.To.AsTime().UTC()
	if !from.Before(to) {
		return "", time.Time{}, time.Time{}, 0, errors.New("from must be before to")
	}
	minB := int(req.GetMinBars())
	if minB <= 0 {
		return "", time.Time{}, time.Time{}, 0, errors.New("min_bars must be greater than 0")
	}
	return tf, from, to, minB, nil
}

var kindToStr = map[proto.DatasetKind]string{
	proto.DatasetKind_DATASET_KIND_SINGLE:   "SINGLE",
	proto.DatasetKind_DATASET_KIND_PANEL:    "PANEL",
	proto.DatasetKind_DATASET_KIND_UNIVERSE: "UNIVERSE",
}
var strToKind = map[string]proto.DatasetKind{
	"SINGLE":   proto.DatasetKind_DATASET_KIND_SINGLE,
	"PANEL":    proto.DatasetKind_DATASET_KIND_PANEL,
	"UNIVERSE": proto.DatasetKind_DATASET_KIND_UNIVERSE,
}

func protoDatasetKindToString(k proto.DatasetKind) string {
	if v, ok := kindToStr[k]; ok {
		return v
	}
	return "UNSPECIFIED"
}

func stringToProtoDatasetKind(s string) proto.DatasetKind {
	if v, ok := strToKind[s]; ok {
		return v
	}
	return proto.DatasetKind_DATASET_KIND_UNSPECIFIED
}

func repoDatasetToProto(ds *repo.ResearchDataset) *proto.ResearchDataset {
	if ds == nil {
		return nil
	}
	p := &proto.ResearchDataset{
		Id: ds.ID.String(), UserId: ds.UserID.String(),
		Kind: stringToProtoDatasetKind(ds.Kind), AccountId: ds.AccountID.String(),
		Symbols: ds.Symbols, Timeframe: ds.Timeframe, SecondaryTfs: ds.SecondaryTFs,
		RowCount: int32(ds.RowCount), Sha256: ds.SHA256, CanonicalClock: ds.CanonicalClock,
	}
	if ds.UniverseID != nil {
		s := ds.UniverseID.String()
		p.UniverseId = &s
	}
	if ds.HypothesisID != nil {
		p.HypothesisId = ds.HypothesisID
	}
	if !ds.BuiltAt.IsZero() {
		p.BuiltAt = timestamppb.New(ds.BuiltAt)
	}
	if ds.InvalidatedAt != nil {
		p.InvalidatedAt = timestamppb.New(*ds.InvalidatedAt)
		if ds.InvalidatedReason != nil {
			p.InvalidatedReason = ds.InvalidatedReason
		}
	}
	if len(ds.Warnings) > 0 {
		var w []string
		if json.Unmarshal(ds.Warnings, &w) == nil {
			p.Warnings = w
		}
	}
	return p
}
