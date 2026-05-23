package connect

import (
	"encoding/json"

	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	v1 "anttrader/gen/proto"
	"anttrader/internal/repository"
)

func marketRegimeToProto(row *repository.MarketRegime) *v1.MarketRegime {
	if row == nil {
		return nil
	}
	features := &structpb.Struct{}
	_ = json.Unmarshal(row.Features, features)
	out := &v1.MarketRegime{
		Id:               row.ID.String(),
		AccountId:        row.AccountID.String(),
		Symbol:           row.Symbol,
		Timeframe:        row.Timeframe,
		Regime:           row.Regime,
		Confidence:       row.Confidence,
		Features:         features,
		StrategyFamilies: []string(row.StrategyFamilies),
		ModelVersion:     row.ModelVersion,
		InferenceSource:  row.InferenceSource,
		CreatedAt:        timestamppb.New(row.CreatedAt.UTC()),
	}
	if row.ModelID != nil {
		out.ModelId = row.ModelID.String()
	}
	if row.FromTime != nil {
		out.From = timestamppb.New(row.FromTime.UTC())
	}
	if row.ToTime != nil {
		out.To = timestamppb.New(row.ToTime.UTC())
	}
	out.Segments = []*v1.MarketRegimeSegment{{From: out.From, To: out.To, Regime: row.Regime, Confidence: row.Confidence}}
	return out
}

func marketRegimeModelToProto(row *repository.MarketRegimeModel) *v1.MarketRegimeModel {
	if row == nil {
		return nil
	}
	configJSON := &structpb.Struct{}
	_ = json.Unmarshal(row.ConfigJSON, configJSON)
	featureSchema := &structpb.Struct{}
	_ = json.Unmarshal(row.FeatureSchemaJSON, featureSchema)
	labelSchema := &structpb.Struct{}
	_ = json.Unmarshal(row.LabelSchemaJSON, labelSchema)
	metrics := &structpb.Struct{}
	_ = json.Unmarshal(row.MetricsJSON, metrics)

	out := &v1.MarketRegimeModel{
		Id:                row.ID.String(),
		Name:              row.Name,
		Version:           row.Version,
		ModelType:         row.ModelType,
		Status:            row.Status,
		ConfigJson:        configJSON,
		FeatureSchemaJson: featureSchema,
		LabelSchemaJson:   labelSchema,
		MetricsJson:       metrics,
		Description:       row.Description,
		ArtifactUri:       row.ArtifactURI,
		CreatedAt:         timestamppb.New(row.CreatedAt.UTC()),
		UpdatedAt:         timestamppb.New(row.UpdatedAt.UTC()),
	}
	if row.UserID != nil {
		out.UserId = row.UserID.String()
	}
	if row.CreatedBy != nil {
		out.CreatedBy = row.CreatedBy.String()
	}
	if row.ActivatedAt != nil {
		out.ActivatedAt = timestamppb.New(row.ActivatedAt.UTC())
	}
	return out
}
