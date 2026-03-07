package rules

import "testing"

const testCSVPolicy = `p, role:admin, /orders, read
g, alice, role:admin
`

func TestManagerCSVEnforce(t *testing.T) {
	modelPath := writeTempFile(t, "rbac.conf", testModelConf)
	policyPath := writeTempFile(t, "policy.csv", testCSVPolicy)

	m, err := New(Config{
		Backend:   BackendCSV,
		ModelPath: modelPath,
		CSV:       CSVConfig{PolicyPath: policyPath},
	})
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	allow, err := m.Enforce("alice", "/orders", "read")
	if err != nil {
		t.Fatalf("enforce allow: %v", err)
	}
	if !allow {
		t.Fatal("expected alice read /orders to be allowed")
	}

	deny, err := m.Enforce("bob", "/orders", "read")
	if err != nil {
		t.Fatalf("enforce deny: %v", err)
	}
	if deny {
		t.Fatal("expected bob read /orders to be denied")
	}
}

func TestManagerCSVPolicyMutationAndReload(t *testing.T) {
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

	added, err := m.AddPolicy("role:editor", "/docs", "write")
	if err != nil || !added {
		t.Fatalf("add policy failed, added=%v err=%v", added, err)
	}
	gAdded, err := m.AddGroupingPolicy("tom", "role:editor")
	if err != nil || !gAdded {
		t.Fatalf("add grouping policy failed, added=%v err=%v", gAdded, err)
	}

	if err := m.SavePolicy(); err != nil {
		t.Fatalf("save policy: %v", err)
	}

	m.Raw().ClearPolicy()
	allowed, err := m.Enforce("tom", "/docs", "write")
	if err != nil {
		t.Fatalf("enforce after clear: %v", err)
	}
	if allowed {
		t.Fatal("expected deny after clear policy")
	}

	if err := m.LoadPolicy(); err != nil {
		t.Fatalf("load policy: %v", err)
	}
	allowed, err = m.Enforce("tom", "/docs", "write")
	if err != nil {
		t.Fatalf("enforce after load: %v", err)
	}
	if !allowed {
		t.Fatal("expected allow after reload")
	}

	removed, err := m.RemovePolicy("role:editor", "/docs", "write")
	if err != nil || !removed {
		t.Fatalf("remove policy failed, removed=%v err=%v", removed, err)
	}
	gRemoved, err := m.RemoveGroupingPolicy("tom", "role:editor")
	if err != nil || !gRemoved {
		t.Fatalf("remove grouping policy failed, removed=%v err=%v", gRemoved, err)
	}
}
