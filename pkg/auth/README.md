# pkg/auth

基于 JWT + Cache 的多平台多设备会话管理模块，提供 Access / Refresh Token 签发、校验、吊销及会话列表查询能力。

## 特性

- **双 Token 机制**：Access Token（短期 JWT）+ Refresh Token（不透明随机串），支持 Refresh Token Rotation
- **多平台隔离**：每个平台（`web` / `mobile` / `desktop` / 自定义）独立配置策略
- **多设备限制**：可按平台设置最大在线设备数，超限时自动踢出最旧设备（被踢设备的 Access Token 立即失效）
- **双重吊销**：支持 JTI 黑名单（Access Token 级）和会话级吊销（Refresh Token 级）
- **并发安全**：`sync.RWMutex` 保护策略读写，`sync.Map` 软锁处理单进程竞争；多实例下额外使用共享缓存租约锁与会话 hash 校验降低并发刷新风险
- **运行时热更新**：无需重启即可通过 `SetPolicy` / `SetPolicies` 更新平台策略
- **全局单例**：通过 `SetGlobal` / `MustGlobal` 管理进程级单例，适配依赖注入场景

## 快速开始

### 1. 安装依赖

```bash
go get github.com/tokmz/qi/pkg/cache
go get github.com/golang-jwt/jwt/v5
go get github.com/google/uuid
```

### 2. 初始化

```go
import (
    "time"
    "github.com/yourorg/yourapp/pkg/auth"
    "github.com/tokmz/qi/pkg/cache"
)

func initAuth(c cache.Cache) auth.Manager {
    m, err := auth.New(auth.Config{
        SigningKey: []byte("your-secret-key-at-least-32-bytes!!"),
        Issuer:    "xujing",
        ClockSkew: 5 * time.Second,
        Cache:     c,
        Policies: map[auth.Platform]auth.SessionPolicy{
            auth.PlatformWeb: {
                MaxDevices: 5,
                TokenTTL:   15 * time.Minute,
                RefreshTTL: 7 * 24 * time.Hour,
                Renewable:  true,
            },
            auth.PlatformMobile: {
                MaxDevices: 3,
                TokenTTL:   2 * time.Hour,
                RefreshTTL: 30 * 24 * time.Hour,
                Renewable:  true,
            },
        },
    })
    if err != nil {
        panic(err)
    }

    // 可选：注册为全局单例
    auth.SetGlobal(m)
    return m
}
```

### 3. 签发 Token

```go
pair, err := m.Issue(ctx, auth.IssueParams{
    UserID:    "user-123",
    UserType:  auth.UserTypeMember,
    Platform:  auth.PlatformWeb,
    DeviceID:  "device-abc",   // 留空则自动生成 UUID
    Roles:     []string{"admin", "editor"},
    UserAgent: r.UserAgent(),
})
if err != nil {
    // 处理错误
}

// pair.AccessToken   → 下发给客户端的 JWT
// pair.RefreshToken  → 下发给客户端的不透明 Refresh Token
// pair.AccessExpiry  → Access Token 过期时刻
// pair.RefreshExpiry → Refresh Token 过期时刻
// pair.DeviceID      → 本次登录的设备 ID
```

### 4. 校验 Access Token

```go
claims, err := m.VerifyAccessToken(ctx, accessToken)
if err != nil {
    switch {
    case errors.Is(err, auth.ErrTokenExpired):
        // token 已过期，引导客户端用 Refresh Token 续期
    case errors.Is(err, auth.ErrTokenRevoked):
        // token 已被吊销，要求重新登录
    default:
        // token 格式非法或签名错误
    }
}

// claims.UserID    → 用户 ID
// claims.Platform  → 登录平台
// claims.DeviceID  → 设备 ID
// claims.Roles     → 角色列表
// claims.ID        → JTI（唯一标识，可用于幂等判断）
```

### 5. 刷新 Token（Rotation）

```go
newPair, err := m.Refresh(ctx, refreshToken)
if err != nil {
    switch {
    case errors.Is(err, auth.ErrTokenNotFound):
        // Refresh Token 不存在或已被消费（防重放）
    case errors.Is(err, auth.ErrTokenRevoked):
        // 会话已被吊销
    case errors.Is(err, auth.ErrRefreshDisabled):
        // 该平台禁止续期
    }
}
// 旧 Refresh Token 已失效，客户端需替换为 newPair.RefreshToken
```

