package main

import (
	"log"

	"xujing/internal/application"
	"xujing/internal/modules/admin"

	"github.com/tokmz/qi"
	"github.com/tokmz/qi/middleware"
	"github.com/tokmz/qi/pkg/logger"
)

func main() {
	// 1. 创建应用实例
	app, err := application.New("./resources/config/config.yaml")
	if err != nil {
		log.Fatalf("创建应用失败: %v", err)
	}

	// 2. 初始化应用组件
	if err = app.Init(); err != nil {
		log.Fatalf("初始化应用失败: %v", err)
	}

	// 3. 设置全局实例（可选）
	application.SetGlobal(app)

	// 4. 注册路由
	registerRoutes(app)

	// 5. 启动服务器（阻塞，直到收到关闭信号）
	// qi.Engine.Run() 内部已处理信号监听和优雅关闭
	// AfterShutdown 回调会自动调用 app.closeComponents()
	app.Logger().Info("服务器启动中...")
	if err = app.Engine().Run(); err != nil {
		app.Logger().Error("服务器启动失败: " + err.Error())
	}

	app.Logger().Info("服务器已关闭")
}

// registerRoutes 注册所有路由
func registerRoutes(app *application.Application) {
	engine := app.Engine()

	// 注册全局中间件
	engine.Use(middleware.Tracing()) // 链路追踪中间件
	development, _ := logger.NewDevelopment()
	engine.Use(middleware.Logger(development))
	engine.Use(middleware.CORS()) // 跨域中间件

	// 健康检查
	engine.Router().GET("/health", func(c *qi.Context) {
		status := app.HealthCheck(c.RequestContext())
		if status.Healthy {
			c.JSON(200, status)
		} else {
			c.JSON(503, status)
		}
	})

	// API 路由组
	apiGroup := engine.Group("/api/v1")

	// Admin 模块路由
	adminGroup := apiGroup.Group("/admin")
	admin.RegisterRoutes(adminGroup, app.DB(), app.Cache(), app.Logger())
}
