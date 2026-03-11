package captcha

import (
	"errors"
	"sync"
)

var (
	ErrGlobalManagerNotSet = errors.New("global captcha manager not set")
	globalMu               sync.RWMutex
	globalManager          Manager
)

func SetGlobal(m Manager) {
	if m == nil {
		panic("captcha.SetGlobal: manager must not be nil")
	}
	globalMu.Lock()
	defer globalMu.Unlock()
	globalManager = m
}

func Global() Manager {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return globalManager
}

func GlobalOK() (Manager, bool) {
	globalMu.RLock()
	defer globalMu.RUnlock()
	if globalManager == nil {
		return nil, false
	}
	return globalManager, true
}

func MustGlobal() Manager {
	m, ok := GlobalOK()
	if !ok {
		panic(ErrGlobalManagerNotSet)
	}
	return m
}

func ReloadConfig(cfg Config) error {
	m, err := New(cfg)
	if err != nil {
		return err
	}
	SetGlobal(m)
	return nil
}
