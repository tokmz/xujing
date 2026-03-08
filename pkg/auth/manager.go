package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/tokmz/qi/pkg/cache"
)

const (
	// maxUserAgentLen UserAgent 最大允许 rune 数（按 Unicode 码点截断，非字节数）。
	maxUserAgentLen = 512
	// maxDeviceIDLen DeviceID 最大允许长度（字节）。
	maxDeviceIDLen = 128
	// maxUserIDLen UserID 最大允许长度（字节）。
	maxUserIDLen = 128
)

const keyPrefixRefreshLock = "auth:refresh_lock:"

var refreshLockTTL = 30 * time.Second

// ─── 策略管理 ──────────────────────────────────────────────────────────────

// SetPolicy 运行时热更新单个平台策略，无需重启服务。
// N-L2 修复：写入前校验 TTL 合法性，与 New() 保持一致。
func (m *manager) SetPolicy(platform Platform, policy SessionPolicy) error {
	if policy.TokenTTL <= 0 {
		return fmt.Errorf("%w: platform=%s TokenTTL must be > 0", ErrInvalidPolicy, platform)
	}
	if policy.RefreshTTL <= policy.TokenTTL {
		return fmt.Errorf("%w: platform=%s RefreshTTL must be > TokenTTL", ErrInvalidPolicy, platform)
	}
	// N-L7 修复：MaxDevices 负值规范化为 0（语义：不限制）。
	if policy.MaxDevices < 0 {
		policy.MaxDevices = 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policies[platform] = policy
	return nil
}

// SetPolicies 批量替换所有平台策略。
// N-L2 修复：写入前逐一校验 TTL 合法性。
func (m *manager) SetPolicies(policies map[Platform]SessionPolicy) error {
	for platform, sp := range policies {
		if sp.TokenTTL <= 0 {
			return fmt.Errorf("%w: platform=%s TokenTTL must be > 0", ErrInvalidPolicy, platform)
		}
		if sp.RefreshTTL <= sp.TokenTTL {
			return fmt.Errorf("%w: platform=%s RefreshTTL must be > TokenTTL", ErrInvalidPolicy, platform)
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	newPolicies := make(map[Platform]SessionPolicy, len(policies))
	for p, sp := range policies {
		// N-L7 修复：MaxDevices 负值规范化为 0（语义：不限制）。
		if sp.MaxDevices < 0 {
			sp.MaxDevices = 0
		}
		newPolicies[p] = sp
	}
	m.policies = newPolicies
	return nil
}

// Policy 查询指定平台策略，第二个返回值表示是否存在。
func (m *manager) Policy(platform Platform) (SessionPolicy, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	sp, ok := m.policies[platform]
	return sp, ok
}

func (m *manager) policy(platform Platform) (SessionPolicy, error) {
	sp, ok := m.Policy(platform)
	if !ok {
		return SessionPolicy{}, fmt.Errorf("%w: %s", ErrPolicyNotFound, platform)
	}
	return sp, nil
}

// maxTokenTTL 遍历所有平台策略，返回最大 TokenTTL。
// C-1 修复：JTI-only 吊销时无法得知 token 所属平台，取最大值保证黑名单覆盖所有场景。
func (m *manager) maxTokenTTL() time.Duration {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var max time.Duration
	for _, sp := range m.policies {
		if sp.TokenTTL > max {
			max = sp.TokenTTL
		}
	}
	return max
}

// ─── Issue ─────────────────────────────────────────────────────────────────

// Issue 签发 Access + Refresh Token 对，同时持久化会话。
func (m *manager) Issue(ctx context.Context, params IssueParams) (TokenPair, error) {
	if params.UserID == "" || params.Platform == "" {
		return TokenPair{}, ErrInvalidIssueParams
	}

	// 默认用户类型为 member（前台用户）
	if params.UserType == "" {
		params.UserType = UserTypeMember
	}

	// 验证用户类型合法性
	if params.UserType != UserTypeAdmin && params.UserType != UserTypeMember {
		return TokenPair{}, fmt.Errorf("%w: invalid UserType", ErrInvalidIssueParams)
	}

	// N-L4 修复：对客户端可控字段做长度上限校验，防止超大值写入 cache。
	if len(params.UserID) > maxUserIDLen {
		return TokenPair{}, fmt.Errorf("%w: UserID exceeds %d bytes", ErrInvalidIssueParams, maxUserIDLen)
	}
	if len(params.DeviceID) > maxDeviceIDLen {
		return TokenPair{}, fmt.Errorf("%w: DeviceID exceeds %d bytes", ErrInvalidIssueParams, maxDeviceIDLen)
	}
	if len(params.UserAgent) > maxUserAgentLen {
		// L-3 修复：按 rune 截断，避免在多字节 UTF-8 字符中间切割产生非法字符串。
		runes := []rune(params.UserAgent)
		if len(runes) > maxUserAgentLen {
			runes = runes[:maxUserAgentLen]
		}
		params.UserAgent = string(runes)
	}

	sp, err := m.policy(params.Platform)
	if err != nil {
		return TokenPair{}, err
	}

	deviceID := params.DeviceID
	if deviceID == "" {
		deviceID = uuid.NewString()
	}

	now := time.Now().UTC()
	jti := uuid.NewString()

	claims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.cfg.Issuer,
			Subject:   params.UserID,
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(sp.TokenTTL)),
		},
		UserID:    params.UserID,
		UserType:  params.UserType,
		Platform:  params.Platform,
		DeviceID:  deviceID,
		Roles:     params.Roles,
		TokenType: "access",
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.cfg.SigningKey)
	if err != nil {
		return TokenPair{}, fmt.Errorf("auth.Issue sign: %w", err)
	}

	rawRefresh, refreshHash, err := m.genRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}

	// H-2 修复：先写 RefreshRef，再写 Session；SaveSession 失败时补偿删除 RefreshRef。
	session := DeviceSession{
		RefreshTokenHash: refreshHash,
		UserID:           params.UserID,
		UserType:         params.UserType,
		Platform:         params.Platform,
		DeviceID:         deviceID,
		IssuedAt:         now,
		LastRefreshAt:    now,
		UserAgent:        params.UserAgent,
		LastJTI:          jti,
		LastAccessExpiry: now.Add(sp.TokenTTL),
		Roles:            params.Roles,
	}

	ref := RefreshRef{
		UserID:   params.UserID,
		UserType: params.UserType,
		Platform: params.Platform,
		DeviceID: deviceID,
	}

	if err := m.store.SetRefreshRef(ctx, refreshHash, ref, sp.RefreshTTL); err != nil {
		return TokenPair{}, fmt.Errorf("auth.Issue SetRefreshRef: %w", err)
	}

	// KICK-1 修复：SaveSession 返回被踢设备列表，对其写入吊销标记确保 AccessToken 立即失效。
	kicked, err := m.store.SaveSession(ctx, session, sp)
	if err != nil {
		if delErr := m.store.DeleteRefreshRef(ctx, refreshHash); delErr != nil {
			return TokenPair{}, fmt.Errorf("auth.Issue SaveSession: %w; compensate DeleteRefreshRef: %v", err, delErr)
		}
		return TokenPair{}, fmt.Errorf("auth.Issue SaveSession: %w", err)
	}

	for _, k := range kicked {
		ttl := m.accessTokenTTL(now, k.LastAccessExpiry, sp.TokenTTL)
		_ = m.rev.RevokeSession(ctx, k.UserID, k.UserType, k.Platform, k.DeviceID, ttl)
		if k.RefreshTokenHash != "" {
			_ = m.store.DeleteRefreshRef(ctx, k.RefreshTokenHash)
		}
	}

	return TokenPair{
		AccessToken:   accessToken,
		RefreshToken:  rawRefresh,
		AccessExpiry:  now.Add(sp.TokenTTL),
		RefreshExpiry: now.Add(sp.RefreshTTL),
		DeviceID:      deviceID,
		Platform:      params.Platform,
	}, nil
}

