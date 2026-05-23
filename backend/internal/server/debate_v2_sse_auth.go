package server

import (
	"errors"
	"net/http"
	"strings"

	"anttrader/internal/interceptor"
	"anttrader/internal/service"

	"github.com/google/uuid"
)

// debateV2SSEUserID authenticates GET .../debate-v2/{streamKind}/{jobId}/stream.
// Prefer ?stream_token= (short-lived, minted via Connect); otherwise fall back to Authorization / ?access_token=.
func debateV2SSEUserID(r *http.Request, auth *interceptor.AuthInterceptor, debate *service.DebateV2Service, pathJobID, streamKind string) (uuid.UUID, error) {
	if tok := strings.TrimSpace(r.URL.Query().Get("stream_token")); tok != "" && debate != nil {
		uid, err := debate.ValidateJobStreamToken(tok, pathJobID, streamKind)
		if err == nil {
			return uid, nil
		}
		return uuid.Nil, err
	}
	if auth == nil {
		return uuid.Nil, errors.New("missing auth")
	}
	return auth.UserIDFromHTTP(r)
}
