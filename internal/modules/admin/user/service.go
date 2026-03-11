package user

import "context"

// Service 定义后台管理员用户模块的业务接口。
//
// 职责范围仅包含后台用户管理，如创建、编辑、状态维护、重置密码、
// 详情/列表查询以及角色分配；登录、登出、刷新 token 等认证流程应放在
// `internal/modules/admin/auth` 模块中实现。
type Service interface {
	// Create 创建后台管理员用户。
	Create(ctx context.Context, req *CreateUserReq) error
	// Delete 删除后台管理员用户。
	Delete(ctx context.Context, req *DeleteUserReq) error
	// Update 更新后台管理员用户的基础信息。
	Update(ctx context.Context, req *UpdateUserReq) error
	// UpdateStatus 更新后台管理员用户状态，如启用或禁用。
	UpdateStatus(ctx context.Context, req *UpdateStatusReq) error
	// ResetPassword 重置后台管理员用户密码。
	ResetPassword(ctx context.Context, req *ResetPasswordReq) error
	// Detail 查询后台管理员用户详情。
	Detail(ctx context.Context, req *DetailReq) (*DetailResp, error)
	// List 分页查询后台管理员用户列表，并返回总记录数。
	List(ctx context.Context, req *ListReq) ([]ListItemResp, int64, error)
	// AssignRoles 为后台管理员用户分配角色。
	AssignRoles(ctx context.Context, req *AssignRolesReq) error
}
