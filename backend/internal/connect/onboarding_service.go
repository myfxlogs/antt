package connect

import (
	"context"
	"errors"

	"connectrpc.com/connect"

	v1 "anttrader/gen/proto"
	"anttrader/internal/repository"
)

type OnboardingService struct {
	repo *repository.OnboardingRepository
}

func NewOnboardingService(repo *repository.OnboardingRepository) *OnboardingService {
	return &OnboardingService{repo: repo}
}

func (s *OnboardingService) GetOnboardingProgress(ctx context.Context, req *connect.Request[v1.GetOnboardingProgressRequest]) (*connect.Response[v1.GetOnboardingProgressResponse], error) {
	_ = req
	if s == nil || s.repo == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("onboarding service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	keys, err := s.repo.ListDismissedTaskKeys(ctx, userID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&v1.GetOnboardingProgressResponse{DismissedTaskKeys: keys}), nil
}

func (s *OnboardingService) DismissOnboardingTask(ctx context.Context, req *connect.Request[v1.DismissOnboardingTaskRequest]) (*connect.Response[v1.DismissOnboardingTaskResponse], error) {
	if s == nil || s.repo == nil {
		return nil, connect.NewError(connect.CodeUnavailable, errors.New("onboarding service not available"))
	}
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	key := repository.NormalizeOnboardingTaskKey(req.Msg.GetTaskKey())
	if key == "" || !repository.ValidOnboardingTaskKey(key) {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("invalid task_key"))
	}
	if err := s.repo.UpsertDismissal(ctx, userID, key); err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	keys, err := s.repo.ListDismissedTaskKeys(ctx, userID)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&v1.DismissOnboardingTaskResponse{DismissedTaskKeys: keys}), nil
}
