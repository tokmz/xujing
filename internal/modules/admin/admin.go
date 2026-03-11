package admin

import (
	"xujing/internal/modules/admin/user"

	"github.com/tokmz/qi"
	"github.com/tokmz/qi/pkg/cache"
	"github.com/tokmz/qi/pkg/logger"
	"gorm.io/gorm"
)

// RegisterRoutes 注册 admin 模块的所有路由
func RegisterRoutes(rg *qi.RouterGroup, db *gorm.DB, cache cache.Cache, logger logger.Logger) {
	// 用户模块
	userRepo := user.NewRepo(db, 100)
	userLogic := user.NewLogic(userRepo, cache, logger)
	userCtrl := user.NewController(userLogic)
	user.RegisterRoutes(rg, userCtrl)

	// TODO: 其他模块路由注册
	// 角色模块
	// roleRepo := role.NewRepo(db, 100)
	// roleLogic := role.NewLogic(roleRepo, cache, logger)
	// roleCtrl := role.NewController(roleLogic)
	// role.RegisterRoutes(rg, roleCtrl)
}
