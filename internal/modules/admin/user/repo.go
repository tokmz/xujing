package user

import (
	"context"

	"xujing/internal/entity"
	"xujing/internal/repository"

	"gorm.io/gorm"
)

// Repo 定义后台管理员用户模块的仓储接口。
//
// 在通用仓储能力基础上，这里只补充用户模块所需的领域化查询与关系维护方法，
// 用于支撑 service 中的详情、列表、角色分配以及唯一性校验等业务场景。
type Repo interface {
	repository.Repo[entity.SysUser]

	// ExistsByUsername 检查用户名是否已存在，可选排除指定用户 ID。
	ExistsByUsername(ctx context.Context, username string, excludeID ...uint64) (bool, error)
	// ExistsByEmail 检查邮箱是否已存在，可选排除指定用户 ID。
	ExistsByEmail(ctx context.Context, email string, excludeID ...uint64) (bool, error)
	// ExistsByPhone 检查手机号是否已存在，可选排除指定用户 ID。
	ExistsByPhone(ctx context.Context, phone string, excludeID ...uint64) (bool, error)
	// FindDetailByID 根据用户 ID 查询详情，并加载角色等关联数据。
	FindDetailByID(ctx context.Context, id uint64) (*entity.SysUser, error)
	// List 根据查询条件分页获取用户列表，并返回总数。
	List(ctx context.Context, req *ListReq) ([]*entity.SysUser, int64, error)
	// ReplaceRoles 重置用户角色关联，通常用于分配角色场景。
	ReplaceRoles(ctx context.Context, userID uint64, roleIds []uint64, createdBy *uint64) error
	// DeleteRolesByUserIds 根据用户 ID 集合删除角色关联，通常用于删除用户前清理关系。
	DeleteRolesByUserIds(ctx context.Context, userIds []uint64) error
}

type repo struct {
	*repository.Impl[entity.SysUser]
}

func NewRepo(db *gorm.DB, batchSize int) Repo {
	return &repo{
		Impl: repository.NewImpl[entity.SysUser](db, batchSize),
	}
}

func (r *repo) ExistsByUsername(ctx context.Context, username string, excludeID ...uint64) (bool, error) {
	if username == "" {
		return false, nil
	}
	return r.Exists(ctx, "username", username, excludeID...)
}

func (r *repo) ExistsByEmail(ctx context.Context, email string, excludeID ...uint64) (bool, error) {
	if email == "" {
		return false, nil
	}
	return r.Exists(ctx, "email", email, excludeID...)
}

func (r *repo) ExistsByPhone(ctx context.Context, phone string, excludeID ...uint64) (bool, error) {
	if phone == "" {
		return false, nil
	}
	return r.Exists(ctx, "phone", phone, excludeID...)
}

func (r *repo) FindDetailByID(ctx context.Context, id uint64) (*entity.SysUser, error) {
	var user entity.SysUser
	err := r.GetWithModel(ctx).
		Preload("Roles").
		Where("id = ?", id).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *repo) List(ctx context.Context, req *ListReq) ([]*entity.SysUser, int64, error) {
	query := r.buildListQuery(ctx, req)

	var total int64
	if err := query.Session(&gorm.Session{}).Distinct("sys_user.id").Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return make([]*entity.SysUser, 0), 0, nil
	}

	var users []*entity.SysUser
	offset := (req.Page - 1) * req.PageSize
	err := query.
		Preload("Roles").
		Distinct("sys_user.id").
		Order("sys_user.id DESC").
		Offset(offset).
		Limit(req.PageSize).
		Find(&users).Error
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}

func (r *repo) ReplaceRoles(ctx context.Context, userID uint64, roleIds []uint64, createdBy *uint64) error {
	return r.Get(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&entity.SysUserRole{}).Error; err != nil {
			return err
		}
		if len(roleIds) == 0 {
			return nil
		}

		relations := make([]*entity.SysUserRole, 0, len(roleIds))
		for _, roleID := range roleIds {
			relations = append(relations, &entity.SysUserRole{
				UserID:    userID,
				RoleID:    roleID,
				CreatedBy: createdBy,
			})
		}
		return tx.Create(&relations).Error
	})
}

func (r *repo) DeleteRolesByUserIds(ctx context.Context, userIds []uint64) error {
	if len(userIds) == 0 {
		return nil
	}
	return r.Get(ctx).Where("user_id IN ?", userIds).Delete(&entity.SysUserRole{}).Error
}

func (r *repo) buildListQuery(ctx context.Context, req *ListReq) *gorm.DB {
	db := r.GetWithModel(ctx)
	if req == nil {
		return db
	}
	if req.Username != "" {
		db = db.Where("username LIKE ?", "%"+req.Username+"%")
	}
	if req.Nickname != "" {
		db = db.Where("nickname LIKE ?", "%"+req.Nickname+"%")
	}
	if req.Email != "" {
		db = db.Where("email LIKE ?", "%"+req.Email+"%")
	}
	if req.Phone != "" {
		db = db.Where("phone LIKE ?", "%"+req.Phone+"%")
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}
	if req.RoleID > 0 {
		db = db.Joins("JOIN sys_user_role ON sys_user_role.user_id = sys_user.id").Where("sys_user_role.role_id = ?", req.RoleID)
	}
	return db
}
