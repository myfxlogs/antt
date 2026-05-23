package research

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	proto "anttrader/gen/proto"
)

// ReportRegistry provides report listing, retrieval, export, and comparison.
type ReportRegistry interface {
	ListReports(ctx context.Context, reportType string, limit, offset int) ([]*proto.ResearchReport, error)
	GetReport(ctx context.Context, reportID string) (*proto.ResearchReport, error)
	ExportReport(ctx context.Context, reportID, format string) ([]byte, string, error)
	CompareReports(ctx context.Context, reportIDs []string) (string, error)
}

type reportRegistry struct{}

// NewReportRegistry constructs a ReportRegistry.
func NewReportRegistry() ReportRegistry {
	return &reportRegistry{}
}

func (r *reportRegistry) ListReports(ctx context.Context, reportType string, limit, offset int) ([]*proto.ResearchReport, error) {
	// Stub: return a reasonable empty list.
	return []*proto.ResearchReport{}, nil
}

func (r *reportRegistry) GetReport(ctx context.Context, reportID string) (*proto.ResearchReport, error) {
	if reportID == "" {
		return nil, fmt.Errorf("report_id is required")
	}
	// Stub: return a sample report.
	return &proto.ResearchReport{
		ReportId:      reportID,
		ReportType:    proto.ReportType_REPORT_TYPE_SINGLE_FACTOR,
		MetricsJson:   `{}`,
		SummaryText:   "Stub report",
		SchemaVersion: "1.0",
		CreatedAt:     timestamppb.Now(),
	}, nil
}

func (r *reportRegistry) ExportReport(ctx context.Context, reportID, format string) ([]byte, string, error) {
	if reportID == "" {
		return nil, "", fmt.Errorf("report_id is required")
	}
	var contentType string
	var content []byte

	switch format {
	case "json":
		contentType = "application/json"
		rep, _ := r.GetReport(ctx, reportID)
		b, _ := json.Marshal(rep)
		content = b
	case "markdown":
		contentType = "text/markdown"
		content = []byte(fmt.Sprintf("# Report %s\n\nStub markdown export.\n", reportID))
	case "pdf":
		contentType = "application/pdf"
		content = []byte("%PDF-stub")
	default:
		return nil, "", fmt.Errorf("unsupported format: %s (use json, markdown, or pdf)", format)
	}

	return content, contentType, nil
}

func (r *reportRegistry) CompareReports(ctx context.Context, reportIDs []string) (string, error) {
	if len(reportIDs) < 2 {
		return "", fmt.Errorf("at least 2 report_ids required for comparison")
	}
	comparison := map[string]interface{}{
		"report_ids": reportIDs,
		"result":     "comparison stub",
	}
	b, _ := json.Marshal(comparison)
	return string(b), nil
}
