package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/google/uuid"

	repo "anttrader/internal/research/repository"
)

// FeatureSetService manages feature set lifecycle.
type FeatureSetService interface {
	Create(ctx context.Context, userID uuid.UUID, name string, factorIDs []string, description string) (string, error)
	List(ctx context.Context, userID uuid.UUID) ([]*repo.ResearchFeatureSet, error)
	Get(ctx context.Context, id uuid.UUID) (*repo.ResearchFeatureSet, error)
	Update(ctx context.Context, id uuid.UUID, name, desc *string, factorIDs []string) error
	Approve(ctx context.Context, id uuid.UUID) error
	Deprecate(ctx context.Context, id uuid.UUID) error
}

type featureSetService struct {
	repo *repo.ResearchFeatureSetRepository
}

// NewFeatureSetService constructs a FeatureSetService.
func NewFeatureSetService(repo *repo.ResearchFeatureSetRepository) FeatureSetService {
	return &featureSetService{repo: repo}
}

func (s *featureSetService) Create(ctx context.Context, userID uuid.UUID, name string, factorIDs []string, description string) (string, error) {
	if name == "" {
		return "", errors.New("name is required")
	}
	if len(factorIDs) == 0 {
		return "", errors.New("at least one factor_id is required")
	}

	factorIDsJSON, _ := json.Marshal(factorIDs)
	_ = factorIDsJSON

	fs := &repo.ResearchFeatureSet{
		ID:          uuid.New(),
		Name:        name,
		FactorIDs:   factorIDs,
		Description: description,
		Status:      "DRAFT",
		OwnerID:     userID,
	}
	id, err := s.repo.Create(ctx, fs)
	if err != nil {
		return "", fmt.Errorf("create feature set: %w", err)
	}
	return id.String(), nil
}

func (s *featureSetService) List(ctx context.Context, userID uuid.UUID) ([]*repo.ResearchFeatureSet, error) {
	return s.repo.List(ctx, userID, 0, 0)
}

func (s *featureSetService) Get(ctx context.Context, id uuid.UUID) (*repo.ResearchFeatureSet, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *featureSetService) Update(ctx context.Context, id uuid.UUID, name, desc *string, factorIDs []string) error {
	fs, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("feature set not found: %w", err)
	}
	if name != nil {
		fs.Name = *name
	}
	if desc != nil {
		fs.Description = *desc
	}
	if factorIDs != nil {
		fs.FactorIDs = factorIDs
	}
	return s.repo.Update(ctx, fs)
}

func (s *featureSetService) Approve(ctx context.Context, id uuid.UUID) error {
	fs, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("feature set not found: %w", err)
	}
	fs.Status = "APPROVED"
	return s.repo.Update(ctx, fs)
}

func (s *featureSetService) Deprecate(ctx context.Context, id uuid.UUID) error {
	fs, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("feature set not found: %w", err)
	}
	fs.Status = "DEPRECATED"
	return s.repo.Update(ctx, fs)
}
