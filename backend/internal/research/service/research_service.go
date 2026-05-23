package research

import (
	"context"

	"github.com/google/uuid"

	proto "anttrader/gen/proto"
)

// ResearchService is the aggregate research facade per document 06 §3.1.
// It composes sub-service interfaces and delegates all calls.
type ResearchService interface {
	// Dataset
	BuildDataset(ctx context.Context, userID uuid.UUID, req *proto.BuildDatasetRequest) (*proto.ResearchDataset, error)
	GetDataset(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*proto.ResearchDataset, error)

	// Factor
	ListFactors(ctx context.Context, kind proto.FactorKind, status proto.FactorStatus, source, category string, limit, offset int) ([]*proto.ResearchFactor, error)
	RunSingleFactorTest(ctx context.Context, userID uuid.UUID, req *proto.RunSingleFactorTestRequest) (string, error)
	ApproveFactor(ctx context.Context, factorID string) error

	// Model
	TrainModel(ctx context.Context, userID uuid.UUID, req *proto.TrainModelRequest) (string, error)

	// Robustness
	RunRobustness(ctx context.Context, userID uuid.UUID, req *proto.RunRobustnessRequest) (string, error)

	// Report
	GetReport(ctx context.Context, reportID string) (*proto.ResearchReport, error)
}

type researchService struct {
	datasetBuilder DatasetBuilder
	factorRegistry FactorRegistry
	modelRegistry  ModelRegistry
	robustnessSvc  RobustnessService
}

// NewResearchService constructs the ResearchService facade.
func NewResearchService(db DatasetBuilder, fr FactorRegistry, mr ModelRegistry, rs RobustnessService) ResearchService {
	return &researchService{
		datasetBuilder: db,
		factorRegistry: fr,
		modelRegistry:  mr,
		robustnessSvc:  rs,
	}
}

// ── Dataset ──

func (s *researchService) BuildDataset(ctx context.Context, userID uuid.UUID, req *proto.BuildDatasetRequest) (*proto.ResearchDataset, error) {
	return s.datasetBuilder.Build(ctx, userID, req)
}

func (s *researchService) GetDataset(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*proto.ResearchDataset, error) {
	return s.datasetBuilder.Get(ctx, userID, id)
}

// ── Factor ──

func (s *researchService) ListFactors(ctx context.Context, kind proto.FactorKind, status proto.FactorStatus, source, category string, limit, offset int) ([]*proto.ResearchFactor, error) {
	return s.factorRegistry.ListFactors(ctx, kind, status, source, category, limit, offset)
}

func (s *researchService) RunSingleFactorTest(ctx context.Context, userID uuid.UUID, req *proto.RunSingleFactorTestRequest) (string, error) {
	return s.factorRegistry.RunSingleFactorTest(ctx, userID, req)
}

func (s *researchService) ApproveFactor(ctx context.Context, factorID string) error {
	return s.factorRegistry.ApproveFactor(ctx, factorID)
}

// ── Model ──

func (s *researchService) TrainModel(ctx context.Context, userID uuid.UUID, req *proto.TrainModelRequest) (string, error) {
	return s.modelRegistry.TrainModel(ctx, userID, req)
}

// ── Robustness ──

func (s *researchService) RunRobustness(ctx context.Context, userID uuid.UUID, req *proto.RunRobustnessRequest) (string, error) {
	return s.robustnessSvc.RunRobustness(ctx, userID, req)
}

// ── Report ──

func (s *researchService) GetReport(ctx context.Context, reportID string) (*proto.ResearchReport, error) {
	// Stub: return a ResearchReport; ReportRegistry is the dedicated handler for reports.
	return &proto.ResearchReport{
		ReportId:      reportID,
		ReportType:    proto.ReportType_REPORT_TYPE_UNSPECIFIED,
		MetricsJson:   `{}`,
		SchemaVersion: "1.0",
	}, nil
}
