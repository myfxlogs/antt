package research

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
)

// ── Domain types ──

// ProjectMember represents a user with a role inside a ResearchProject.
type ProjectMember struct {
	UserID string
	Role   string
}

// ResearchProject is a collaborative research project.
type ResearchProject struct {
	ID          string
	Name        string
	Description string
	OwnerID     string
	Members     []ProjectMember
}

// ── Interface ──

// ProjectService manages collaborative research projects.
type ProjectService interface {
	Create(ctx context.Context, userID uuid.UUID, name, description string) (string, error)
	Get(ctx context.Context, projectID string) (*ResearchProject, error)
	List(ctx context.Context, userID uuid.UUID) ([]*ResearchProject, error)
	AddMember(ctx context.Context, projectID string, userID uuid.UUID, role string) error
}

// ── Implementation ──

type projectService struct {
	mu       sync.RWMutex
	projects map[string]*ResearchProject
}

// NewProjectService constructs a ProjectService with an in-memory store.
func NewProjectService() ProjectService {
	return &projectService{
		projects: make(map[string]*ResearchProject),
	}
}

// ── Create ──

func (s *projectService) Create(ctx context.Context, userID uuid.UUID, name, description string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("name is required")
	}

	projectID := "proj_" + uuid.New().String()[:8]
	ownerIDStr := userID.String()

	project := &ResearchProject{
		ID:          projectID,
		Name:        name,
		Description: description,
		OwnerID:     ownerIDStr,
		Members: []ProjectMember{
			{UserID: ownerIDStr, Role: "owner"},
		},
	}

	s.mu.Lock()
	s.projects[projectID] = project
	s.mu.Unlock()

	return projectID, nil
}

// ── Get ──

func (s *projectService) Get(ctx context.Context, projectID string) (*ResearchProject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	project, ok := s.projects[projectID]
	if !ok {
		return nil, fmt.Errorf("project %s not found", projectID)
	}

	// Return a copy.
	cp := *project
	cp.Members = make([]ProjectMember, len(project.Members))
	copy(cp.Members, project.Members)
	return &cp, nil
}

// ── List ──

func (s *projectService) List(ctx context.Context, userID uuid.UUID) ([]*ResearchProject, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	userIDStr := userID.String()
	result := make([]*ResearchProject, 0)

	for _, p := range s.projects {
		// Check if the user is a member.
		for _, m := range p.Members {
			if m.UserID == userIDStr {
				cp := *p
				cp.Members = make([]ProjectMember, len(p.Members))
				copy(cp.Members, p.Members)
				result = append(result, &cp)
				break
			}
		}
	}

	return result, nil
}

// ── AddMember ──

func (s *projectService) AddMember(ctx context.Context, projectID string, userID uuid.UUID, role string) error {
	if role == "" {
		role = "member"
	}

	userIDStr := userID.String()

	s.mu.Lock()
	defer s.mu.Unlock()

	project, ok := s.projects[projectID]
	if !ok {
		return fmt.Errorf("project %s not found", projectID)
	}

	// Check if already a member.
	for _, m := range project.Members {
		if m.UserID == userIDStr {
			return fmt.Errorf("user %s is already a member of project %s", userIDStr, projectID)
		}
	}

	project.Members = append(project.Members, ProjectMember{
		UserID: userIDStr,
		Role:   role,
	})

	return nil
}
