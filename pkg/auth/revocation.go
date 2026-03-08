package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/tokmz/qi/pkg/cache"
)

// 吊销 key 格式：
//
//	auth:revoke:jti:{jti}                         → "1"（Access Token 黑名单）
//	auth:revoke:session:{userType}:{userID}:{platform}:{did} → "1"（会话级吊销）

const (
	keyPrefixRevokeJTI     = "auth:revoke:jti:"
	keyPrefixRevokeSession = "auth:revoke:session:"
)

type cacheRevocation struct {
	c cache.Cache
}

func newCacheRevocation(c cache.Cache) Revocation {
	return &cacheRevocation{c: c}
}

// RevokeJTI 将单个 JTI 写入黑名单，TTL 与 Access Token 剩余有效期对齐。
// L-5 说明：JTI 由 uuid.NewString() 生成，格式固定为十六进制+连字符，
// 无需 enc() 转义。若未来改为外部传入，需补充转义。
func (r *cacheRevocation) RevokeJTI(ctx context.Context, jti string, ttl time.Duration) error {
	key := keyPrefixRevokeJTI + jti
	if err := r.c.Set(ctx, key, []byte("1"), ttl); err != nil {
		return fmt.Errorf("auth.RevokeJTI: %w", err)
	}
	return nil
}

// IsJTIRevoked 检查 JTI 是否存在于黑名单。
func (r *cacheRevocation) IsJTIRevoked(ctx context.Context, jti string) (bool, error) {
	ok, err := r.c.Exists(ctx, keyPrefixRevokeJTI+jti)
	if err != nil {
		return false, fmt.Errorf("auth.IsJTIRevoked: %w", err)
	}
	return ok, nil
}

// RevokeSession 按会话粒度吊销，TTL 与 Access Token 有效期对齐。
func (r *cacheRevocation) RevokeSession(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string, ttl time.Duration) error {
	key := fmt.Sprintf("%s%s:%s:%s:%s", keyPrefixRevokeSession, enc(string(userType)), enc(userID), enc(string(platform)), enc(deviceID))
	if err := r.c.Set(ctx, key, []byte("1"), ttl); err != nil {
		return fmt.Errorf("auth.RevokeSession: %w", err)
	}
	return nil
}

// IsSessionRevoked 检查会话是否已被吊销。
//
// N-L1 修复：cache.Cache.Exists 语义为 key 不存在时返回 (false, nil)，
// 不会返回 ErrCacheNotFound，原有的特殊处理逻辑会掩盖真实错误导致已吊销 token 通过校验。
// 现改为：任何 err != nil 均向上传播，由调用方决策。
func (r *cacheRevocation) IsSessionRevoked(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string) (bool, error) {
	key := fmt.Sprintf("%s%s:%s:%s:%s", keyPrefixRevokeSession, enc(string(userType)), enc(userID), enc(string(platform)), enc(deviceID))
	ok, err := r.c.Exists(ctx, key)
	if err != nil {
		return false, fmt.Errorf("auth.IsSessionRevoked: %w", err)
	}
	return ok, nil
}
