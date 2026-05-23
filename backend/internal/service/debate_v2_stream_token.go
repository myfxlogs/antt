package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Short-lived SSE credentials (EventSource cannot attach Authorization).
const debateV2StreamTokenTTL = 25 * time.Minute

var (
	// ErrDebateV2StreamTokenInvalid is returned when the token is unknown or does not match job/kind.
	ErrDebateV2StreamTokenInvalid = errors.New("invalid stream token")
	// ErrDebateV2StreamTokenExpired is returned when the token TTL has passed.
	ErrDebateV2StreamTokenExpired = errors.New("stream token expired")
)

type debateV2StreamJobToken struct {
	userID  uuid.UUID
	jobID   string
	kind    string // "advance-jobs" | "chat-jobs"
	expires time.Time
}

type debateV2StreamJobTokenStore struct {
	mu sync.Mutex
	m  map[string]*debateV2StreamJobToken
}

func newDebateV2StreamJobTokenStore() *debateV2StreamJobTokenStore {
	return &debateV2StreamJobTokenStore{m: make(map[string]*debateV2StreamJobToken)}
}

func (st *debateV2StreamJobTokenStore) insert(rec *debateV2StreamJobToken) (token string, err error) {
	if st == nil || rec == nil {
		return "", errors.New("stream token store not initialized")
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	tok := hex.EncodeToString(raw[:])
	st.mu.Lock()
	st.m[tok] = rec
	st.mu.Unlock()
	return tok, nil
}

func (st *debateV2StreamJobTokenStore) validate(token, jobID, kind string) (uuid.UUID, error) {
	if st == nil {
		return uuid.Nil, ErrDebateV2StreamTokenInvalid
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	rec, ok := st.m[token]
	if !ok || rec == nil {
		return uuid.Nil, ErrDebateV2StreamTokenInvalid
	}
	now := time.Now()
	if now.After(rec.expires) {
		delete(st.m, token)
		return uuid.Nil, ErrDebateV2StreamTokenExpired
	}
	if rec.jobID != jobID || rec.kind != kind {
		return uuid.Nil, ErrDebateV2StreamTokenInvalid
	}
	return rec.userID, nil
}

// IssueJobStreamToken mints a token bound to (user, job_id, stream_kind) after verifying the job belongs to the user.
func (s *DebateV2Service) IssueJobStreamToken(_ context.Context, userID uuid.UUID, jobID, streamKind string) (token string, expiresUnix int64, err error) {
	if s == nil || s.streamTokens == nil {
		return "", 0, errors.New("debate v2 service not initialized")
	}
	kind := strings.TrimSpace(streamKind)
	if kind != "advance-jobs" && kind != "chat-jobs" {
		return "", 0, errors.New("stream_kind must be advance-jobs or chat-jobs")
	}
	jid := strings.TrimSpace(jobID)
	if jid == "" {
		return "", 0, errors.New("job_id is required")
	}
	switch kind {
	case "advance-jobs":
		if _, _, _, err := s.GetAdvanceJobStatus(jid, userID); err != nil {
			return "", 0, err
		}
	case "chat-jobs":
		if _, _, _, err := s.GetChatJobStatus(jid, userID); err != nil {
			return "", 0, err
		}
	}
	exp := time.Now().Add(debateV2StreamTokenTTL)
	tok, err := s.streamTokens.insert(&debateV2StreamJobToken{
		userID: userID, jobID: jid, kind: kind, expires: exp,
	})
	if err != nil {
		return "", 0, err
	}
	return tok, exp.Unix(), nil
}

// ValidateJobStreamToken resolves a stream_token query value to user_id if it matches jobID and streamKind.
func (s *DebateV2Service) ValidateJobStreamToken(token, jobID, streamKind string) (uuid.UUID, error) {
	if s == nil || s.streamTokens == nil {
		return uuid.Nil, ErrDebateV2StreamTokenInvalid
	}
	tok := strings.TrimSpace(token)
	if tok == "" {
		return uuid.Nil, ErrDebateV2StreamTokenInvalid
	}
	return s.streamTokens.validate(tok, strings.TrimSpace(jobID), strings.TrimSpace(streamKind))
}
