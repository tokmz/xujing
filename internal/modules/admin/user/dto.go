package user

import "time"

// CreateUserReq 创建后台管理员用户请求。
type CreateUserReq struct {
	Username string   `json:"username" binding:"required,min=5,max=16" desc:"用户名"`
	Password string   `json:"password" binding:"required,min=6,max=32" desc:"密码"`
	Nickname string   `json:"nickname" binding:"max=50" desc:"昵称"`
	Email    string   `json:"email" binding:"omitempty,email,max=100" desc:"邮箱"`
	Phone    string   `json:"phone" binding:"omitempty,max=20" desc:"手机号"`
	Avatar   string   `json:"avatar" binding:"omitempty,url,max=255" desc:"头像URL"`
	Gender   int8     `json:"gender" binding:"omitempty,oneof=0 1 2" desc:"性别：0-未知，1-男，2-女"`
	Status   int8     `json:"status" binding:"omitempty,oneof=0 1" desc:"状态：0-禁用，1-启用"`
	Remark   string   `json:"remark" binding:"max=255" desc:"备注"`
	RoleIds  []uint64 `json:"role_Ids" binding:"omitempty,dive,gt=0" desc:"角色ID列表"`
}

// DeleteUserReq 删除后台管理员用户请求。
type DeleteUserReq struct {
	Ids []uint64 `json:"Ids" form:"Ids" binding:"required,gt=0" desc:"用户ID列表"`
}

// UpdateUserReq 更新后台管理员用户请求。
type UpdateUserReq struct {
	ID       uint64 `json:"id" binding:"required,gt=0" desc:"用户ID"`
	Nickname string `json:"nickname" binding:"max=50" desc:"昵称"`
	Email    string `json:"email" binding:"omitempty,email,max=100" desc:"邮箱"`
	Phone    string `json:"phone" binding:"omitempty,max=20" desc:"手机号"`
	Avatar   string `json:"avatar" binding:"omitempty,url,max=255" desc:"头像URL"`
	Gender   int8   `json:"gender" binding:"omitempty,oneof=0 1 2" desc:"性别：0-未知，1-男，2-女"`
	Remark   string `json:"remark" binding:"max=255" desc:"备注"`
}

// UpdateStatusReq 更新后台管理员用户状态请求。
type UpdateStatusReq struct {
	Ids    []uint64 `json:"Ids" binding:"required,gt=0" desc:"用户ID列表"`
	Status int8     `json:"status" binding:"required,oneof=0 1" desc:"状态：0-禁用，1-启用"`
}

// ResetPasswordReq 重置后台管理员用户密码请求。
type ResetPasswordReq struct {
	ID          uint64 `json:"id" binding:"required,gt=0" desc:"用户ID"`
	NewPassword string `json:"new_password" binding:"required,min=6,max=32" desc:"新密码"`
}

// DetailReq 查询后台管理员用户详情请求。
type DetailReq struct {
	ID uint64 `json:"id" form:"id" binding:"required,gt=0" desc:"用户ID"`
}

// DetailResp 后台管理员用户详情响应。
type DetailResp struct {
	ID            uint64            `json:"id" desc:"用户ID"`
	Username      string            `json:"username" desc:"用户名"`
	Nickname      string            `json:"nickname" desc:"昵称"`
	Email         string            `json:"email" desc:"邮箱"`
	Phone         string            `json:"phone" desc:"手机号"`
	Avatar        string            `json:"avatar" desc:"头像URL"`
	Gender        int8              `json:"gender" desc:"性别：0-未知，1-男，2-女"`
	Status        int8              `json:"status" desc:"状态：0-禁用，1-启用"`
	Remark        string            `json:"remark" desc:"备注"`
	LastLoginTime *time.Time        `json:"last_login_time" desc:"最后登录时间"`
	LastLoginIP   string            `json:"last_login_ip" desc:"最后登录IP"`
	Roles         []UsersRoleSimple `json:"roles" desc:"角色列表"`
	CreatedAt     time.Time         `json:"created_at" desc:"创建时间"`
	UpdatedAt     time.Time         `json:"updated_at" desc:"更新时间"`
}

// UsersRoleSimple 角色信息。
type UsersRoleSimple struct {
	ID       uint64 `json:"id" desc:"角色ID"`
	RoleName string `json:"role_name" desc:"角色名称"`
	RoleCode string `json:"role_code" desc:"角色编码"`
}

// ListReq 分页查询后台管理员用户列表请求。
type ListReq struct {
	Username string `json:"username" form:"username" binding:"omitempty,max=50" desc:"用户名（模糊查询）"`
	Nickname string `json:"nickname" form:"nickname" binding:"omitempty,max=50" desc:"昵称（模糊查询）"`
	Email    string `json:"email" form:"email" binding:"omitempty,email,max=100" desc:"邮箱（模糊查询）"`
	Phone    string `json:"phone" form:"phone" binding:"omitempty,max=20" desc:"手机号（模糊查询）"`
	Status   *int8  `json:"status" form:"status" binding:"omitempty,oneof=0 1" desc:"状态：0-禁用，1-启用"`
	RoleID   uint64 `json:"role_id" form:"role_id" binding:"omitempty,gt=0" desc:"角色ID"`
	Page     int    `json:"page" form:"page" binding:"required,gt=0" desc:"页码"`
	PageSize int    `json:"page_size" form:"page_size" binding:"required,gt=0,lte=100" desc:"每页数量（最大100）"`
}

// ListItemResp 后台管理员用户列表响应。
type ListItemResp struct {
	ID        uint64    `json:"id" desc:"用户ID"`
	Username  string    `json:"username" desc:"用户名"`
	Nickname  string    `json:"nickname" desc:"昵称"`
	Email     string    `json:"email" desc:"邮箱"`
	Phone     string    `json:"phone" desc:"手机号"`
	Avatar    string    `json:"avatar" desc:"头像URL"`
	Gender    int8      `json:"gender" desc:"性别：0-未知，1-男，2-女"`
	Status    int8      `json:"status" desc:"状态：0-禁用，1-启用"`
	CreatedAt time.Time `json:"created_at" desc:"创建时间"`
}

// AssignRolesReq 为后台管理员用户分配角色请求。
type AssignRolesReq struct {
	UserID  uint64   `json:"user_id" binding:"required,gt=0" desc:"用户ID"`
	RoleIds []uint64 `json:"role_Ids" binding:"required,dive,gt=0" desc:"角色ID列表"`
}
