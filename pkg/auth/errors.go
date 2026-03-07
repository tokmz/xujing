package auth

import stderrors "errors"

// 包级哨兵错误，均可通过 errors.Is 进行匹配。
var (
	// ErrWeakSigningKey 表示 signing key 长度不足 32 字节。
	ErrWeakSigningKey = stderrors.New("signing key too weak: must be at least 32 bytes")
	// ErrMissingCache 表示 Config.Cache 为 nil。
	ErrMissingCache = stderrors.New("cache is required")
	// ErrPolicyNotFound 表示指定平台没有配置会话策略。
	ErrPolicyNotFound = stderrors.New("session policy not found for platform")
	// ErrInvalidPolicy 表示平台策略配置不合法（如 TokenTTL=0 或 RefreshTTL <= TokenTTL）。
	ErrInvalidPolicy = stderrors.New("invalid session policy")
	// ErrTokenInvalid 表示 token 格式错误或签名不合法。
	ErrTokenInvalid = stderrors.New("token is invalid")
	// ErrTokenExpired 表示 token 已过期（超出 ClockSkew 容忍范围）。
	ErrTokenExpired = stderrors.New("token has expired")
	// ErrTokenRevoked 表示 token 已被主动吊销（存在于黑名单）。
	ErrTokenRevoked = stderrors.New("token has been revoked")
	// ErrTokenNotFound 表示 Refresh Token 不存在或已被消费（防重放触发）。
	ErrTokenNotFound = stderrors.New("refresh token not found or already consumed")
	// ErrTokenTypeMismatch 表示 token 类型不匹配（如用 Refresh Token 调用 Verify）。
	ErrTokenTypeMismatch = stderrors.New("token type mismatch")
	// ErrMaxDevicesReached 用于防御性编程，正常流程踢出后不应出现。
	ErrMaxDevicesReached = stderrors.New("max devices reached")
	// ErrRefreshDisabled 表示平台禁止 refresh。
	ErrRefreshDisabled = stderrors.New("refresh is disabled for this platform")
	// ErrInvalidIssueParams 表示签发参数不合法。
	ErrInvalidIssueParams = stderrors.New("invalid issue params")
)
