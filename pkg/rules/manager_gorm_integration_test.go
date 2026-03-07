package rules

import (
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestManagerGormSaveAndLoad(t *testing.T) {
	modelPath := writeTempFile(t, "rbac.conf", testModelConf)
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite db: %v", err)
	}

	m, err := New(Config{
		Backend:   BackendGorm,
		ModelPath: modelPath,
		Gorm:      GormConfig{DB: db},
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	added, err := m.AddPolicy("role:ops", "/system", "read")
	if err != nil || !added {
		t.Fatalf("add policy failed, added=%v err=%v", added, err)
	}
	gAdded, err := m.AddGroupingPolicy("jerry", "role:ops")
	if err != nil || !gAdded {
		t.Fatalf("add grouping policy failed, added=%v err=%v", gAdded, err)
	}

	if err := m.SavePolicy(); err != nil {
		t.Fatalf("save policy: %v", err)
	}

	m.Raw().ClearPolicy()
	allowed, err := m.Enforce("jerry", "/system", "read")
	if err != nil {
		t.Fatalf("enforce after clear: %v", err)
	}
	if allowed {
		t.Fatal("expected deny after clear policy")
	}

	if err := m.LoadPolicy(); err != nil {
		t.Fatalf("load policy: %v", err)
	}
	allowed, err = m.Enforce("jerry", "/system", "read")
	if err != nil {
		t.Fatalf("enforce after load: %v", err)
	}
	if !allowed {
		t.Fatal("expected allow after load")
	}

	m2, err := New(Config{
		Backend:   BackendGorm,
		ModelPath: modelPath,
		Gorm:      GormConfig{DB: db},
	})
	if err != nil {
		t.Fatalf("new second manager: %v", err)
	}
	allowed, err = m2.Enforce("jerry", "/system", "read")
	if err != nil {
		t.Fatalf("second manager enforce: %v", err)
	}
	if !allowed {
		t.Fatal("expected allow from second manager")
	}
}
