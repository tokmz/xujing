package captcha

import (
	"sync"
)

var (
	globalInstance Captcha
	globalMu       sync.RWMutex
)

// SetGlobal 设置全局验证码实例
func SetGlobal(c Captcha) {
	globalMu.Lock()
	defer globalMu.Unlock()
	globalInstance = c
}

// Global 获取全局验证码实例
func Global() Captcha {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return globalInstance
}

// ReloadConfig 重新加载配置
func ReloadConfig(cfg *Config) {
	newInstance := New(cfg)
	SetGlobal(newInstance)
}
