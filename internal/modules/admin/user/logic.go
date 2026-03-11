package user

import (
	"context"

	"xujing/internal/entity"

	"github.com/tokmz/qi/pkg/cache"
	"github.com/tokmz/qi/pkg/errors"
	"github.com/tokmz/qi/pkg/logger"
	"github.com/tokmz/qi/pkg/tracing"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Logic struct {
	repo   Repo
	cache  cache.Cache
	logger logger.Logger
}

func NewLogic(repo Repo, cache cache.Cache, logger logger.Logger) Service {
	return &Logic{
		repo:   repo,
		cache:  cache,
		logger: logger,
	}
}

// Create 创建后台管理员用户。
func (l *Logic) Create(ctx context.Context, req *CreateUserReq) error {
	ctx, span := tracing.StartSpan(ctx, "sys_user.Create")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"user.username": req.Username,
		"user.email":    req.Email,
		"user.phone":    req.Phone,
	})

	l.logger.InfoContext(ctx, "开始创建用户", zap.String("username", req.Username))

	// 1. 校验用户名唯一性
	exists, err := l.repo.ExistsByUsername(ctx, req.Username)
	if err != nil {
		l.logger.ErrorContext(ctx, "检查用户名是否存在失败", zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}
	if exists {
		tracing.AddEvent(span, "username_duplicate", map[string]any{
			"username": req.Username,
		})
		return ErrUsernameDuplicate
	}

	// 2. 校验邮箱唯一性（如果提供）
	if req.Email != "" {
		exists, err = l.repo.ExistsByEmail(ctx, req.Email)
		if err != nil {
			l.logger.ErrorContext(ctx, "检查邮箱是否存在失败", zap.Error(err))
			tracing.RecordError(span, err)
			return errors.ErrServer.WithError(err)
		}
		if exists {
			tracing.AddEvent(span, "email_duplicate", map[string]any{
				"email": req.Email,
			})
			return ErrEmailDuplicate
		}
	}

	// 3. 校验手机号唯一性（如果提供）
	if req.Phone != "" {
		exists, err = l.repo.ExistsByPhone(ctx, req.Phone)
		if err != nil {
			l.logger.ErrorContext(ctx, "检查手机号是否存在失败", zap.Error(err))
			tracing.RecordError(span, err)
			return errors.ErrServer.WithError(err)
		}
		if exists {
			tracing.AddEvent(span, "phone_duplicate", map[string]any{
				"phone": req.Phone,
			})
			return ErrPhoneDuplicate
		}
	}

	// 4. 密码加密
	tracing.AddEvent(span, "hash_password_start", nil)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		l.logger.ErrorContext(ctx, "密码加密失败", zap.Error(err))
		tracing.RecordError(span, err)
		return ErrPasswordEncrypt.WithError(err)
	}
	tracing.AddEvent(span, "hash_password_end", nil)

	// 5. 构建用户实体
	status := req.Status
	if status == 0 {
		status = 1 // 默认启用
	}

	user := &entity.SysUser{
		Username: req.Username,
		Password: string(hashedPassword),
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
		Avatar:   req.Avatar,
		Gender:   req.Gender,
		Status:   status,
		Remark:   req.Remark,
	}

	// 6. 创建用户（事务中处理用户创建和角色分配）
	tracing.AddEvent(span, "transaction_start", nil)
	err = l.repo.WithTx(ctx, func(tx *gorm.DB) error {
		// 创建用户
		if err := l.repo.Create(ctx, user); err != nil {
			return err
		}

		// 分配角色（如果提供）
		if len(req.RoleIds) > 0 {
			tracing.SetAttributes(span, map[string]any{
				"role_count": len(req.RoleIds),
			})
			if err = l.repo.ReplaceRoles(ctx, user.ID, req.RoleIds, nil); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		l.logger.ErrorContext(ctx, "创建用户失败",
			zap.String("username", req.Username),
			zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}
	tracing.AddEvent(span, "transaction_end", nil)

	// 设置最终结果属性
	tracing.SetAttributes(span, map[string]any{
		"user.id":     user.ID,
		"user.status": user.Status,
	})

	l.logger.InfoContext(ctx, "创建用户成功",
		zap.String("username", req.Username),
		zap.Uint64("user_id", user.ID))

	return nil
}

// Delete 删除后台管理员用户。
func (l *Logic) Delete(ctx context.Context, req *DeleteUserReq) error {
	ctx, span := tracing.StartSpan(ctx, "sys_user.Delete")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"user.Ids":   req.Ids,
		"user.count": len(req.Ids),
	})

	l.logger.InfoContext(ctx, "开始删除用户", zap.Any("Ids", req.Ids))

	// 1. 校验用户是否存在
	for _, id := range req.Ids {
		user, err := l.repo.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				l.logger.WarnContext(ctx, "用户不存在", zap.Uint64("id", id))
				tracing.AddEvent(span, "user_not_found", map[string]any{
					"user_id": id,
				})
				return ErrUserNotFound
			}
			l.logger.ErrorContext(ctx, "查询用户失败", zap.Uint64("id", id), zap.Error(err))
			tracing.RecordError(span, err)
			return errors.ErrServer.WithError(err)
		}

		// 记录被删除用户信息
		tracing.AddEvent(span, "user_to_delete", map[string]any{
			"user_id":  user.ID,
			"username": user.Username,
		})
	}

	// 2. 删除用户（事务中处理用户删除和角色关联清理）
	tracing.AddEvent(span, "transaction_start", nil)
	err := l.repo.WithTx(ctx, func(tx *gorm.DB) error {
		// 删除用户角色关联
		if err := l.repo.DeleteRolesByUserIds(ctx, req.Ids); err != nil {
			return err
		}

		// 批量删除用户（软删除）
		if err := l.repo.DeleteBatch(ctx, req.Ids); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		l.logger.ErrorContext(ctx, "删除用户失败",
			zap.Any("Ids", req.Ids),
			zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}
	tracing.AddEvent(span, "transaction_end", nil)

	l.logger.InfoContext(ctx, "删除用户成功",
		zap.Any("Ids", req.Ids),
		zap.Int("count", len(req.Ids)))

	return nil
}

// Update 更新后台管理员用户的基础信息。
func (l *Logic) Update(ctx context.Context, req *UpdateUserReq) error {
	ctx, span := tracing.StartSpan(ctx, "sys_user.Update")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"user.id": req.ID,
	})

	l.logger.InfoContext(ctx, "开始更新用户", zap.Uint64("id", req.ID))

	// 1. 校验用户是否存在
	user, err := l.repo.FindByID(ctx, req.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			l.logger.WarnContext(ctx, "用户不存在", zap.Uint64("id", req.ID))
			tracing.AddEvent(span, "user_not_found", map[string]any{
				"user_id": req.ID,
			})
			return ErrUserNotFound
		}
		l.logger.ErrorContext(ctx, "查询用户失败", zap.Uint64("id", req.ID), zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}

	tracing.SetAttributes(span, map[string]any{
		"user.username": user.Username,
	})

	// 2. 校验邮箱唯一性（如果修改了邮箱）
	if req.Email != "" && req.Email != user.Email {
		exists, err := l.repo.ExistsByEmail(ctx, req.Email, req.ID)
		if err != nil {
			l.logger.ErrorContext(ctx, "检查邮箱是否存在失败", zap.Error(err))
			tracing.RecordError(span, err)
			return errors.ErrServer.WithError(err)
		}
		if exists {
			tracing.AddEvent(span, "email_duplicate", map[string]any{
				"email": req.Email,
			})
			return ErrEmailDuplicate
		}
	}

	// 3. 校验手机号唯一性（如果修改了手机号）
	if req.Phone != "" && req.Phone != user.Phone {
		exists, err := l.repo.ExistsByPhone(ctx, req.Phone, req.ID)
		if err != nil {
			l.logger.ErrorContext(ctx, "检查手机号是否存在失败", zap.Error(err))
			tracing.RecordError(span, err)
			return errors.ErrServer.WithError(err)
		}
		if exists {
			tracing.AddEvent(span, "phone_duplicate", map[string]any{
				"phone": req.Phone,
			})
			return ErrPhoneDuplicate
		}
	}

	// 4. 构建更新字段
	updates := make(map[string]any)
	if req.Nickname != "" {
		updates["nickname"] = req.Nickname
	}
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Phone != "" {
		updates["phone"] = req.Phone
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}
	if req.Gender != 0 {
		updates["gender"] = req.Gender
	}
	if req.Remark != "" {
		updates["remark"] = req.Remark
	}

	// 如果没有任何字段需要更新，直接返回
	if len(updates) == 0 {
		l.logger.InfoContext(ctx, "没有字段需要更新", zap.Uint64("id", req.ID))
		return nil
	}

	tracing.SetAttributes(span, map[string]any{
		"update_fields_count": len(updates),
	})

	// 5. 更新用户
	if err = l.repo.UpdateFields(ctx, req.ID, updates); err != nil {
		l.logger.ErrorContext(ctx, "更新用户失败",
			zap.Uint64("id", req.ID),
			zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}

	l.logger.InfoContext(ctx, "更新用户成功",
		zap.Uint64("id", req.ID),
		zap.Int("updated_fields", len(updates)))

	return nil
}

