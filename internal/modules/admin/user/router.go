package user

import (
	"github.com/tokmz/qi"
	"github.com/tokmz/qi/pkg/openapi"
)

// RegisterRoutes 注册用户模块路由
func RegisterRoutes(rg *qi.RouterGroup, ctrl *Controller) {
	// 设置路由组标签（用于 API 文档）
	rg.SetTag("用户管理", "后台管理员用户管理接口")

	// 创建用户
	rg.POST("/users", ctrl.Create)
	rg.DocRoute("POST", "/users", openapi.Doc(
		openapi.Summary("创建用户"),
		openapi.Desc("创建后台管理员用户，支持同时分配角色"),
		openapi.RequestType(CreateUserReq{}),
	))

	// 删除用户（批量）
	rg.DELETE("/users", ctrl.Delete)
	rg.DocRoute("DELETE", "/users", openapi.Doc(
		openapi.Summary("删除用户"),
		openapi.Desc("批量删除后台管理员用户，同时清理角色关联"),
		openapi.RequestType(DeleteUserReq{}),
	))

	// 更新用户基础信息
	rg.PUT("/users", ctrl.Update)
	rg.DocRoute("PUT", "/users", openapi.Doc(
		openapi.Summary("更新用户"),
		openapi.Desc("更新后台管理员用户的基础信息（昵称、邮箱、手机号等）"),
		openapi.RequestType(UpdateUserReq{}),
	))

	// 更新用户状态（批量）
	rg.PUT("/users/status", ctrl.UpdateStatus)
	rg.DocRoute("PUT", "/users/status", openapi.Doc(
		openapi.Summary("更新用户状态"),
		openapi.Desc("批量更新后台管理员用户状态（启用/禁用）"),
		openapi.RequestType(UpdateStatusReq{}),
	))

	// 重置用户密码
	rg.PUT("/users/password", ctrl.ResetPassword)
	rg.DocRoute("PUT", "/users/password", openapi.Doc(
		openapi.Summary("重置用户密码"),
		openapi.Desc("重置后台管理员用户密码"),
		openapi.RequestType(ResetPasswordReq{}),
	))

	// 查询用户详情
	rg.GET("/users/:id", ctrl.Detail)
	rg.DocRoute("GET", "/users/:id", openapi.Doc(
		openapi.Summary("查询用户详情"),
		openapi.Desc("根据用户 ID 查询后台管理员用户详情，包含角色信息"),
		openapi.RequestType(DetailReq{}),
		openapi.ResponseType(DetailResp{}),
	))

	// 分页查询用户列表
	rg.GET("/users", ctrl.List)
	rg.DocRoute("GET", "/users", openapi.Doc(
		openapi.Summary("查询用户列表"),
		openapi.Desc("分页查询后台管理员用户列表，支持多条件筛选"),
		openapi.RequestType(ListReq{}),
		openapi.ResponseType([]ListItemResp{}),
	))

	// 为用户分配角色
	rg.PUT("/users/roles", ctrl.AssignRoles)
	rg.DocRoute("PUT", "/users/roles", openapi.Doc(
		openapi.Summary("分配用户角色"),
		openapi.Desc("为后台管理员用户分配角色，会替换现有角色"),
		openapi.RequestType(AssignRolesReq{}),
	))
}
