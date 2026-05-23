package connect

import (
	"context"

	"connectrpc.com/connect"

	proto "anttrader/gen/proto"
)

// researchReportHandler implements ResearchReportServiceHandler.
// The ReportService interface follows the pattern of other research services.
type researchReportHandler struct{}

func (h *researchReportHandler) ListReports(
	ctx context.Context, req *connect.Request[proto.ListReportsRequest],
) (*connect.Response[proto.ListReportsResponse], error) {
	return connect.NewResponse(&proto.ListReportsResponse{}), nil
}

func (h *researchReportHandler) GetReport(
	ctx context.Context, req *connect.Request[proto.GetResearchReportRequest],
) (*connect.Response[proto.GetResearchReportResponse], error) {
	return connect.NewResponse(&proto.GetResearchReportResponse{}), nil
}

func (h *researchReportHandler) ExportReport(
	ctx context.Context, req *connect.Request[proto.ExportReportRequest],
) (*connect.Response[proto.ExportReportResponse], error) {
	return connect.NewResponse(&proto.ExportReportResponse{
		Content:     []byte(`{"report": "placeholder"}`),
		ContentType: "application/json",
	}), nil
}

func (h *researchReportHandler) CompareReports(
	ctx context.Context, req *connect.Request[proto.CompareReportsRequest],
) (*connect.Response[proto.CompareReportsResponse], error) {
	return connect.NewResponse(&proto.CompareReportsResponse{
		ComparisonJson: `{"compared": []}`,
	}), nil
}

// ResearchReportHandler exports the handler for server wiring.
type ResearchReportHandler = researchReportHandler

// NewResearchReportHandler creates a handler for server wiring.
func NewResearchReportHandler() *researchReportHandler {
	return &researchReportHandler{}
}
