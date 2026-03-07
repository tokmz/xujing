package rules

import (
	"errors"
	"sync"
)

var (
	// ErrGlobalManagerNotSet 在全局 Manager 未初始化时由 MustGlobal 触发 panic 使用。
	ErrGlobalManagerNotSet = errors.New("global rules manager not set")

	globalMu      sync.RWMutex // 保护 globalManager 的读写锁
	globalManager Manager      // 全局单例 Manager，零值为 nil
)

// SetGlobal 注册全局 Manager 实例，通常在应用启动（main/wire）阶段调用一次。
func SetGlobal(m Manager) {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalManager = m
}

// Global 返回当前全局 Manager，未设置时返回 nil。
// 需要调用方自行判断 nil，适合可选使用场景。
func Global() Manager {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return globalManager
}

// GlobalOK 安全返回全局 Manager，第二个返回值表示是否已设置。
// 推荐用于需要条件判断的场景。
func GlobalOK() (Manager, bool) {
	globalMu.RLock()
	defer globalMu.RUnlock()
	if globalManager == nil {
		return nil, false
	}
	return globalManager, true
}

// MustGlobal 返回全局 Manager，若未设置则直接 panic。
// 适合确信已完成初始化的场景，省去 nil 检查样板代码。
func MustGlobal() Manager {
	m, ok := GlobalOK()
	if !ok {
		panic(ErrGlobalManagerNotSet)
	}
	return m
}
