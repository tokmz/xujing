package rules

import (
	"errors"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestNewAdapter(t *testing.T) {
	t.Run("csv missing policy path", func(t *testing.T) {
		_, err := newAdapter(Config{Backend: BackendCSV})
		if !errors.Is(err, ErrMissingPolicyPath) {
			t.Fatalf("expected ErrMissingPolicyPath, got: %v", err)
		}
	})

	t.Run("csv success", func(t *testing.T) {
		policyPath := writeTempFile(t, "policy.csv", "")
		a, err := newAdapter(Config{Backend: BackendCSV, CSV: CSVConfig{PolicyPath: policyPath}})
		if err != nil {
			t.Fatalf("new csv adapter: %v", err)
		}
		if a == nil {
			t.Fatal("expected non-nil adapter")
		}
	})

	t.Run("gorm missing db", func(t *testing.T) {
		_, err := newAdapter(Config{Backend: BackendGorm})
		if !errors.Is(err, ErrMissingDB) {
			t.Fatalf("expected ErrMissingDB, got: %v", err)
		}
	})

	t.Run("gorm success", func(t *testing.T) {
		db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
		if err != nil {
			t.Fatalf("open sqlite db: %v", err)
		}
		a, err := newAdapter(Config{Backend: BackendGorm, Gorm: GormConfig{DB: db}})
		if err != nil {
			t.Fatalf("new gorm adapter: %v", err)
		}
		if a == nil {
			t.Fatal("expected non-nil adapter")
		}
	})

	t.Run("gorm success with custom table name", func(t *testing.T) {
		db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
		if err != nil {
			t.Fatalf("open sqlite db: %v", err)
		}
		a, err := newAdapter(Config{Backend: BackendGorm, Gorm: GormConfig{DB: db, TableName: "my_casbin_rule"}})
		if err != nil {
			t.Fatalf("new gorm adapter with table name: %v", err)
		}
		if a == nil {
			t.Fatal("expected non-nil adapter")
		}
	})

	t.Run("empty backend", func(t *testing.T) {
		_, err := newAdapter(Config{})
		if !errors.Is(err, ErrInvalidBackendConfig) {
			t.Fatalf("expected ErrInvalidBackendConfig, got: %v", err)
		}
	})

	t.Run("invalid backend", func(t *testing.T) {
		_, err := newAdapter(Config{Backend: Backend("unknown")})
		if !errors.Is(err, ErrInvalidBackendConfig) {
			t.Fatalf("expected ErrInvalidBackendConfig, got: %v", err)
		}
	})
}
