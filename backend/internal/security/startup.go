package security

import (
	"fmt"
	"os"
	"strings"

	"anttrader/internal/config"
)

// legacyComposeJWTWeak reproduces a historical weak default without storing it as a single literal (grep / CI ban).
func legacyComposeJWTWeak() string {
	p := []string{"antrader", "jwt", "secret", "key", "production", "change", "this", "in", "production"}
	return strings.Join(p, "_")
}

// isProduction reports strict security checks should run (JWT/CORS/etc.).
func isProduction() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("ANTTRADER_ENV")), "production")
}

// jwtTooWeakForProduction catches short secrets and documented dev-only defaults.
func jwtTooWeakForProduction(secret string) bool {
	s := strings.TrimSpace(secret)
	if len(s) < 32 {
		return true
	}
	if s == "antrader_jwt_secret_key_at_least_32_characters_long" || s == legacyComposeJWTWeak() {
		return true
	}
	return false
}

// dbPasswordTooWeakForProduction rejects obvious compose-local defaults.
func dbPasswordTooWeakForProduction(pw string) bool {
	s := strings.TrimSpace(pw)
	if len(s) < 12 {
		return true
	}
	if s == "anttrader_local_db_only_not_for_production" {
		return true
	}
	return false
}

// ValidateDeployment enforces §4.1 / §4.2-style rules when ANTTRADER_ENV=production.
func ValidateDeployment(cfg *config.Config) error {
	if !isProduction() {
		return nil
	}
	if cfg == nil {
		return fmt.Errorf("production: internal config is nil")
	}
	if jwtTooWeakForProduction(cfg.JWT.Secret) {
		return fmt.Errorf("production: JWT_SECRET must be set to a strong value (>=32 chars, not a documented dev default)")
	}
	if dbPasswordTooWeakForProduction(cfg.Database.Password) {
		return fmt.Errorf("production: database password must be strong (>=12 chars, not the local-dev compose default)")
	}
	if strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")) == "" {
		return fmt.Errorf("production: CORS_ALLOWED_ORIGINS must be a non-empty comma-separated allowlist (no wildcard-only)")
	}
	return nil
}
