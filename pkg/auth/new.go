package auth

import (
	"fmt"
	"sync"
)

// manager 是 Manager 接口的核心实现。
type manager struct {
	cfg      Config
	mu       sync.RWMutex
	policies map[Platform]SessionPolicy
	store    Store
	rev      Revocation
	// N-M2 修复：refreshMu 用于对同一 refreshHash 的并发刷新请求去重，
	// 防止在"写新 RefreshRef → 删旧 RefreshRef"窗口期内旧 token 被二次消费。
	// 注意：sync.Map 软锁仅在单进程内有效，多实例部署时还需依赖
	// manager.acquireRefreshLock 的共享缓存租约锁与会话 hash 校验。
	// 当前实现优先保证安全性，但仍不是严格分布式锁。
	refreshMu sync.Map
}

// New 验证配置并返回一个已就绪的 Manager。
// 通常在应用启动阶段调用一次，之后通过 SetGlobal 注册到全局。
func New(cfg Config) (Manager, error) {
	if len(cfg.SigningKey) < 32 {
		return nil, ErrWeakSigningKey
	}
	if cfg.Cache == nil {
		return nil, ErrMissingCache
	}

	// N-L2 修复：校验每个平台策略的 TTL 合法性。
	// TokenTTL=0 会导致吊销标记写入后立即在某些 cache 后端（Redis）消失，
	// RefreshTTL <= TokenTTL 会使 Refresh Token 先于 Access Token 过期。
	for platform, sp := range cfg.Policies {
		if sp.TokenTTL <= 0 {
			return nil, fmt.Errorf("%w: platform=%s TokenTTL must be > 0", ErrInvalidPolicy, platform)
		}
		if sp.RefreshTTL <= sp.TokenTTL {
			return nil, fmt.Errorf("%w: platform=%s RefreshTTL must be > TokenTTL", ErrInvalidPolicy, platform)
		}
	}

	policies := make(map[Platform]SessionPolicy, len(cfg.Policies))
	for p, sp := range cfg.Policies {
		// N-L7 修复：MaxDevices 负值规范化为 0（语义：不限制）。
		if sp.MaxDevices < 0 {
			sp.MaxDevices = 0
		}
		policies[p] = sp
	}

	store := newCacheStore(cfg.Cache)
	rev := newCacheRevocation(cfg.Cache)

	return &manager{
		cfg:      cfg,
		policies: policies,
		store:    store,
		rev:      rev,
	}, nil
}

// Must 与 New 相同，但在错误时直接 panic，适合启动阶段的一行初始化写法。
func Must(cfg Config) Manager {
	m, err := New(cfg)
	if err != nil {
		panic(fmt.Sprintf("auth.Must: %v", err))
	}
	return m
}
