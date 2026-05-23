package security

import (
	"os"
	"testing"

	"anttrader/internal/config"
)

func TestValidateDeployment_skippedOutsideProduction(t *testing.T) {
	_ = os.Unsetenv("ANTTRADER_ENV")
	_ = os.Unsetenv("CORS_ALLOWED_ORIGINS")
	cfg := &config.Config{
		JWT:      config.JWTConfig{Secret: "x"},
		Database: config.DatabaseConfig{Password: "short"},
	}
	if err := ValidateDeployment(cfg); err != nil {
		t.Fatalf("expected nil outside production, got %v", err)
	}
}

func TestValidateDeployment_productionJWT(t *testing.T) {
	t.Setenv("ANTTRADER_ENV", "production")
	t.Setenv("CORS_ALLOWED_ORIGINS", "https://example.com")

	cfg := &config.Config{
		JWT:      config.JWTConfig{Secret: "antrader_jwt_secret_key_at_least_32_characters_long"},
		Database: config.DatabaseConfig{Password: "good_long_password_123"},
	}
	if err := ValidateDeployment(cfg); err == nil {
		t.Fatal("expected error for dev-default JWT in production")
	}

	cfg.JWT.Secret = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	if err := ValidateDeployment(cfg); err != nil {
		t.Fatalf("unexpected: %v", err)
	}
}

func TestValidateDeployment_productionCORS(t *testing.T) {
	t.Setenv("ANTTRADER_ENV", "production")
	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	cfg := &config.Config{
		JWT:      config.JWTConfig{Secret: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"},
		Database: config.DatabaseConfig{Password: "good_long_password_123"},
	}
	if err := ValidateDeployment(cfg); err == nil {
		t.Fatal("expected error for empty CORS in production")
	}
}
