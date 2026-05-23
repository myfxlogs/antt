package connect

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"connectrpc.com/connect"
	"github.com/google/uuid"

	"anttrader/internal/repository"
)

func (s *MarketRegimeService) requireModelRepo() error {
	if s == nil || s.modelRepo == nil {
		return connect.NewError(connect.CodeUnavailable, errors.New("market regime model service not available"))
	}
	return nil
}

func (s *MarketRegimeService) writeAudit(ctx context.Context, userID *uuid.UUID, modelID uuid.UUID, action string, before, after any) {
	if s.auditRepo == nil {
		return
	}
	var beforeJSON, afterJSON []byte
	if before != nil {
		beforeJSON, _ = json.Marshal(before)
	}
	if after != nil {
		afterJSON, _ = json.Marshal(after)
	}
	_ = s.auditRepo.Create(ctx, &repository.MarketRegimeModelAudit{
		UserID:     userID,
		ModelID:    modelID,
		Action:     action,
		BeforeJSON: beforeJSON,
		AfterJSON:  afterJSON,
		CreatedAt:  time.Now().UTC(),
	})
}
