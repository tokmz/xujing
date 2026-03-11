package captcha

import (
	"errors"
	"sync"
	"testing"
)

func TestRefreshReplacesOldChallenge(t *testing.T) {
	mgr, err := New(rotateConfig())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	first, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate challenge: %v", err)
	}

	refreshed, err := mgr.Refresh(first.ID)
	if err != nil {
		t.Fatalf("refresh challenge: %v", err)
	}
	if refreshed.ID == first.ID {
		t.Fatal("expected refresh to replace challenge id")
	}

	impl := mgr.(*manager)
	if _, ok := impl.store.load(first.ID); ok {
		t.Fatal("expected old challenge id to be removed after refresh")
	}
	if _, ok := impl.store.load(refreshed.ID); !ok {
		t.Fatal("expected refreshed challenge id to be stored")
	}

	impl.store.mu.Lock()
	defer impl.store.mu.Unlock()
	if len(impl.store.items) != 1 {
		t.Fatalf("expected store size to remain 1 after refresh, got %d", len(impl.store.items))
	}
}

func TestConcurrentRefreshSameIDSingleWinner(t *testing.T) {
	mgr, err := New(rotateConfig())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	first, err := mgr.Generate()
	if err != nil {
		t.Fatalf("generate challenge: %v", err)
	}

	const workers = 8
	var wg sync.WaitGroup
	results := make(chan error, workers)
	ids := make(chan string, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			challenge, refreshErr := mgr.Refresh(first.ID)
			if refreshErr != nil {
				results <- refreshErr
				return
			}
			ids <- challenge.ID
			results <- nil
		}()
	}

	wg.Wait()
	close(results)
	close(ids)

	success := 0
	var refreshedID string
	for item := range results {
		if item == nil {
			success++
			continue
		}
		if !errors.Is(item, ErrChallengeNotFound) {
			t.Fatalf("expected ErrChallengeNotFound for loser refresh, got %v", item)
		}
	}
	for id := range ids {
		refreshedID = id
	}

	if success != 1 {
		t.Fatalf("expected exactly one refresh winner, got %d", success)
	}
	if refreshedID == "" {
		t.Fatal("expected winner to produce refreshed id")
	}

	impl := mgr.(*manager)
	if _, ok := impl.store.load(first.ID); ok {
		t.Fatal("expected original challenge to be removed")
	}
	if _, ok := impl.store.load(refreshedID); !ok {
		t.Fatal("expected winning refreshed challenge to exist")
	}
}

func TestConcurrentRefreshPreservesMaxEntries(t *testing.T) {
	cfg := rotateConfig()
	cfg.MaxEntries = 6

	mgr, err := New(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}

	original := make([]string, 0, cfg.MaxEntries)
	for i := 0; i < cfg.MaxEntries; i++ {
		challenge, genErr := mgr.Generate()
		if genErr != nil {
			t.Fatalf("generate challenge %d: %v", i, genErr)
		}
		original = append(original, challenge.ID)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(original))
	newIDs := make(chan string, len(original))

	for _, id := range original {
		wg.Add(1)
		go func(challengeID string) {
			defer wg.Done()
			refreshed, refreshErr := mgr.Refresh(challengeID)
			if refreshErr != nil {
				errCh <- refreshErr
				return
			}
			newIDs <- refreshed.ID
		}(id)
	}

	wg.Wait()
	close(errCh)
	close(newIDs)

	for item := range errCh {
		if item != nil {
			t.Fatalf("expected refresh to succeed for unique id, got %v", item)
		}
	}

	refreshedIDs := make([]string, 0, len(original))
	for id := range newIDs {
		refreshedIDs = append(refreshedIDs, id)
	}
	if len(refreshedIDs) != len(original) {
		t.Fatalf("expected %d refreshed ids, got %d", len(original), len(refreshedIDs))
	}

	impl := mgr.(*manager)
	impl.store.mu.Lock()
	defer impl.store.mu.Unlock()

	if len(impl.store.items) != cfg.MaxEntries {
		t.Fatalf("expected store to remain at %d entries, got %d", cfg.MaxEntries, len(impl.store.items))
	}
	for _, id := range original {
		if _, ok := impl.store.items[id]; ok {
			t.Fatalf("expected original id %s to be removed after refresh", id)
		}
	}
	for _, id := range refreshedIDs {
		if _, ok := impl.store.items[id]; !ok {
			t.Fatalf("expected refreshed id %s to exist", id)
		}
	}
}