### 6. 吊销会话

```go
// 方式一：按会话吊销（登出指定设备）
err := m.Revoke(ctx, auth.RevokeRequest{
    UserID:   "user-123",
    UserType: auth.UserTypeMember,
    Platform: auth.PlatformWeb,
    DeviceID: "device-abc",
})

// 方式二：仅吊销 JTI（Access Token 即时失效，Refresh Token 保留）
err := m.Revoke(ctx, auth.RevokeRequest{
    JTI: claims.ID,
})

// 方式三：两者同时（完整登出 + 黑名单）
err := m.Revoke(ctx, auth.RevokeRequest{
    JTI:      claims.ID,
    UserID:   "user-123",
    UserType: auth.UserTypeMember,
    Platform: auth.PlatformWeb,
    DeviceID: "device-abc",
})
```

### 7. 查询会话列表

```go
sessions, err := m.ListSessions(ctx, "user-123", auth.UserTypeMember, auth.PlatformWeb)
for _, s := range sessions {
    fmt.Printf("设备: %s  签发: %s  最近刷新: %s\n",
        s.DeviceID, s.IssuedAt, s.LastRefreshAt)
}
```

### 8. 运行时更新策略

```go
// 更新单个平台
err := m.SetPolicy(auth.PlatformWeb, auth.SessionPolicy{
    MaxDevices: 10,
    TokenTTL:   30 * time.Minute,
    RefreshTTL: 14 * 24 * time.Hour,
    Renewable:  true,
})

// 批量替换所有平台策略
err := m.SetPolicies(map[auth.Platform]auth.SessionPolicy{
    auth.PlatformWeb:    { ... },
    auth.PlatformMobile: { ... },
})
```

---

## API 参考

### `New(cfg Config) (Manager, error)`

创建并验证 Manager。配置不合法时返回错误，不 panic。

### `Must(cfg Config) Manager`

同 `New`，配置不合法时直接 panic，适合启动阶段一行初始化。

### Manager 接口

| 方法 | 说明 |
|------|------|
| `Issue(ctx, IssueParams) (TokenPair, error)` | 签发 Access + Refresh Token 对 |
| `VerifyAccessToken(ctx, token) (*Claims, error)` | 校验 Access Token，返回解析后的 Claims |
| `Refresh(ctx, refreshToken) (TokenPair, error)` | 使用 Refresh Token 换取新 TokenPair（Rotation） |
| `Revoke(ctx, RevokeRequest) error` | 吊销 JTI 或会话 |
| `ListSessions(ctx, userID, userType, platform) ([]DeviceSession, error)` | 列出指定用户类型在指定平台的活跃会话 |
| `SetPolicy(platform, SessionPolicy) error` | 热更新单个平台策略 |
| `SetPolicies(map[Platform]SessionPolicy) error` | 批量替换所有平台策略 |
| `Policy(platform) (SessionPolicy, bool)` | 查询指定平台当前策略 |

### 全局单例

| 函数 | 说明 |
|------|------|
| `SetGlobal(m Manager)` | 注册全局 Manager（nil 会立即 panic） |
| `Global() Manager` | 获取全局 Manager，未设置时返回 nil |
| `GlobalOK() (Manager, bool)` | 安全获取全局 Manager |
| `MustGlobal() Manager` | 获取全局 Manager，未设置时 panic |

---

## 配置说明

### `Config`

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `SigningKey` | `[]byte` | ✅ | HMAC-SHA256 密钥，**最少 32 字节** |
| `Issuer` | `string` | ✅ | JWT `iss` 字段，如 `"xujing"` |
| `ClockSkew` | `time.Duration` | — | 时钟偏差容忍量，典型值 `5s` |
| `Policies` | `map[Platform]SessionPolicy` | — | 各平台初始策略，可留空后用 `SetPolicy` 注入 |
| `Cache` | `cache.Cache` | ✅ | 存储后端，支持 Redis 等实现 |

### `SessionPolicy`

