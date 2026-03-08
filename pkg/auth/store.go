package auth

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/tokmz/qi/pkg/cache"
)

// key 格式约定（前缀隔离，避免与其他业务 key 冲突）：
//
//	auth:session:{enc(userType)}:{enc(userID)}:{enc(platform)}:{enc(deviceID)} → DeviceSession（JSON）
//	auth:device_list:{enc(userType)}:{enc(userID)}:{enc(platform)}              → []string（deviceID 列表，JSON）
//	auth:refresh_ref:{hash}                                      → RefreshRef（JSON）
//
// N-H1 修复：userType、userID、platform 与 deviceID 经 url.PathEscape 转义后再拼接，
// 防止字段值中含 `:` 导致 key 解析歧义和会话键冲突。

const (
	keyPrefixSession    = "auth:session:"
	keyPrefixDeviceList = "auth:device_list:"
	keyPrefixRefreshRef = "auth:refresh_ref:"
)

type cacheStore struct {
	c  cache.Cache
	mu sync.RWMutex
}

type sessionSnapshot struct {
	found   bool
	session DeviceSession
	ttl     time.Duration
}

func newCacheStore(c cache.Cache) Store {
	return &cacheStore{c: c}
}

// ─── key helpers ───────────────────────────────────────────────────────────

// enc 对字段值做 URL path 转义，`:` → `%3A`，保证拼接后无歧义。
func enc(s string) string {
	return url.PathEscape(s)
}

func sessionKey(userType UserType, userID string, platform Platform, deviceID string) string {
	return fmt.Sprintf("%s%s:%s:%s:%s", keyPrefixSession, enc(string(userType)), enc(userID), enc(string(platform)), enc(deviceID))
}

func deviceListKey(userType UserType, userID string, platform Platform) string {
	return fmt.Sprintf("%s%s:%s:%s", keyPrefixDeviceList, enc(string(userType)), enc(userID), enc(string(platform)))
}

func refreshRefKey(hash string) string {
	return keyPrefixRefreshRef + hash
}

// ─── Store 实现 ────────────────────────────────────────────────────────────

// SaveSession 保存会话，若超出 MaxDevices 限制则踢出最旧的设备并返回被踢出的会话列表。
//
// N-L3 修复：踢旧设备时只删除会话 key，不调用完整的 DeleteSession，
// 避免每踢一个设备就触发额外的 loadDeviceList + saveDeviceList，产生写放大。
// device_list 的更新统一由 SaveSession 自身在步骤 4-5 完成。
//
// KICK-1 修复：返回被踢设备的完整会话信息（含 RefreshTokenHash），
// 供 Issue 调用方写入吊销标记，确保被踢设备的 AccessToken 立即失效。
func (s *cacheStore) SaveSession(ctx context.Context, session DeviceSession, policy SessionPolicy) ([]DeviceSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	originalDevices, err := s.loadDeviceList(ctx, session.UserID, session.UserType, session.Platform)
	if err != nil {
		return nil, err
	}

	currentSnapshot, err := s.snapshotSessionNoLock(ctx, session.UserID, session.UserType, session.Platform, session.DeviceID)
	if err != nil {
		return nil, err
	}

	var kicked []DeviceSession
	var kickedSnapshots []sessionSnapshot

	// 1. 读取当前设备列表。
	devices := removeDevice(originalDevices, session.DeviceID)

	// 3. 超出限制时踢出最旧的设备（列表头部 = 最旧）。
	if policy.MaxDevices > 0 && len(devices) >= policy.MaxDevices {
		excess := len(devices) - policy.MaxDevices + 1
		for i := 0; i < excess; i++ {
			old := devices[i]
			snapshot, snapshotErr := s.snapshotSessionNoLock(ctx, session.UserID, session.UserType, session.Platform, old)
			if snapshotErr != nil {
				return nil, snapshotErr
			}
			if snapshot.found {
				kicked = append(kicked, snapshot.session)
				kickedSnapshots = append(kickedSnapshots, snapshot)
			}
		}
		devices = devices[excess:]
	}

	// 4. 追加当前设备到列表尾部。
	devices = append(devices, session.DeviceID)

	// 5. 持久化会话实体。
	data, err := json.Marshal(session)
	if err != nil {
		return nil, fmt.Errorf("auth.SaveSession marshal: %w", err)
	}
	if err := s.c.Set(ctx, sessionKey(session.UserType, session.UserID, session.Platform, session.DeviceID), data, policy.RefreshTTL); err != nil {
		return nil, fmt.Errorf("auth.SaveSession set: %w", err)
	}

	// 6. 持久化设备列表，TTL = RefreshTTL + 1h 缓冲。
	listTTL := policy.RefreshTTL + time.Hour
	if err := s.saveDeviceList(ctx, session.UserID, session.UserType, session.Platform, devices, listTTL); err != nil {
		if rollbackErr := s.rollbackSaveSessionNoLock(ctx, session, currentSnapshot, kickedSnapshots, originalDevices, listTTL); rollbackErr != nil {
			return nil, fmt.Errorf("auth.SaveSession saveDeviceList: %w; rollback: %v", err, rollbackErr)
		}
		return nil, err
	}

	for _, snapshot := range kickedSnapshots {
		if err := s.c.Delete(ctx, sessionKey(snapshot.session.UserType, snapshot.session.UserID, snapshot.session.Platform, snapshot.session.DeviceID)); err != nil && !errors.Is(err, cache.ErrCacheNotFound) {
			if rollbackErr := s.rollbackSaveSessionNoLock(ctx, session, currentSnapshot, kickedSnapshots, originalDevices, listTTL); rollbackErr != nil {
				return nil, fmt.Errorf("auth.SaveSession delete kicked session: %w; rollback: %v", err, rollbackErr)
			}
			return nil, fmt.Errorf("auth.SaveSession delete kicked session: %w", err)
		}
	}

	return kicked, nil
}

