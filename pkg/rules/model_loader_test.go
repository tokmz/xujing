package rules

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/casbin/casbin/v3/model"
)

const testModelConf = `[request_definition]
r = sub, obj, act

[policy_definition]
p = sub, obj, act

[role_definition]
g = _, _

[policy_effect]
e = some(where (p.eft == allow))

[matchers]
m = g(r.sub, p.sub) && r.obj == p.obj && r.act == p.act
`

func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp file: %v", err)
	}
	return path
}

func TestLoadModelFromConf(t *testing.T) {
	t.Run("load from model object", func(t *testing.T) {
		m, err := model.NewModelFromString(testModelConf)
		if err != nil {
			t.Fatalf("new model from string: %v", err)
		}

		loaded, err := loadModelFromConf(Config{Model: m})
		if err != nil {
			t.Fatalf("load model: %v", err)
		}
		if loaded == nil {
			t.Fatal("expected non-nil model")
		}
	})

	t.Run("load from model file", func(t *testing.T) {
		modelPath := writeTempFile(t, "rbac.conf", testModelConf)

		loaded, err := loadModelFromConf(Config{ModelPath: modelPath})
		if err != nil {
			t.Fatalf("load model from file: %v", err)
		}
		if loaded == nil {
			t.Fatal("expected non-nil model")
		}
	})

	t.Run("reject when both empty", func(t *testing.T) {
		_, err := loadModelFromConf(Config{})
		if !errors.Is(err, ErrInvalidModelConfig) {
			t.Fatalf("expected ErrInvalidModelConfig, got: %v", err)
		}
	})

	t.Run("reject when both provided", func(t *testing.T) {
		m, err := model.NewModelFromString(testModelConf)
		if err != nil {
			t.Fatalf("new model from string: %v", err)
		}
		modelPath := writeTempFile(t, "rbac.conf", testModelConf)

		_, err = loadModelFromConf(Config{Model: m, ModelPath: modelPath})
		if !errors.Is(err, ErrInvalidModelConfig) {
			t.Fatalf("expected ErrInvalidModelConfig, got: %v", err)
		}
	})

	t.Run("file not exists", func(t *testing.T) {
		_, err := loadModelFromConf(Config{ModelPath: filepath.Join(t.TempDir(), "missing.conf")})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	})
}