// ─── VerifyAccessToken ──────────────────────────────────────────────────────

func (m *manager) VerifyAccessToken(ctx context.Context, token string) (*Claims, error) {
	claims := &Claims{}

	_, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("%w: unexpected signing method", ErrTokenInvalid)
		}
		return m.cfg.SigningKey, nil
	},
		jwt.WithIssuer(m.cfg.Issuer),
		jwt.WithLeeway(m.cfg.ClockSkew),
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, fmt.Errorf("%w: %v", ErrTokenInvalid, err)
	}

	if claims.TokenType != "access" {
		return nil, ErrTokenTypeMismatch
	}

	// N-L10 修复：断言 UserID 与 Subject 一致，防止双写不一致。
	if claims.UserID != claims.RegisteredClaims.Subject {
		return nil, fmt.Errorf("%w: UserID/Subject mismatch", ErrTokenInvalid)
	}

	revoked, err := m.rev.IsJTIRevoked(ctx, claims.ID)
	if err != nil {
		return nil, fmt.Errorf("auth.VerifyAccessToken IsJTIRevoked: %w", err)
	}
	if revoked {
		return nil, ErrTokenRevoked
	}

	sessRevoked, err := m.rev.IsSessionRevoked(ctx, claims.UserID, claims.UserType, claims.Platform, claims.DeviceID)
	if err != nil {
		return nil, fmt.Errorf("auth.VerifyAccessToken IsSessionRevoked: %w", err)
	}
	if sessRevoked {
		return nil, ErrTokenRevoked
	}

	return claims, nil
}

