package auth

import (
	"context"
	"time"

	"github.com/tokmz/qi/pkg/cache"
)

// UserType 表示用户类型，用于区分前后台用户。
type UserType string

const (
	// UserTypeAdmin 后台管理员用户。
	UserTypeAdmin UserType = "admin"
	// UserTypeMember 前台普通用户。
	UserTypeMember UserType = "member"
)

// Platform 表示登录来源平台，为可扩展的字符串类型。
type Platform string

const (
	// PlatformWeb Web 端平台。
	PlatformWeb Platform = "web"
	// PlatformMobile 移动端平台。
	PlatformMobile Platform = "mobile"
	// PlatformDesktop 桌面端平台。
	PlatformDesktop Platform = "desktop"
)

// SessionPolicy 描述单个平台的会话行为约束，支持运行时热更新。
type SessionPolicy struct {
	// MaxDevices 该平台允许同时在线的最大设备数，0 或负数表示不限制。
	MaxDevices int
	// TokenTTL Access Token 存活时长（典型值：15m ~ 2h）。
	TokenTTL time.Duration
	// RefreshTTL Refresh Token 存活时长（典型值：7d ~ 30d），必须大于 TokenTTL。
	RefreshTTL time.Duration
	// Renewable 是否允许使用 Refresh Token 续期。
	Renewable bool
}

// Config 是创建 Manager 时的顶层配置，仅在 New() 时传入一次。
type Config struct {
	// SigningKey HMAC-SHA256 密钥，长度必须 >= 32 字节。
	// 使用 []byte 避免密钥以 string 形式长期驻留在内存中（不可 GC 归零）。
	SigningKey []byte
	// Issuer JWT iss 字段，如 "xujing"。
	Issuer string
	// ClockSkew 时钟偏差容忍量，用于 JWT 过期校验（典型值：5s）。
	ClockSkew time.Duration
	// Policies 各平台的初始会话策略，可在运行时通过 SetPolicy 修改。
	Policies map[Platform]SessionPolicy
	// Cache qi/pkg/cache 实例，用于黑名单、会话和设备列表存储（必填）。
	Cache cache.Cache
}

// IssueParams 是签发 token 时的输入参数。
type IssueParams struct {
	UserID    string
	UserType  UserType // 用户类型：admin（后台）或 member（前台）
	Platform  Platform
	DeviceID  string
	Roles     []string
	UserAgent string
}

// RevokeRequest 描述吊销请求，支持按 JTI 或按会话吊销。
type RevokeRequest struct {
	JTI      string
	UserID   string
	UserType UserType
	Platform Platform
	DeviceID string
}

// TokenPair 是 Issue / Refresh 的返回值，包含 token 对及元数据。
type TokenPair struct {
	// AccessToken 已签名的 JWT 字符串。
	AccessToken string
	// RefreshToken 不透明的随机字符串。
	RefreshToken string
	// AccessExpiry Access Token 过期时刻（UTC）。
	AccessExpiry time.Time
	// RefreshExpiry Refresh Token 过期时刻（UTC）。
	RefreshExpiry time.Time
	// DeviceID 本次登录的设备唯一标识。
	DeviceID string
	// Platform 登录平台。
	Platform Platform
}

// DeviceSession 是存储在 cache 中的 Refresh Token 会话记录。
type DeviceSession struct {
	// RefreshTokenHash Refresh Token 的 HMAC-SHA256 摘要（hex），不存明文。
	RefreshTokenHash string `json:"refresh_token_hash"`
	// UserID 用户唯一标识。
	UserID string `json:"user_id"`
	// UserType 用户类型（admin/member）。
	UserType UserType `json:"user_type"`
	// Platform 登录平台。
	Platform Platform `json:"platform"`
	// DeviceID 设备唯一标识。
	DeviceID string `json:"device_id"`
	// IssuedAt 会话签发时刻。
	IssuedAt time.Time `json:"issued_at"`
	// LastRefreshAt 最近一次刷新时刻。
	LastRefreshAt time.Time `json:"last_refresh_at"`
	// UserAgent 客户端 UA，便于管理员审计。
	UserAgent string `json:"user_agent,omitempty"`
	// LastJTI 最近一次 Access Token 的 jti。
	LastJTI string `json:"last_jti,omitempty"`
	// LastAccessExpiry 最近一次 Access Token 的过期时间，用于精确计算吊销标记 TTL。
	LastAccessExpiry time.Time `json:"last_access_expiry,omitempty"`
	// Roles 用户角色列表，Refresh 时用于重新签发 Access Token。
	Roles []string `json:"roles"`
}

// RefreshRef 为 refresh token hash 到会话的反查索引。
type RefreshRef struct {
	UserID   string   `json:"user_id"`
	UserType UserType `json:"user_type"`
	Platform Platform `json:"platform"`
	DeviceID string   `json:"device_id"`
}

// Store 是会话状态存储抽象。
type Store interface {
	SaveSession(ctx context.Context, session DeviceSession, policy SessionPolicy) ([]DeviceSession, error)
	GetSession(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string) (DeviceSession, error)
	ListSessions(ctx context.Context, userID string, userType UserType, platform Platform) ([]DeviceSession, error)
	DeleteSession(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string, policy SessionPolicy) error

	SetRefreshRef(ctx context.Context, refreshHash string, ref RefreshRef, ttl time.Duration) error
	GetRefreshRef(ctx context.Context, refreshHash string) (RefreshRef, error)
	DeleteRefreshRef(ctx context.Context, refreshHash string) error
	// N-M1 修复：移除 RotateRefreshRef，旋转逻辑由 manager 直接调用
	// SetRefreshRef + DeleteRefreshRef 实现，接口不再暴露死代码方法。
}

// Revocation 是吊销状态存储抽象。
type Revocation interface {
	RevokeJTI(ctx context.Context, jti string, ttl time.Duration) error
	IsJTIRevoked(ctx context.Context, jti string) (bool, error)
	RevokeSession(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string, ttl time.Duration) error
	IsSessionRevoked(ctx context.Context, userID string, userType UserType, platform Platform, deviceID string) (bool, error)
}

// Manager 是认证领域核心能力边界。
type Manager interface {
	Issue(ctx context.Context, params IssueParams) (TokenPair, error)
	VerifyAccessToken(ctx context.Context, token string) (*Claims, error)
	Refresh(ctx context.Context, refreshToken string) (TokenPair, error)
	Revoke(ctx context.Context, req RevokeRequest) error
	ListSessions(ctx context.Context, userID string, userType UserType, platform Platform) ([]DeviceSession, error)

	SetPolicy(platform Platform, policy SessionPolicy) error
	SetPolicies(policies map[Platform]SessionPolicy) error
	Policy(platform Platform) (SessionPolicy, bool)
}
