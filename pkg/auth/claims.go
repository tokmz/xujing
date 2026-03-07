package auth

import "github.com/golang-jwt/jwt/v5"

// Claims 是 JWT 的自定义负载，嵌入标准 RegisteredClaims。
// 不存储密码、手机号等敏感信息，遵循最小化原则。
//
// L-2 说明：UserID 与 RegisteredClaims.Subject 均写入同一个 userID 值。
// Subject 是 JWT 标准字段（iss/sub/aud/…），供通用 JWT 库及审计工具使用；
// UserID（json:"uid"）是业务语义别名，供应用层代码直接读取，避免通过
// RegisteredClaims.Subject 的字符串二次解析。两者始终保持一致，不应单独修改其一。
type Claims struct {
	jwt.RegisteredClaims

	// UserID 用户唯一标识，镜像 RegisteredClaims.Subject（见上方说明）。
	UserID string `json:"uid"`
	// UserType 用户类型（admin/member），用于区分前后台用户。
	UserType UserType `json:"utype"`
	// Platform 登录平台。
	Platform Platform `json:"plt"`
	// DeviceID 设备唯一标识（UUID v4，签发时生成）。
	DeviceID string `json:"did"`
	// Roles 用户角色列表，与 Rules 中间件的主体列表直接对应。
	Roles []string `json:"roles"`
	// TokenType 固定为 "access"，防止 Refresh Token 被当作 Access Token 使用。
	TokenType string `json:"typ"`
}
