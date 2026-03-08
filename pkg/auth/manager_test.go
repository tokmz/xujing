package auth

import (
	"context"
	stderrors "errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tokmz/qi/pkg/cache"
)

var errInjectedCacheFailure = stderrors.New("injected cache failure")

type hookCache struct {
	cache.Cache

	mu           sync.Mutex
	setCounts    map[string]int
	deleteCounts map[string]int
	failSet      func(key string, count int) bool
	failDelete   func(key string, count int) bool
}

func newMemoryCache(t *testing.T) cache.Cache {
	t.Helper()

	c, err := cache.NewWithOptions(cache.WithMemory(cache.DefaultMemoryConfig()))
	if err != nil {
		t.Fatalf("new memory cache: %v", err)
	}
	t.Cleanup(func() {
		_ = c.Close()
	})
	return c
}

func newHookCache(t *testing.T) *hookCache {
	t.Helper()
	return &hookCache{
		Cache:        newMemoryCache(t),
		setCounts:    make(map[string]int),
		deleteCounts: make(map[string]int),
	}
}

func (c *hookCache) Set(ctx context.Context, key string, value any, ttl time.Duration) error {
	c.mu.Lock()
	c.setCounts[key]++
	count := c.setCounts[key]
	fail := c.failSet != nil && c.failSet(key, count)
	c.mu.Unlock()
	if fail {
		return errInjectedCacheFailure
	}
	return c.Cache.Set(ctx, key, value, ttl)
}

func (c *hookCache) Delete(ctx context.Context, keys ...string) error {
	c.mu.Lock()
	for _, key := range keys {
		c.deleteCounts[key]++
		count := c.deleteCounts[key]
		if c.failDelete != nil && c.failDelete(key, count) {
			c.mu.Unlock()
			return errInjectedCacheFailure
		}
	}
	c.mu.Unlock()
	return c.Cache.Delete(ctx, keys...)
}

func newTestManager(t *testing.T, c cache.Cache, policy SessionPolicy) Manager {
	t.Helper()

	m, err := New(Config{
		SigningKey: []byte("01234567890123456789012345678901"),
		Issuer:     "auth-test",
		Cache:      c,
		Policies: map[Platform]SessionPolicy{
			PlatformWeb: policy,
		},
	})
	if err != nil {
		t.Fatalf("new auth manager: %v", err)
	}
	return m
}

func TestIssuePreservesExistingSessionWhenRefreshRefWriteFails(t *testing.T) {
	ctx := context.Background()
	c := newHookCache(t)
	policy := SessionPolicy{MaxDevices: 1, TokenTTL: time.Hour, RefreshTTL: 24 * time.Hour, Renewable: true}
	m := newTestManager(t, c, policy)

	first, err := m.Issue(ctx, IssueParams{UserID: "user-1", UserType: UserTypeMember, Platform: PlatformWeb, DeviceID: "device-1"})
	if err != nil {
		t.Fatalf("issue first session: %v", err)
	}

	refreshRefWrites := 0
	c.failSet = func(key string, count int) bool {
		if !strings.HasPrefix(key, keyPrefixRefreshRef) {
			return false
		}
		refreshRefWrites++
		return refreshRefWrites == 1
	}

	if _, err := m.Issue(ctx, IssueParams{UserID: "user-1", UserType: UserTypeMember, Platform: PlatformWeb, DeviceID: "device-2"}); !stderrors.Is(err, errInjectedCacheFailure) {
		t.Fatalf("expected injected refresh_ref failure, got %v", err)
	}

	sessions, err := m.ListSessions(ctx, "user-1", UserTypeMember, PlatformWeb)
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	if len(sessions) != 1 || sessions[0].DeviceID != "device-1" {
		t.Fatalf("existing session was not preserved: %+v", sessions)
	}

	if _, err := m.Refresh(ctx, first.RefreshToken); err != nil {
		t.Fatalf("original refresh token should remain usable: %v", err)
	}
}

