package entity

import (
	"time"

	"gorm.io/gorm"
)

// SysUserRole 用户角色关联表
type SysUserRole struct {
	ID        uint64         `gorm:"primarykey" json:"id"`
	UserID    uint64         `gorm:"type:bigint;not null;uniqueIndex:uk_user_role;index:idx_user_id;comment:用户ID" json:"user_id"`
	RoleID    uint64         `gorm:"type:bigint;not null;uniqueIndex:uk_user_role;index:idx_role_id;comment:角色ID" json:"role_id"`
	CreatedBy *uint64        `gorm:"comment:创建人ID" json:"created_by"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 指定表名
func (SysUserRole) TableName() string {
	return "sys_user_role"
}
