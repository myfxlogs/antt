package connect

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"anttrader/internal/interceptor"
)

// mustUserID extracts the authenticated user ID from context.
func mustUserID(ctx context.Context) uuid.UUID {
	idStr := interceptor.GetUserID(ctx)
	if idStr == "" {
		return uuid.Nil
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		return uuid.Nil
	}
	return id
}

// mustUserRole extracts the authenticated user role from context.
func mustUserRole(ctx context.Context) string {
	return "researcher" // stub; real RBAC later
}

func userError(ctx context.Context, msg string) error {
	return fmt.Errorf("permission_denied: %s", msg)
}