// UpdateStatus 更新后台管理员用户状态，如启用或禁用。
func (l *Logic) UpdateStatus(ctx context.Context, req *UpdateStatusReq) error {
	ctx, span := tracing.StartSpan(ctx, "sys_user.UpdateStatus")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"user.Ids":    req.Ids,
		"user.count":  len(req.Ids),
		"user.status": req.Status,
	})

	l.logger.InfoContext(ctx, "开始批量更新用户状态",
		zap.Any("Ids", req.Ids),
		zap.Int8("status", req.Status))

	// 1. 校验用户是否存在
	for _, id := range req.Ids {
		user, err := l.repo.FindByID(ctx, id)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				l.logger.WarnContext(ctx, "用户不存在", zap.Uint64("id", id))
				tracing.AddEvent(span, "user_not_found", map[string]any{
					"user_id": id,
				})
				return ErrUserNotFound
			}
			l.logger.ErrorContext(ctx, "查询用户失败", zap.Uint64("id", id), zap.Error(err))
			tracing.RecordError(span, err)
			return errors.ErrServer.WithError(err)
		}

		// 记录用户信息
		tracing.AddEvent(span, "user_to_update", map[string]any{
			"user_id":    user.ID,
			"username":   user.Username,
			"old_status": user.Status,
		})
	}

	// 2. 批量更新用户状态
	if err := l.repo.UpdateFieldsBatch(ctx, req.Ids, map[string]any{
		"status": req.Status,
	}); err != nil {
		l.logger.ErrorContext(ctx, "批量更新用户状态失败",
			zap.Any("Ids", req.Ids),
			zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}

	l.logger.InfoContext(ctx, "批量更新用户状态成功",
		zap.Any("Ids", req.Ids),
		zap.Int("count", len(req.Ids)),
		zap.Int8("status", req.Status))

	return nil
}

