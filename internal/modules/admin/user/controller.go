package user

import (
	"github.com/tokmz/qi"
)

type Controller struct {
	service Service
}

func NewController(service Service) *Controller {
	return &Controller{
		service: service,
	}
}

// Create 创建后台管理员用户
func (ctrl *Controller) Create(c *qi.Context) {
	var req CreateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.RespondError(err)
		return
	}

	if err := ctrl.service.Create(c.RequestContext(), &req); err != nil {
		c.RespondError(err)
		return
	}

	c.JSON(200, qi.Success(nil))
}

// Delete 删除后台管理员用户
func (ctrl *Controller) Delete(c *qi.Context) {
	var req DeleteUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.RespondError(err)
		return
	}

	if err := ctrl.service.Delete(c.RequestContext(), &req); err != nil {
		c.RespondError(err)
		return
	}

	c.JSON(200, qi.Success(nil))
}

// Update 更新后台管理员用户基础信息
func (ctrl *Controller) Update(c *qi.Context) {
	var req UpdateUserReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.RespondError(err)
		return
	}

	if err := ctrl.service.Update(c.RequestContext(), &req); err != nil {
		c.RespondError(err)
		return
	}

	c.JSON(200, qi.Success(nil))
}

// UpdateStatus 更新后台管理员用户状态
func (ctrl *Controller) UpdateStatus(c *qi.Context) {
	var req UpdateStatusReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.RespondError(err)
		return
	}

	if err := ctrl.service.UpdateStatus(c.RequestContext(), &req); err != nil {
		c.RespondError(err)
		return
	}

	c.JSON(200, qi.Success(nil))
}

// ResetPassword 重置后台管理员用户密码
func (ctrl *Controller) ResetPassword(c *qi.Context) {
	var req ResetPasswordReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.RespondError(err)
		return
	}

	if err := ctrl.service.ResetPassword(c.RequestContext(), &req); err != nil {
		c.RespondError(err)
		return
	}

	c.JSON(200, qi.Success(nil))
}

// Detail 查询后台管理员用户详情
func (ctrl *Controller) Detail(c *qi.Context) {
	var req DetailReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.RespondError(err)
		return
	}

	resp, err := ctrl.service.Detail(c.RequestContext(), &req)
	if err != nil {
		c.RespondError(err)
		return
	}

	c.JSON(200, qi.Success(resp))
}

// List 分页查询后台管理员用户列表
func (ctrl *Controller) List(c *qi.Context) {
	var req ListReq
	if err := c.ShouldBindQuery(&req); err != nil {
		c.RespondError(err)
		return
	}

	items, total, err := ctrl.service.List(c.RequestContext(), &req)
	if err != nil {
		c.RespondError(err)
		return
	}

	c.Page(items, uint64(total))
}

// AssignRoles 为后台管理员用户分配角色
func (ctrl *Controller) AssignRoles(c *qi.Context) {
	var req AssignRolesReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.RespondError(err)
		return
	}

	if err := ctrl.service.AssignRoles(c.RequestContext(), &req); err != nil {
		c.RespondError(err)
		return
	}

	c.JSON(200, qi.Success(nil))
}