// ─── Refresh ────────────────────────────────────────────────────────────────

// Refresh 使用 Refresh Token 换取新的 TokenPair（Refresh Token Rotation）。
//
// N-M2 修复：使用 sync.Map 对同一 refreshHash 加软锁，
// 保证并发请求中只有第一个能完成旋转，后续请求因旧 hash 已被删除而返回 ErrTokenNotFound。
// 操作顺序（H-1 修复保留）：先写新 RefreshRef → 再更新 Session → 最后删旧 RefreshRef。
func (m *manager) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	hash := m.hashToken(refreshToken)

	// N-M2：尝试对该 hash 加锁（LoadOrStore 原子操作）。
	if _, loaded := m.refreshMu.LoadOrStore(hash, struct{}{}); loaded {
		// 已有并发请求正在处理同一 token，拒绝重复消费。
		return TokenPair{}, ErrTokenNotFound
	}
	defer m.refreshMu.Delete(hash)

	releaseRefreshLock, err := m.acquireRefreshLock(ctx, hash)
	if err != nil {
		if errors.Is(err, ErrTokenNotFound) {
			return TokenPair{}, ErrTokenNotFound
		}
		return TokenPair{}, fmt.Errorf("auth.Refresh acquireRefreshLock: %w", err)
	}
	defer releaseRefreshLock()

	ref, err := m.store.GetRefreshRef(ctx, hash)
	if err != nil {
		if errors.Is(err, ErrTokenNotFound) {
			return TokenPair{}, ErrTokenNotFound
		}
		return TokenPair{}, fmt.Errorf("auth.Refresh GetRefreshRef: %w", err)
	}

	sp, err := m.policy(ref.Platform)
	if err != nil {
		return TokenPair{}, err
	}

	if !sp.Renewable {
		return TokenPair{}, ErrRefreshDisabled
	}

	sessRevoked, err := m.rev.IsSessionRevoked(ctx, ref.UserID, ref.UserType, ref.Platform, ref.DeviceID)
	if err != nil {
		return TokenPair{}, fmt.Errorf("auth.Refresh IsSessionRevoked: %w", err)
	}
	if sessRevoked {
		return TokenPair{}, ErrTokenRevoked
	}

	sess, err := m.store.GetSession(ctx, ref.UserID, ref.UserType, ref.Platform, ref.DeviceID)
	if err != nil {
		return TokenPair{}, fmt.Errorf("auth.Refresh GetSession: %w", err)
	}

	// ROT-1 修复：校验提交的 token hash 是否与会话中存储的一致，防止旧 token 重放。
	if sess.RefreshTokenHash != hash {
		return TokenPair{}, ErrTokenNotFound
	}

	now := time.Now().UTC()
	jti := uuid.NewString()

	claims := &Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.cfg.Issuer,
			Subject:   sess.UserID,
			ID:        jti,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(sp.TokenTTL)),
		},
		UserID:    sess.UserID,
		UserType:  sess.UserType,
		Platform:  ref.Platform,
		DeviceID:  ref.DeviceID,
		Roles:     sess.Roles,
		TokenType: "access",
	}

	accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.cfg.SigningKey)
	if err != nil {
		return TokenPair{}, fmt.Errorf("auth.Refresh sign: %w", err)
	}

	rawRefresh, newHash, err := m.genRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}

	newRef := RefreshRef{
		UserID:   ref.UserID,
		UserType: ref.UserType,
		Platform: ref.Platform,
		DeviceID: ref.DeviceID,
	}

	// H-1 步骤一：先写新 RefreshRef（旧 RefreshRef 仍存在）。
	if err := m.store.SetRefreshRef(ctx, newHash, newRef, sp.RefreshTTL); err != nil {
		return TokenPair{}, fmt.Errorf("auth.Refresh SetRefreshRef: %w", err)
	}

	// H-1 步骤二：更新会话元数据。
	oldHash := sess.RefreshTokenHash
	oldLastRefreshAt := sess.LastRefreshAt
	oldLastJTI := sess.LastJTI
	oldAccessExpiry := sess.LastAccessExpiry
	sess.RefreshTokenHash = newHash
	sess.LastRefreshAt = now
	sess.LastJTI = jti
	sess.LastAccessExpiry = now.Add(sp.TokenTTL)
	if _, err := m.store.SaveSession(ctx, sess, sp); err != nil {
		// M-2 修复：补偿删除 newHash，与 Issue 路径保持对称。
		_ = m.store.DeleteRefreshRef(ctx, newHash)
		return TokenPair{}, fmt.Errorf("auth.Refresh SaveSession: %w", err)
	}

	// H-1 步骤三：删除旧 RefreshRef。
	// ROT-2 修复：DeleteRefreshRef 失败时返回错误，防止旧 token 残留导致重放攻击。
	// 虽然 ROT-1 已在会话层校验 hash，但旧 ref 残留仍可能被利用（如会话被篡改）。
	if err := m.store.DeleteRefreshRef(ctx, oldHash); err != nil {
		sess.RefreshTokenHash = oldHash
		sess.LastRefreshAt = oldLastRefreshAt
		sess.LastJTI = oldLastJTI
		sess.LastAccessExpiry = oldAccessExpiry
		if _, rollbackErr := m.store.SaveSession(ctx, sess, sp); rollbackErr != nil {
			_ = m.store.DeleteRefreshRef(ctx, newHash)
			return TokenPair{}, fmt.Errorf("auth.Refresh DeleteRefreshRef: %w; rollback SaveSession: %v", err, rollbackErr)
		}
		_ = m.store.DeleteRefreshRef(ctx, newHash)
		return TokenPair{}, fmt.Errorf("auth.Refresh DeleteRefreshRef: %w", err)
	}

	return TokenPair{
		AccessToken:   accessToken,
		RefreshToken:  rawRefresh,
		AccessExpiry:  now.Add(sp.TokenTTL),
		RefreshExpiry: now.Add(sp.RefreshTTL),
		DeviceID:      ref.DeviceID,
		Platform:      ref.Platform,
	}, nil
}

