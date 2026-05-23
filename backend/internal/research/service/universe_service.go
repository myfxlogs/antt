package research

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"

	proto "anttrader/gen/proto"
	repo "anttrader/internal/research/repository"
)

// ── Interface ──

type UniverseService interface {
	Create(ctx context.Context, userID uuid.UUID, name string, spec *proto.UniverseSpec) (*proto.ResearchUniverse, error)
	Update(ctx context.Context, userID, universeID uuid.UUID, name *string, spec *proto.UniverseSpec) (*proto.ResearchUniverse, error)
	Delete(ctx context.Context, userID, universeID uuid.UUID) error
	List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*proto.ResearchUniverse, error)
	Get(ctx context.Context, userID, universeID uuid.UUID) (*proto.ResearchUniverse, error)
	Resolve(ctx context.Context, userID, universeID uuid.UUID) ([]string, error)
}

// ── Implementation ──

type universeService struct{ repo *repo.ResearchUniverseRepository }

func NewUniverseService(repo *repo.ResearchUniverseRepository) UniverseService {
	return &universeService{repo: repo}
}

// ── Internal helpers ──

type universeSpecInternal struct {
	Mode      string   `json:"mode"`
	Symbols   []string `json:"symbols"`
	Rule      string   `json:"rule"`
	AccountId string   `json:"accountId,omitempty"`
}

func (s *universeService) requireOwner(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*repo.ResearchUniverse, error) {
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("universe not found: %w", err)
	}
	if u.OwnerID != userID {
		return nil, errors.New("unauthorized")
	}
	return u, nil
}

func buildRepoUniverse(userID uuid.UUID, name string, spec *proto.UniverseSpec) (*repo.ResearchUniverse, error) {
	accountID := uuid.Nil
	if sid := spec.GetAccountId(); sid != "" {
		uid, err := uuid.Parse(sid)
		if err != nil {
			return nil, fmt.Errorf("invalid account_id: %w", err)
		}
		accountID = uid
	}
	specJSON, _ := json.Marshal(universeSpecInternal{
		Mode:      spec.GetMode(),
		Symbols:   spec.GetSymbols(),
		Rule:      spec.GetRule(),
		AccountId: spec.GetAccountId(),
	})
	return &repo.ResearchUniverse{
		Name:      name,
		OwnerID:   userID,
		AccountID: accountID,
		Spec:      specJSON,
	}, nil
}

func applySpecToRepo(u *repo.ResearchUniverse, spec *proto.UniverseSpec) error {
	accountID := uuid.Nil
	if sid := spec.GetAccountId(); sid != "" {
		uid, err := uuid.Parse(sid)
		if err != nil {
			return fmt.Errorf("invalid account_id: %w", err)
		}
		accountID = uid
	}
	specJSON, _ := json.Marshal(universeSpecInternal{
		Mode:      spec.GetMode(),
		Symbols:   spec.GetSymbols(),
		Rule:      spec.GetRule(),
		AccountId: spec.GetAccountId(),
	})
	u.AccountID = accountID
	u.Spec = specJSON
	return nil
}

func repoUniverseToProto(u *repo.ResearchUniverse) *proto.ResearchUniverse {
	if u == nil {
		return nil
	}
	var internal universeSpecInternal
	json.Unmarshal(u.Spec, &internal)
	return &proto.ResearchUniverse{
		Id:      u.ID.String(),
		Name:    u.Name,
		OwnerId: u.OwnerID.String(),
		Spec: &proto.UniverseSpec{
			Mode:      internal.Mode,
			Symbols:   internal.Symbols,
			Rule:      internal.Rule,
			AccountId: u.AccountID.String(),
		},
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

// ── CRUD ──

func (s *universeService) Create(ctx context.Context, userID uuid.UUID, name string, spec *proto.UniverseSpec) (*proto.ResearchUniverse, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if spec == nil {
		return nil, errors.New("spec is required")
	}
	if existing, _ := s.repo.GetByName(ctx, userID, name); existing != nil {
		return nil, fmt.Errorf("universe with name %q already exists", name)
	}
	ru, err := buildRepoUniverse(userID, name, spec)
	if err != nil {
		return nil, err
	}
	ru.ID = uuid.New()
	if _, err := s.repo.Create(ctx, ru); err != nil {
		return nil, fmt.Errorf("create universe: %w", err)
	}
	ru.UpdatedAt = time.Now()
	return repoUniverseToProto(ru), nil
}

func (s *universeService) Update(ctx context.Context, userID, universeID uuid.UUID, name *string, spec *proto.UniverseSpec) (*proto.ResearchUniverse, error) {
	existing, err := s.requireOwner(ctx, universeID, userID)
	if err != nil {
		return nil, err
	}
	if name != nil {
		existing.Name = *name
	}
	if spec != nil {
		if err := applySpecToRepo(existing, spec); err != nil {
			return nil, err
		}
	}
	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, fmt.Errorf("update universe: %w", err)
	}
	existing.UpdatedAt = time.Now()
	return repoUniverseToProto(existing), nil
}

func (s *universeService) Delete(ctx context.Context, userID, universeID uuid.UUID) error {
	if _, err := s.requireOwner(ctx, universeID, userID); err != nil {
		return err
	}
	return s.repo.Delete(ctx, universeID)
}

func (s *universeService) List(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*proto.ResearchUniverse, error) {
	universes, err := s.repo.List(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list universes: %w", err)
	}
	out := make([]*proto.ResearchUniverse, len(universes))
	for i, u := range universes {
		out[i] = repoUniverseToProto(u)
	}
	return out, nil
}

func (s *universeService) Get(ctx context.Context, userID, universeID uuid.UUID) (*proto.ResearchUniverse, error) {
	u, err := s.requireOwner(ctx, universeID, userID)
	if err != nil {
		return nil, err
	}
	return repoUniverseToProto(u), nil
}

func (s *universeService) Resolve(ctx context.Context, userID, universeID uuid.UUID) ([]string, error) {
	u, err := s.requireOwner(ctx, universeID, userID)
	if err != nil {
		return nil, err
	}
	var internal universeSpecInternal
	if err := json.Unmarshal(u.Spec, &internal); err != nil {
		return nil, fmt.Errorf("universe spec parse: %w", err)
	}
	return internal.Symbols, nil
}
