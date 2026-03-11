package entity

import (
	"time"

	"gorm.io/gorm"
)

// SysRoleMenu 角色菜单关联表
type SysRoleMenu struct {
	ID        uint64         `gorm:"primarykey" json:"id"`
	RoleID    uint64         `gorm:"type:bigint;not null;uniqueIndex:uk_role_menu;index:idx_role_id;comment:角色ID" json:"role_id"`
	MenuID    uint64         `gorm:"type:bigint;not null;uniqueIndex:uk_role_menu;index:idx_menu_id;comment:菜单ID" json:"menu_id"`
	CreatedBy *uint64        `gorm:"comment:创建人ID" json:"created_by"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 指定表名
func (SysRoleMenu) TableName() string {
	return "sys_role_menu"
}
