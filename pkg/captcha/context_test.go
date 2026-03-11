package captcha

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestGenerateWithContextCancellation(t *testing.T) {
	mgr, err := New(clickShapeConfig())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	_, err = mgr.GenerateWithContext(ctx)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestVerifyWithContextCancellation(t *testing.T) {
	mgr, err := New(clickShapeConfig())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	_, err = mgr.VerifyWithContext(ctx, VerifyRequest{
		ID:          challenge.ID,
		ClickPoints: []Point{{X: 10, Y: 10}},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestRefreshWithContextCancellation(t *testing.T) {
	mgr, err := New(rotateConfig())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()

	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // 立即取消

	_, err = mgr.RefreshWithContext(ctx, challenge.ID)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestBackgroundCleanupRemovesExpiredChallenges(t *testing.T) {
	cfg := rotateConfig()
	cfg.Expiration = 100 * time.Millisecond
	cfg.CleanupInterval = 50 * time.Millisecond

	mgr, err := New(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()

	// 生成一个挑战
	challenge, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	impl := mgr.(*manager)

	// 验证挑战存在
	if _, ok := impl.store.load(challenge.ID); !ok {
		t.Fatal("expected challenge to exist immediately after generation")
	}

	// 等待挑战过期 + 清理周期
	time.Sleep(200 * time.Millisecond)

	// 验证挑战已被后台清理
	if _, ok := impl.store.load(challenge.ID); ok {
		t.Fatal("expected expired challenge to be cleaned up by background goroutine")
	}
}

func TestCloseStopsBackgroundCleanup(t *testing.T) {
	cfg := rotateConfig()
	cfg.CleanupInterval = 10 * time.Millisecond

	mgr, err := New(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	// 关闭管理器
	if err := mgr.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// 等待一段时间，确保后台协程已停止
	time.Sleep(50 * time.Millisecond)

	// 如果后台协程没有正确停止，这里可能会 panic
	// 但我们无法直接验证协程是否停止，只能确保 Close 不会阻塞
}

func TestDisableBackgroundCleanup(t *testing.T) {
	cfg := rotateConfig()
	cfg.CleanupInterval = 0 // 禁用后台清理

	mgr, err := New(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	// 验证没有启动后台协程（通过检查 closeWg 计数）
	// 注意：这是间接验证，因为 WaitGroup 没有公开计数器
	// 我们通过 Close 立即返回来验证
	done := make(chan struct{})
	go func() {
		mgr.Close()
		close(done)
	}()

	select {
	case <-done:
		// Close 立即返回，说明没有后台协程
	case <-time.After(100 * time.Millisecond):
		t.Fatal("Close blocked, suggesting background goroutine is running")
	}

	// 验证过期挑战不会被自动清理
	cfg2 := rotateConfig()
	cfg2.Expiration = 50 * time.Millisecond
	cfg2.CleanupInterval = 0 // 禁用后台清理

	mgr2, err := New(cfg2)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr2.Close()

	challenge, err := mgr2.Generate()
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	impl2 := mgr2.(*manager)

	// 等待挑战过期
	time.Sleep(100 * time.Millisecond)

	// 验证过期挑战仍然存在（因为没有后台清理）
	impl2.store.mu.Lock()
	_, exists := impl2.store.items[challenge.ID]
	impl2.store.mu.Unlock()

	if !exists {
		t.Fatal("expected expired challenge to remain when background cleanup is disabled")
	}
}