// ResetPassword 重置后台管理员用户密码。
func (l *Logic) ResetPassword(ctx context.Context, req *ResetPasswordReq) error {
	ctx, span := tracing.StartSpan(ctx, "sys_user.ResetPassword")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"user.id": req.ID,
	})

	l.logger.InfoContext(ctx, "开始重置用户密码", zap.Uint64("id", req.ID))

	// 1. 校验用户是否存在
	user, err := l.repo.FindByID(ctx, req.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			l.logger.WarnContext(ctx, "用户不存在", zap.Uint64("id", req.ID))
			tracing.AddEvent(span, "user_not_found", map[string]any{
				"user_id": req.ID,
			})
			return ErrUserNotFound
		}
		l.logger.ErrorContext(ctx, "查询用户失败", zap.Uint64("id", req.ID), zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}

	tracing.SetAttributes(span, map[string]any{
		"user.username": user.Username,
	})

	// 2. 密码加密
	tracing.AddEvent(span, "hash_password_start", nil)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		l.logger.ErrorContext(ctx, "密码加密失败", zap.Error(err))
		tracing.RecordError(span, err)
		return ErrPasswordEncrypt.WithError(err)
	}
	tracing.AddEvent(span, "hash_password_end", nil)

	// 3. 更新用户密码
	if err = l.repo.UpdateFields(ctx, req.ID, map[string]any{
		"password": string(hashedPassword),
	}); err != nil {
		l.logger.ErrorContext(ctx, "重置用户密码失败",
			zap.Uint64("id", req.ID),
			zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}

	l.logger.InfoContext(ctx, "重置用户密码成功",
		zap.Uint64("id", req.ID),
		zap.String("username", user.Username))

	return nil
}

