package application

import (
	"github.com/tokmz/qi/pkg/cache"
	"github.com/tokmz/qi/pkg/job"
	"github.com/tokmz/qi/pkg/logger"
	"gorm.io/gorm"
)

// 全局实例（可选，用于向后兼容）
// 建议：新代码应该通过依赖注入传递 Application 实例，而不是使用全局变量
var globalApp *Application

// SetGlobal 设置全局应用实例（仅在必要时使用）
func SetGlobal(app *Application) {
	globalApp = app
}

// Global 获取全局应用实例
// 注意：使用全局实例会降低代码的可测试性，建议使用依赖注入
func Global() *Application {
	return globalApp
}

// DB 获取全局数据库连接（向后兼容）
// 已废弃：建议使用 app.DB() 代替
func DB() *gorm.DB {
	if globalApp == nil {
		return nil
	}
	return globalApp.DB()
}

// Cache 获取全局缓存（向后兼容）
// 已废弃：建议使用 app.Cache() 代替
func Cache() cache.Cache {
	if globalApp == nil {
		return nil
	}
	return globalApp.Cache()
}

// Logger 获取全局日志记录器（向后兼容）
// 已废弃：建议使用 app.Logger() 代替
func Logger() logger.Logger {
	if globalApp == nil {
		return nil
	}
	return globalApp.Logger()
}

// Scheduler 获取全局任务调度器（向后兼容）
// 已废弃：建议使用 app.Scheduler() 代替
func Scheduler() *job.DefaultScheduler {
	if globalApp == nil {
		return nil
	}
	return globalApp.Scheduler()
}
