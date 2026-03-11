package captcha

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestMemoryStoreSaveCleansExpiredEntries(t *testing.T) {
	store := newMemoryStore(8, 5)
	now := time.Now()

	store.mu.Lock()
	store.items["expired"] = testChallengeState(now.Add(-2*time.Minute), now.Add(-1*time.Minute))
	store.items["alive"] = testChallengeState(now.Add(-time.Minute), now.Add(time.Minute))
	store.mu.Unlock()

	store.save("fresh", testChallengeState(now, now.Add(2*time.Minute)))

	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.items["expired"]; ok {
		t.Fatal("expected expired entry to be cleaned during save")
	}
	if _, ok := store.items["alive"]; !ok {
		t.Fatal("expected live entry to remain after cleanup")
	}
	if _, ok := store.items["fresh"]; !ok {
		t.Fatal("expected fresh entry to be stored")
	}
}

func TestMemoryStoreLoadRemovesExpiredEntry(t *testing.T) {
	store := newMemoryStore(4, 5)
	now := time.Now()

	store.mu.Lock()
	store.items["expired"] = testChallengeState(now.Add(-2*time.Minute), now.Add(-time.Second))
	store.mu.Unlock()

	if _, ok := store.load("expired"); ok {
		t.Fatal("expected expired entry load to fail")
	}

	store.mu.Lock()
	defer store.mu.Unlock()
	if _, ok := store.items["expired"]; ok {
		t.Fatal("expected expired entry to be deleted on load")
	}
}

func TestManagerConcurrentGenerateRespectsMaxEntries(t *testing.T) {
	cfg := rotateConfig()
	cfg.MaxEntries = 8

	mgr, err := New(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	const workers = 12
	const rounds = 4

	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				if _, genErr := mgr.Generate(); genErr != nil {
					errCh <- genErr
					return
				}
			}
		}()
	}

	wg.Wait()
	close(errCh)
	for item := range errCh {
		if item != nil {
			t.Fatalf("concurrent generate failed: %v", item)
		}
	}

	impl := mgr.(*manager)
	impl.store.mu.Lock()
	defer impl.store.mu.Unlock()

	if impl.store.maxEntries != cfg.MaxEntries {
		t.Fatalf("expected max entries %d, got %d", cfg.MaxEntries, impl.store.maxEntries)
	}
	if len(impl.store.items) > cfg.MaxEntries {
		t.Fatalf("expected stored items <= %d, got %d", cfg.MaxEntries, len(impl.store.items))
	}
	if len(impl.store.items) != cfg.MaxEntries {
		t.Fatalf("expected store to saturate at %d entries under load, got %d", cfg.MaxEntries, len(impl.store.items))
	}
}

func TestMemoryStoreConcurrentSaveRespectsMaxEntries(t *testing.T) {
	store := newMemoryStore(5, 5)
	now := time.Now()

	const workers = 10
	const rounds = 10

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := 0; j < rounds; j++ {
				id := fmt.Sprintf("worker-%d-%d", worker, j)
				store.save(id, testChallengeState(now.Add(time.Duration(worker*j)*time.Millisecond), now.Add(time.Hour)))
			}
		}(i)
	}

	wg.Wait()

	store.mu.Lock()
	defer store.mu.Unlock()
	if len(store.items) > store.maxEntries {
		t.Fatalf("expected store items <= %d, got %d", store.maxEntries, len(store.items))
	}
	if len(store.items) != store.maxEntries {
		t.Fatalf("expected concurrent saves to saturate at %d entries, got %d", store.maxEntries, len(store.items))
	}
}

func testChallengeState(createdAt, expiresAt time.Time) challengeState {
	return challengeState{
		Type:          TypeRotate,
		RotateTarget:  15,
		VerifyPadding: 8,
		CreatedAt:     createdAt,
		ExpiresAt:     expiresAt,
	}
}