// Detail 查询后台管理员用户详情。
func (l *Logic) Detail(ctx context.Context, req *DetailReq) (*DetailResp, error) {
	ctx, span := tracing.StartSpan(ctx, "sys_user.Detail")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"user.id": req.ID,
	})

	l.logger.InfoContext(ctx, "开始查询用户详情", zap.Uint64("id", req.ID))

	// 1. 查询用户详情（包含角色信息）
	user, err := l.repo.FindDetailByID(ctx, req.ID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			l.logger.WarnContext(ctx, "用户不存在", zap.Uint64("id", req.ID))
			tracing.AddEvent(span, "user_not_found", map[string]any{
				"user_id": req.ID,
			})
			return nil, ErrUserNotFound
		}
		l.logger.ErrorContext(ctx, "查询用户详情失败", zap.Uint64("id", req.ID), zap.Error(err))
		tracing.RecordError(span, err)
		return nil, errors.ErrServer.WithError(err)
	}

	// 2. 构建响应
	resp := &DetailResp{
		ID:            user.ID,
		Username:      user.Username,
		Nickname:      user.Nickname,
		Email:         user.Email,
		Phone:         user.Phone,
		Avatar:        user.Avatar,
		Gender:        user.Gender,
		Status:        user.Status,
		Remark:        user.Remark,
		LastLoginTime: user.LastLoginTime,
		LastLoginIP:   user.LastLoginIP,
		CreatedAt:     user.CreatedAt,
		UpdatedAt:     user.UpdatedAt,
		Roles:         make([]UsersRoleSimple, 0, len(user.Roles)),
	}

	// 3. 转换角色信息
	for _, role := range user.Roles {
		resp.Roles = append(resp.Roles, UsersRoleSimple{
			ID:       role.ID,
			RoleName: role.RoleName,
			RoleCode: role.RoleCode,
		})
	}

	tracing.SetAttributes(span, map[string]any{
		"user.username":   user.Username,
		"user.role_count": len(resp.Roles),
	})

	l.logger.InfoContext(ctx, "查询用户详情成功",
		zap.Uint64("id", user.ID),
		zap.String("username", user.Username),
		zap.Int("role_count", len(resp.Roles)))

	return resp, nil
}

// List 分页查询后台管理员用户列表，并返回总记录数。
func (l *Logic) List(ctx context.Context, req *ListReq) ([]ListItemResp, int64, error) {
	ctx, span := tracing.StartSpan(ctx, "sys_user.List")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"page":      req.Page,
		"page_size": req.PageSize,
	})

	l.logger.InfoContext(ctx, "开始查询用户列表",
		zap.Int("page", req.Page),
		zap.Int("page_size", req.PageSize))

	// 1. 查询用户列表
	users, total, err := l.repo.List(ctx, req)
	if err != nil {
		l.logger.ErrorContext(ctx, "查询用户列表失败", zap.Error(err))
		tracing.RecordError(span, err)
		return nil, 0, errors.ErrServer.WithError(err)
	}

	// 2. 构建响应列表
	items := make([]ListItemResp, 0, len(users))

	// 3. 转换用户列表
	for _, user := range users {
		item := ListItemResp{
			ID:        user.ID,
			Username:  user.Username,
			Nickname:  user.Nickname,
			Email:     user.Email,
			Phone:     user.Phone,
			Avatar:    user.Avatar,
			Gender:    user.Gender,
			Status:    user.Status,
			CreatedAt: user.CreatedAt,
		}

		items = append(items, item)
	}

	tracing.SetAttributes(span, map[string]any{
		"total":       total,
		"items_count": len(items),
	})

	l.logger.InfoContext(ctx, "查询用户列表成功",
		zap.Int64("total", total),
		zap.Int("items_count", len(items)))

	return items, total, nil
}

// AssignRoles 为后台管理员用户分配角色。
func (l *Logic) AssignRoles(ctx context.Context, req *AssignRolesReq) error {
	ctx, span := tracing.StartSpan(ctx, "sys_user.AssignRoles")
	defer span.End()

	// 设置 Span 属性
	tracing.SetAttributes(span, map[string]any{
		"user.id":    req.UserID,
		"role_count": len(req.RoleIds),
	})

	l.logger.InfoContext(ctx, "开始分配用户角色",
		zap.Uint64("user_id", req.UserID),
		zap.Any("role_ids", req.RoleIds))

	// 1. 校验用户是否存在
	user, err := l.repo.FindByID(ctx, req.UserID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			l.logger.WarnContext(ctx, "用户不存在", zap.Uint64("user_id", req.UserID))
			tracing.AddEvent(span, "user_not_found", map[string]any{
				"user_id": req.UserID,
			})
			return ErrUserNotFound
		}
		l.logger.ErrorContext(ctx, "查询用户失败", zap.Uint64("user_id", req.UserID), zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}

	tracing.SetAttributes(span, map[string]any{
		"user.username": user.Username,
	})

	// 2. 分配角色（替换现有角色）
	if err := l.repo.ReplaceRoles(ctx, req.UserID, req.RoleIds, nil); err != nil {
		l.logger.ErrorContext(ctx, "分配用户角色失败",
			zap.Uint64("user_id", req.UserID),
			zap.Error(err))
		tracing.RecordError(span, err)
		return errors.ErrServer.WithError(err)
	}

	l.logger.InfoContext(ctx, "分配用户角色成功",
		zap.Uint64("user_id", req.UserID),
		zap.String("username", user.Username),
		zap.Int("role_count", len(req.RoleIds)))

	return nil
}