// ─── Revoke ─────────────────────────────────────────────────────────────────

func (m *manager) Revoke(ctx context.Context, req RevokeRequest) error {
	// C-1 修复：JTI-only 吊销使用所有平台最大 TokenTTL，保证黑名单持续有效。
	if req.JTI != "" {
		ttl := m.maxTokenTTL()
		if ttl == 0 {
			ttl = 2 * time.Hour
		}
		if err := m.rev.RevokeJTI(ctx, req.JTI, ttl); err != nil {
			return fmt.Errorf("auth.Revoke RevokeJTI: %w", err)
		}
	}

	if req.UserID != "" && req.UserType != "" && req.Platform != "" && req.DeviceID != "" {
		sp, err := m.policy(req.Platform)
		if err != nil {
			return err
		}

		revokeTTL := sp.TokenTTL
		sess, getErr := m.store.GetSession(ctx, req.UserID, req.UserType, req.Platform, req.DeviceID)
		if getErr == nil && sess.RefreshTokenHash != "" {
			revokeTTL = m.accessTokenTTL(time.Now().UTC(), sess.LastAccessExpiry, sp.TokenTTL)
			// M-3 修复：DeleteRefreshRef 失败不中断吊销流程（会话吊销标记为主要防线），
			// 但须接收错误——旧 RefreshRef 残留时 Refresh 接口仍会被 IsSessionRevoked 拦截。
			_ = m.store.DeleteRefreshRef(ctx, sess.RefreshTokenHash)
		}

		if err := m.store.DeleteSession(ctx, req.UserID, req.UserType, req.Platform, req.DeviceID, sp); err != nil {
			if !errors.Is(err, cache.ErrCacheNotFound) && !errors.Is(err, ErrTokenNotFound) {
				return fmt.Errorf("auth.Revoke DeleteSession: %w", err)
			}
		}

		// L-4 修复：优先使用会话中记录的 AccessToken 剩余寿命，避免策略热更新后吊销提前失效。
		if err := m.rev.RevokeSession(ctx, req.UserID, req.UserType, req.Platform, req.DeviceID, revokeTTL); err != nil {
			return fmt.Errorf("auth.Revoke RevokeSession: %w", err)
		}
	}

	return nil
}