// GetSession 读取单个会话，key 不存在时返回 ErrTokenNotFound。
func (s *cacheStore) GetSession(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string) (DeviceSession, error) {
	return s.getSessionNoLock(ctx, userID, userType, platform, deviceID)
}

// getSessionNoLock 不加锁读取单个会话，供已持有锁的调用方使用。
func (s *cacheStore) getSessionNoLock(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string) (DeviceSession, error) {
	var raw []byte
	if err := s.c.Get(ctx, sessionKey(userType, userID, platform, deviceID), &raw); err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return DeviceSession{}, ErrTokenNotFound
		}
		return DeviceSession{}, fmt.Errorf("auth.GetSession: %w", err)
	}
	var sess DeviceSession
	if err := json.Unmarshal(raw, &sess); err != nil {
		return DeviceSession{}, fmt.Errorf("auth.GetSession unmarshal: %w", err)
	}
	return sess, nil
}

// ListSessions 返回某用户在指定平台上所有活跃会话。
func (s *cacheStore) ListSessions(ctx context.Context, userID string, userType UserType, platform Platform) ([]DeviceSession, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	devices, err := s.loadDeviceList(ctx, userID, userType, platform)
	if err != nil {
		return nil, err
	}
	sessions := make([]DeviceSession, 0, len(devices))
	for _, did := range devices {
		sess, err := s.getSessionNoLock(ctx, userID, userType, platform, did)
		if err != nil {
			continue // 会话已过期，跳过。
		}
		sessions = append(sessions, sess)
	}
	return sessions, nil
}

// DeleteSession 删除单个会话并从设备列表中移除。
func (s *cacheStore) DeleteSession(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string, policy SessionPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 删除会话 key。
	if err := s.c.Delete(ctx, sessionKey(userType, userID, platform, deviceID)); err != nil {
		// M-1 修复：key 已自然过期时 Delete 返回 ErrCacheNotFound，视为成功。
		if !errors.Is(err, cache.ErrCacheNotFound) {
			return fmt.Errorf("auth.DeleteSession: %w", err)
		}
	}
	// 从设备列表移除。
	devices, err := s.loadDeviceList(ctx, userID, userType, platform)
	if err != nil {
		return err
	}
	devices = removeDevice(devices, deviceID)
	if len(devices) == 0 {
		_ = s.c.Delete(ctx, deviceListKey(userType, userID, platform))
		return nil
	}
	listTTL := policy.RefreshTTL + time.Hour
	return s.saveDeviceList(ctx, userID, userType, platform, devices, listTTL)
}

// SetRefreshRef 建立 refreshHash → RefreshRef 索引。
func (s *cacheStore) SetRefreshRef(ctx context.Context, refreshHash string, ref RefreshRef, ttl time.Duration) error {
	data, err := json.Marshal(ref)
	if err != nil {
		return fmt.Errorf("auth.SetRefreshRef marshal: %w", err)
	}
	return s.c.Set(ctx, refreshRefKey(refreshHash), data, ttl)
}

// GetRefreshRef 查询 refreshHash 对应的 RefreshRef。
func (s *cacheStore) GetRefreshRef(ctx context.Context, refreshHash string) (RefreshRef, error) {
	var raw []byte
	if err := s.c.Get(ctx, refreshRefKey(refreshHash), &raw); err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return RefreshRef{}, ErrTokenNotFound
		}
		return RefreshRef{}, fmt.Errorf("auth.GetRefreshRef: %w", err)
	}
	var ref RefreshRef
	if err := json.Unmarshal(raw, &ref); err != nil {
		return RefreshRef{}, fmt.Errorf("auth.GetRefreshRef unmarshal: %w", err)
	}
	return ref, nil
}

