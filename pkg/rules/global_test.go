package rules

import (
	"testing"
)

func TestGlobalManager(t *testing.T) {
	// 每个子测试前重置全局状态
	t.Cleanup(func() {
		SetGlobal(nil)
	})

	t.Run("Global returns nil before set", func(t *testing.T) {
		SetGlobal(nil)
		if Global() != nil {
			t.Fatal("expected nil before SetGlobal")
		}
	})

	t.Run("GlobalOK returns false before set", func(t *testing.T) {
		SetGlobal(nil)
		_, ok := GlobalOK()
		if ok {
			t.Fatal("expected ok=false before SetGlobal")
		}
	})

	t.Run("MustGlobal panics before set", func(t *testing.T) {
		SetGlobal(nil)
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected panic, got none")
			}
		}()
		MustGlobal()
	})

	t.Run("SetGlobal and Global roundtrip", func(t *testing.T) {
		m := newTestManager(t)
		SetGlobal(m)
		if Global() != m {
			t.Fatal("Global() did not return the set manager")
		}
	})

	t.Run("GlobalOK returns true after set", func(t *testing.T) {
		m := newTestManager(t)
		SetGlobal(m)
		got, ok := GlobalOK()
		if !ok {
			t.Fatal("expected ok=true after SetGlobal")
		}
		if got != m {
			t.Fatal("GlobalOK() did not return the set manager")
		}
	})

	t.Run("MustGlobal returns manager after set", func(t *testing.T) {
		m := newTestManager(t)
		SetGlobal(m)
		if MustGlobal() != m {
			t.Fatal("MustGlobal() did not return the set manager")
		}
	})
}

// newTestManager 创建一个用于测试的 CSV Manager。
func newTestManager(t *testing.T) Manager {
	t.Helper()
	modelPath := writeTempFile(t, "rbac.conf", testModelConf)
	policyPath := writeTempFile(t, "policy.csv", "")
	m, err := New(Config{
		Backend:   BackendCSV,
		ModelPath: modelPath,
		CSV:       CSVConfig{PolicyPath: policyPath},
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	return m
}