func TestSaveSessionRollsBackWhenDeviceListWriteFails(t *testing.T) {
	ctx := context.Background()
	c := newHookCache(t)
	store := newCacheStore(c)
	policy := SessionPolicy{MaxDevices: 1, TokenTTL: time.Hour, RefreshTTL: 24 * time.Hour, Renewable: true}
	now := time.Now().UTC()

	firstSession := DeviceSession{
		RefreshTokenHash: "hash-1",
		UserID:           "user-1",
		UserType:         UserTypeMember,
		Platform:         PlatformWeb,
		DeviceID:         "device-1",
		IssuedAt:         now,
		LastRefreshAt:    now,
		LastJTI:          "jti-1",
		LastAccessExpiry: now.Add(policy.TokenTTL),
	}
	if _, err := store.SaveSession(ctx, firstSession, policy); err != nil {
		t.Fatalf("save first session: %v", err)
	}

	c.failSet = func(key string, count int) bool {
		return strings.HasPrefix(key, keyPrefixDeviceList) && count == 2
	}

	secondSession := DeviceSession{
		RefreshTokenHash: "hash-2",
		UserID:           "user-1",
		UserType:         UserTypeMember,
		Platform:         PlatformWeb,
		DeviceID:         "device-2",
		IssuedAt:         now.Add(time.Minute),
		LastRefreshAt:    now.Add(time.Minute),
		LastJTI:          "jti-2",
		LastAccessExpiry: now.Add(time.Minute).Add(policy.TokenTTL),
	}
	if _, err := store.SaveSession(ctx, secondSession, policy); !stderrors.Is(err, errInjectedCacheFailure) {
		t.Fatalf("expected injected device_list failure, got %v", err)
	}

	sessions, err := store.ListSessions(ctx, "user-1", UserTypeMember, PlatformWeb)
	if err != nil {
		t.Fatalf("list sessions after rollback: %v", err)
	}
	if len(sessions) != 1 || sessions[0].DeviceID != "device-1" {
		t.Fatalf("rollback did not restore original session: %+v", sessions)
	}

	if _, err := store.GetSession(ctx, "user-1", UserTypeMember, PlatformWeb, "device-2"); !stderrors.Is(err, ErrTokenNotFound) {
		t.Fatalf("new session should be rolled back, got %v", err)
	}
}

func TestRefreshRestoresOldStateWhenOldRefDeleteFails(t *testing.T) {
	ctx := context.Background()
	c := newHookCache(t)
	policy := SessionPolicy{MaxDevices: 1, TokenTTL: time.Hour, RefreshTTL: 24 * time.Hour, Renewable: true}
	m := newTestManager(t, c, policy)
	originalTTL := refreshLockTTL
	refreshLockTTL = 20 * time.Millisecond
	t.Cleanup(func() {
		refreshLockTTL = originalTTL
	})

	pair, err := m.Issue(ctx, IssueParams{UserID: "user-1", UserType: UserTypeMember, Platform: PlatformWeb, DeviceID: "device-1"})
	if err != nil {
		t.Fatalf("issue session: %v", err)
	}

	mgr := m.(*manager)
	oldHash := mgr.hashToken(pair.RefreshToken)
	c.failDelete = func(key string, count int) bool {
		return key == refreshRefKey(oldHash) && count == 1
	}

	if _, err := m.Refresh(ctx, pair.RefreshToken); !stderrors.Is(err, errInjectedCacheFailure) {
		t.Fatalf("expected injected delete failure, got %v", err)
	}

	time.Sleep(refreshLockTTL + 10*time.Millisecond)

	if _, err := m.Refresh(ctx, pair.RefreshToken); err != nil {
		t.Fatalf("old refresh token should remain usable after rollback: %v", err)
	}
}

func TestRevokeUsesStoredAccessExpiryForSessionTTL(t *testing.T) {
	ctx := context.Background()
	c := newMemoryCache(t)
	initialPolicy := SessionPolicy{MaxDevices: 1, TokenTTL: time.Hour, RefreshTTL: 24 * time.Hour, Renewable: true}
	m := newTestManager(t, c, initialPolicy)

	pair, err := m.Issue(ctx, IssueParams{UserID: "user-1", UserType: UserTypeMember, Platform: PlatformWeb, DeviceID: "device-1"})
	if err != nil {
		t.Fatalf("issue session: %v", err)
	}

	if err := m.SetPolicy(PlatformWeb, SessionPolicy{MaxDevices: 1, TokenTTL: time.Minute, RefreshTTL: 24 * time.Hour, Renewable: true}); err != nil {
		t.Fatalf("set updated policy: %v", err)
	}

	if err := m.Revoke(ctx, RevokeRequest{UserID: "user-1", UserType: UserTypeMember, Platform: PlatformWeb, DeviceID: pair.DeviceID}); err != nil {
		t.Fatalf("revoke session: %v", err)
	}

	ttl, err := c.TTL(ctx, keyPrefixRevokeSession+enc(string(UserTypeMember))+":"+enc("user-1")+":"+enc(string(PlatformWeb))+":"+enc(pair.DeviceID))
	if err != nil {
		t.Fatalf("read revoke ttl: %v", err)
	}
	if ttl < 30*time.Minute {
		t.Fatalf("expected revoke ttl to follow stored access expiry, got %v", ttl)
	}
}