func TestMemoryStoreVerifyAttemptsLimit(t *testing.T) {
	store := newMemoryStore(10, 3)
	now := time.Now()

	id := "test-challenge"
	state := challengeState{
		Type:          TypeClick,
		ClickTargets:  []clickTarget{{X: 10, Y: 10, Width: 20, Height: 20}},
		VerifyPadding: 10,
		CreatedAt:     now,
		ExpiresAt:     now.Add(5 * time.Minute),
		Attempts:      0,
	}
	store.save(id, state)

	// 第一次尝试失败
	found, valid, err := store.verifyAndDeleteOnSuccess(id, func(s challengeState) (bool, error) {
		return false, nil
	})
	if !found || valid || err != nil {
		t.Fatalf("first attempt: expected found=true, valid=false, err=nil, got found=%v, valid=%v, err=%v", found, valid, err)
	}

	// 第二次尝试失败
	found, valid, err = store.verifyAndDeleteOnSuccess(id, func(s challengeState) (bool, error) {
		return false, nil
	})
	if !found || valid || err != nil {
		t.Fatalf("second attempt: expected found=true, valid=false, err=nil, got found=%v, valid=%v, err=%v", found, valid, err)
	}

	// 第三次尝试失败
	found, valid, err = store.verifyAndDeleteOnSuccess(id, func(s challengeState) (bool, error) {
		return false, nil
	})
	if !found || valid || err != nil {
		t.Fatalf("third attempt: expected found=true, valid=false, err=nil, got found=%v, valid=%v, err=%v", found, valid, err)
	}

	// 第四次尝试应该返回 ErrTooManyAttempts 并删除挑战
	found, valid, err = store.verifyAndDeleteOnSuccess(id, func(s challengeState) (bool, error) {
		return false, nil
	})
	if !found || valid || err != ErrTooManyAttempts {
		t.Fatalf("fourth attempt: expected found=true, valid=false, err=ErrTooManyAttempts, got found=%v, valid=%v, err=%v", found, valid, err)
	}

	// 验证挑战已被删除
	if _, ok := store.load(id); ok {
		t.Fatal("expected challenge to be deleted after exceeding max attempts")
	}
}

func TestMemoryStoreVerifySuccessDeletesChallenge(t *testing.T) {
	store := newMemoryStore(10, 3)
	now := time.Now()

	id := "test-success"
	state := challengeState{
		Type:          TypeClick,
		ClickTargets:  []clickTarget{{X: 10, Y: 10, Width: 20, Height: 20}},
		VerifyPadding: 10,
		CreatedAt:     now,
		ExpiresAt:     now.Add(5 * time.Minute),
		Attempts:      0,
	}
	store.save(id, state)

	// 第一次尝试成功
	found, valid, err := store.verifyAndDeleteOnSuccess(id, func(s challengeState) (bool, error) {
		return true, nil
	})
	if !found || !valid || err != nil {
		t.Fatalf("expected found=true, valid=true, err=nil, got found=%v, valid=%v, err=%v", found, valid, err)
	}

	// 验证挑战已被删除
	if _, ok := store.load(id); ok {
		t.Fatal("expected challenge to be deleted after successful verification")
	}
}

func TestMemoryStoreCleanupRemovesExpiredEntries(t *testing.T) {
	store := newMemoryStore(10, 5)
	now := time.Now()

	// 添加过期和未过期的条目
	store.mu.Lock()
	store.items["expired1"] = testChallengeState(now.Add(-2*time.Minute), now.Add(-1*time.Minute))
	store.items["expired2"] = testChallengeState(now.Add(-3*time.Minute), now.Add(-30*time.Second))
	store.items["alive1"] = testChallengeState(now.Add(-time.Minute), now.Add(time.Minute))
	store.items["alive2"] = testChallengeState(now, now.Add(2*time.Minute))
	store.mu.Unlock()

	// 执行清理
	store.cleanup()

	store.mu.Lock()
	defer store.mu.Unlock()

	// 验证过期条目已被删除
	if _, ok := store.items["expired1"]; ok {
		t.Fatal("expected expired1 to be removed")
	}
	if _, ok := store.items["expired2"]; ok {
		t.Fatal("expected expired2 to be removed")
	}

	// 验证未过期条目仍然存在
	if _, ok := store.items["alive1"]; !ok {
		t.Fatal("expected alive1 to remain")
	}
	if _, ok := store.items["alive2"]; !ok {
		t.Fatal("expected alive2 to remain")
	}
}