| 字段 | 类型 | 说明 |
|------|------|------|
| `MaxDevices` | `int` | 最大同时在线设备数；`0` 或负数表示不限制（负数自动规范化为 `0`） |
| `TokenTTL` | `time.Duration` | Access Token 有效期，必须 `> 0` |
| `RefreshTTL` | `time.Duration` | Refresh Token 有效期，必须 `> TokenTTL` |
| `Renewable` | `bool` | 是否允许使用 Refresh Token 续期 |

### `IssueParams`

| 字段 | 类型 | 限制 | 说明 |
|------|------|------|------|
| `UserID` | `string` | 必填，≤ 128 字节 | 用户唯一标识 |
| `Platform` | `Platform` | 必填 | 登录平台 |
| `DeviceID` | `string` | ≤ 128 字节 | 设备 ID，留空自动生成 UUID |
| `Roles` | `[]string` | — | 角色列表，写入 JWT Claims |
| `UserAgent` | `string` | 超长按 rune 截断至 512 | 客户端 UA，仅用于审计 |

---

## 错误处理

所有错误均为包级哨兵变量，使用 `errors.Is` 匹配：

| 错误 | 触发场景 |
|------|---------|
| `ErrWeakSigningKey` | SigningKey 长度 < 32 字节 |
| `ErrMissingCache` | Config.Cache 为 nil |
| `ErrInvalidPolicy` | TokenTTL ≤ 0 或 RefreshTTL ≤ TokenTTL |
| `ErrPolicyNotFound` | 平台未配置策略 |
| `ErrInvalidIssueParams` | UserID/Platform 为空、UserType 非法，或字段超长 |
| `ErrTokenInvalid` | JWT 格式错误、签名非法、算法不匹配、UserID/Subject 不一致 |
| `ErrTokenExpired` | Access Token 已过期 |
| `ErrTokenRevoked` | Token 或会话已被吊销 |
| `ErrTokenNotFound` | Refresh Token 不存在或已被消费（防重放） |
| `ErrTokenTypeMismatch` | 将 Refresh Token 当 Access Token 使用 |
| `ErrRefreshDisabled` | 平台策略 `Renewable: false` |

---

## Cache Key 格式

所有 key 均通过 `url.PathEscape` 对 `userID`、`platform`、`deviceID` 转义，防止含 `:` 的值导致歧义：

```
auth:session:{enc(userType)}:{enc(userID)}:{enc(platform)}:{enc(deviceID)} → DeviceSession JSON
auth:device_list:{enc(userType)}:{enc(userID)}:{enc(platform)}              → []string（设备 ID 列表）JSON
auth:refresh_ref:{hash}                                      → RefreshRef JSON
auth:revoke:jti:{jti}                                        → "1"（Access Token 黑名单）
auth:revoke:session:{enc(userType)}:{enc(userID)}:{enc(platform)}:{enc(did)} → "1"（会话级吊销）
```

---

## 安全注意事项

1. **SigningKey 管理**：密钥以 `[]byte` 存储，避免 `string` 不可归零的问题；生产环境应从密钥管理服务（KMS / Vault）注入，不要硬编码
2. **Refresh Token Rotation**：每次 `Refresh` 调用后，旧 Refresh Token 即失效；会话层校验 hash 一致性，防止旧 token 重放
3. **多实例刷新保护**：`sync.Map` 仅覆盖单进程；多实例部署时，额外使用共享缓存租约锁与会话 hash 校验。当前实现优先保证安全性，但仍不是严格分布式锁
4. **多因子吊销**：`Revoke` 同时写入 JTI 黑名单和会话级吊销标记，即使 Access Token 未过期也会被 `VerifyAccessToken` 拦截
5. **设备踢出**：超出 `MaxDevices` 限制时，被踢设备会立即写入吊销标记，其 Access Token 和 Refresh Token 均立即失效

---

## 扩展平台

`Platform` 为字符串类型，可直接定义自定义平台：

```go
const PlatformTV auth.Platform = "tv"

m.SetPolicy(PlatformTV, auth.SessionPolicy{
    MaxDevices: 2,
    TokenTTL:   1 * time.Hour,
    RefreshTTL: 90 * 24 * time.Hour,
    Renewable:  true,
})
```