// DeleteRefreshRef 删除 refreshHash 索引。
// 由上层在刷新成功、回滚或会话吊销时显式调用。
func (s *cacheStore) DeleteRefreshRef(ctx context.Context, refreshHash string) error {
	return s.c.Delete(ctx, refreshRefKey(refreshHash))
}

// ─── 内部辅助 ──────────────────────────────────────────────────────────────

func (s *cacheStore) loadDeviceList(ctx context.Context, userID string, userType UserType, platform Platform) ([]string, error) {
	var raw []byte
	err := s.c.Get(ctx, deviceListKey(userType, userID, platform), &raw)
	if err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("auth.loadDeviceList: %w", err)
	}
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		return nil, fmt.Errorf("auth.loadDeviceList unmarshal: %w", err)
	}
	return list, nil
}

func (s *cacheStore) saveDeviceList(ctx context.Context, userID string, userType UserType, platform Platform, devices []string, ttl time.Duration) error {
	data, err := json.Marshal(devices)
	if err != nil {
		return fmt.Errorf("auth.saveDeviceList marshal: %w", err)
	}
	return s.c.Set(ctx, deviceListKey(userType, userID, platform), data, ttl)
}

func (s *cacheStore) snapshotSessionNoLock(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string) (sessionSnapshot, error) {
	sess, err := s.getSessionNoLock(ctx, userID, userType, platform, deviceID)
	if err != nil {
		if errors.Is(err, ErrTokenNotFound) {
			return sessionSnapshot{}, nil
		}
		return sessionSnapshot{}, err
	}

	ttl, err := s.c.TTL(ctx, sessionKey(userType, userID, platform, deviceID))
	if err != nil {
		if errors.Is(err, cache.ErrCacheNotFound) || errors.Is(err, cache.ErrCacheExpired) {
			return sessionSnapshot{}, nil
		}
		return sessionSnapshot{}, fmt.Errorf("auth.snapshotSession TTL: %w", err)
	}
	if ttl <= 0 {
		ttl = time.Second
	}

	return sessionSnapshot{
		found:   true,
		session: sess,
		ttl:     ttl,
	}, nil
}

func (s *cacheStore) restoreSessionSnapshotNoLock(ctx context.Context, snapshot sessionSnapshot) error {
	if !snapshot.found {
		return nil
	}

	data, err := json.Marshal(snapshot.session)
	if err != nil {
		return fmt.Errorf("auth.restoreSessionSnapshot marshal: %w", err)
	}
	if err := s.c.Set(ctx, sessionKey(snapshot.session.UserType, snapshot.session.UserID, snapshot.session.Platform, snapshot.session.DeviceID), data, snapshot.ttl); err != nil {
		return fmt.Errorf("auth.restoreSessionSnapshot set: %w", err)
	}
	return nil
}

func (s *cacheStore) rollbackSaveSessionNoLock(ctx context.Context, session DeviceSession, currentSnapshot sessionSnapshot, kickedSnapshots []sessionSnapshot, originalDevices []string, listTTL time.Duration) error {
	var rollbackErr error

	if currentSnapshot.found {
		rollbackErr = errors.Join(rollbackErr, s.restoreSessionSnapshotNoLock(ctx, currentSnapshot))
	} else {
		if err := s.c.Delete(ctx, sessionKey(session.UserType, session.UserID, session.Platform, session.DeviceID)); err != nil && !errors.Is(err, cache.ErrCacheNotFound) {
			rollbackErr = errors.Join(rollbackErr, fmt.Errorf("auth.rollbackSaveSession delete current session: %w", err))
		}
	}

	for _, snapshot := range kickedSnapshots {
		rollbackErr = errors.Join(rollbackErr, s.restoreSessionSnapshotNoLock(ctx, snapshot))
	}

	if len(originalDevices) == 0 {
		if err := s.c.Delete(ctx, deviceListKey(session.UserType, session.UserID, session.Platform)); err != nil && !errors.Is(err, cache.ErrCacheNotFound) {
			rollbackErr = errors.Join(rollbackErr, fmt.Errorf("auth.rollbackSaveSession delete device list: %w", err))
		}
		return rollbackErr
	}

	if err := s.saveDeviceList(ctx, session.UserID, session.UserType, session.Platform, originalDevices, listTTL); err != nil {
		rollbackErr = errors.Join(rollbackErr, fmt.Errorf("auth.rollbackSaveSession restore device list: %w", err))
	}

	return rollbackErr
}

// removeDevice 从设备列表中移除指定 deviceID，分配独立底层数组。
func removeDevice(devices []string, deviceID string) []string {
	result := make([]string, 0, len(devices))
	for _, d := range devices {
		if d != deviceID {
			result = append(result, d)
		}
	}
	return result
}
