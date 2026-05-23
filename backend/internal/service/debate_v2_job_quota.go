package service

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/google/uuid"
)

// ErrDebateV2JobQuotaExceeded is returned when the user already has too many queued or running debate v2 jobs.
var ErrDebateV2JobQuotaExceeded = errors.New("too many concurrent debate jobs; wait for one to finish")

// maxConcurrentDebateV2JobsPerUser returns the cap on simultaneous queued+running
// debate v2 jobs (advance hub + chat hub combined) per user. Env DEBATE_V2_MAX_CONCURRENT_JOBS_PER_USER overrides (1–64, default 6).
func maxConcurrentDebateV2JobsPerUser() int {
	const def = 6
	raw := strings.TrimSpace(os.Getenv("DEBATE_V2_MAX_CONCURRENT_JOBS_PER_USER"))
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return def
	}
	if n > 64 {
		return 64
	}
	return n
}

func (s *DebateV2Service) countActiveDebateJobsForUser(userID uuid.UUID) int {
	if s == nil {
		return 0
	}
	var n int
	if s.advanceJobs != nil {
		n += s.advanceJobs.countActiveJobsForUser(userID)
	}
	if s.chatJobs != nil {
		n += s.chatJobs.countActiveJobsForUser(userID)
	}
	return n
}

func (s *DebateV2Service) ensureDebateJobQuota(userID uuid.UUID) error {
	if s == nil {
		return nil
	}
	limit := maxConcurrentDebateV2JobsPerUser()
	if limit <= 0 {
		return nil
	}
	if s.countActiveDebateJobsForUser(userID) >= limit {
		return ErrDebateV2JobQuotaExceeded
	}
	return nil
}