func TestSameUserIDDifferentUserTypesDoNotConflict(t *testing.T) {
	ctx := context.Background()
	c := newMemoryCache(t)
	policy := SessionPolicy{MaxDevices: 1, TokenTTL: time.Hour, RefreshTTL: 24 * time.Hour, Renewable: true}
	m := newTestManager(t, c, policy)

	adminPair, err := m.Issue(ctx, IssueParams{UserID: "1001", UserType: UserTypeAdmin, Platform: PlatformWeb, DeviceID: "shared-device"})
	if err != nil {
		t.Fatalf("issue admin session: %v", err)
	}

	memberPair, err := m.Issue(ctx, IssueParams{UserID: "1001", UserType: UserTypeMember, Platform: PlatformWeb, DeviceID: "shared-device"})
	if err != nil {
		t.Fatalf("issue member session: %v", err)
	}

	adminSessions, err := m.ListSessions(ctx, "1001", UserTypeAdmin, PlatformWeb)
	if err != nil {
		t.Fatalf("list admin sessions: %v", err)
	}
	if len(adminSessions) != 1 || adminSessions[0].UserType != UserTypeAdmin {
		t.Fatalf("unexpected admin sessions: %+v", adminSessions)
	}

	memberSessions, err := m.ListSessions(ctx, "1001", UserTypeMember, PlatformWeb)
	if err != nil {
		t.Fatalf("list member sessions: %v", err)
	}
	if len(memberSessions) != 1 || memberSessions[0].UserType != UserTypeMember {
		t.Fatalf("unexpected member sessions: %+v", memberSessions)
	}

	if _, err := m.Refresh(ctx, adminPair.RefreshToken); err != nil {
		t.Fatalf("admin refresh should succeed: %v", err)
	}
	memberClaims, err := m.VerifyAccessToken(ctx, memberPair.AccessToken)
	if err != nil {
		t.Fatalf("member access token should verify: %v", err)
	}
	if memberClaims.UserType != UserTypeMember {
		t.Fatalf("unexpected member user type: %s", memberClaims.UserType)
	}

	if err := m.Revoke(ctx, RevokeRequest{UserID: "1001", UserType: UserTypeAdmin, Platform: PlatformWeb, DeviceID: "shared-device"}); err != nil {
		t.Fatalf("revoke admin session: %v", err)
	}

	if _, err := m.Refresh(ctx, memberPair.RefreshToken); err != nil {
		t.Fatalf("member refresh should still succeed after admin revoke: %v", err)
	}
	if _, err := m.Refresh(ctx, adminPair.RefreshToken); !stderrors.Is(err, ErrTokenRevoked) && !stderrors.Is(err, ErrTokenNotFound) {
		t.Fatalf("admin refresh should be blocked after revoke, got %v", err)
	}
}

func TestAcquireRefreshLockIsSharedAcrossManagers(t *testing.T) {
	ctx := context.Background()
	c := newMemoryCache(t)
	policy := SessionPolicy{MaxDevices: 1, TokenTTL: time.Hour, RefreshTTL: 24 * time.Hour, Renewable: true}
	m1 := newTestManager(t, c, policy).(*manager)
	m2 := newTestManager(t, c, policy).(*manager)
	originalTTL := refreshLockTTL
	refreshLockTTL = 20 * time.Millisecond
	t.Cleanup(func() {
		refreshLockTTL = originalTTL
	})

	release, err := m1.acquireRefreshLock(ctx, "shared-hash")
	if err != nil {
		t.Fatalf("acquire first refresh lock: %v", err)
	}

	if _, err := m2.acquireRefreshLock(ctx, "shared-hash"); !stderrors.Is(err, ErrTokenNotFound) {
		t.Fatalf("expected second manager to be rejected, got %v", err)
	}

	release()
	if _, err := m2.acquireRefreshLock(ctx, "shared-hash"); !stderrors.Is(err, ErrTokenNotFound) {
		t.Fatalf("expected no-op release to keep lock until ttl, got %v", err)
	}

	time.Sleep(refreshLockTTL + 10*time.Millisecond)

	release2, err := m2.acquireRefreshLock(ctx, "shared-hash")
	if err != nil {
		t.Fatalf("acquire refresh lock after release: %v", err)
	}
	release2()
}