// ─── ListSessions ───────────────────────────────────────────────────────────

func (m *manager) ListSessions(ctx context.Context, userID string, userType UserType, platform Platform) ([]DeviceSession, error) {
	return m.store.ListSessions(ctx, userID, userType, platform)
}

// ─── 内部辅助 ─────────────────────────────────────────────────────────────

func (m *manager) genRefreshToken() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", fmt.Errorf("auth.genRefreshToken rand.Read: %w", err)
	}
	raw = hex.EncodeToString(b)
	hash = m.hashToken(raw)
	return raw, hash, nil
}

func (m *manager) hashToken(token string) string {
	mac := hmac.New(sha256.New, m.cfg.SigningKey)
	mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}

func (m *manager) acquireRefreshLock(ctx context.Context, refreshHash string) (func(), error) {
	key := keyPrefixRefreshLock + refreshHash
	count, err := m.cfg.Cache.Incr(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("cache incr: %w", err)
	}

	if count != 1 {
		if _, decrErr := m.cfg.Cache.Decr(ctx, key); decrErr != nil {
			return nil, fmt.Errorf("cache decr: %w", decrErr)
		}
		if expireErr := m.cfg.Cache.Expire(ctx, key, refreshLockTTL); expireErr != nil && !errors.Is(expireErr, cache.ErrCacheNotFound) {
			return nil, fmt.Errorf("cache expire after decr: %w", expireErr)
		}
		return nil, ErrTokenNotFound
	}

	if err := m.cfg.Cache.Expire(ctx, key, refreshLockTTL); err != nil {
		_ = m.cfg.Cache.Delete(ctx, key)
		return nil, fmt.Errorf("cache expire: %w", err)
	}

	// 不主动 Delete 锁：该锁没有 owner token / CAS 语义，若在 lease 过期后再手动删除，
	// 可能误删后续请求重新获取到的新锁。这里改为仅依赖 TTL 自然释放，优先保证安全性。
	return func() {
		// no-op
	}, nil
}

func (m *manager) accessTokenTTL(now time.Time, expiry time.Time, fallback time.Duration) time.Duration {
	if !expiry.IsZero() {
		ttl := expiry.Sub(now)
		if ttl > 0 {
			return ttl
		}
		return time.Second
	}
	if fallback > 0 {
		return fallback
	}
	return time.Second
}
