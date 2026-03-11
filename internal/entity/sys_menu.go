package entity

import (
	"time"

	"gorm.io/gorm"
)

// SysMenu 系统菜单表
type SysMenu struct {
	ID           uint64         `gorm:"primarykey" json:"id"`
	ParentID     uint64         `gorm:"type:bigint;not null;default:0;index:idx_parent_sort,priority:1;comment:父菜单ID（0为顶级菜单）" json:"parent_id"`
	MenuType     int8           `gorm:"type:tinyint;not null;index:idx_menu_type;comment:菜单类型：0-目录，1-菜单，2-按钮" json:"menu_type"`
	MenuName     string         `gorm:"type:varchar(50);not null;comment:菜单名称" json:"menu_name"`
	MenuCode     string         `gorm:"type:varchar(64);uniqueIndex:uk_menu_code;comment:菜单编码/权限标识" json:"menu_code"`
	Path         string         `gorm:"type:varchar(128);comment:路由路径" json:"path"`
	Component    string         `gorm:"type:varchar(128);comment:组件路径" json:"component"`
	Redirect     string         `gorm:"type:varchar(128);comment:重定向路径" json:"redirect"`
	Icon         string         `gorm:"type:varchar(128);comment:菜单图标" json:"icon"`
	Sort         int            `gorm:"type:int;not null;default:0;index:idx_parent_sort,priority:2;comment:排序" json:"sort"`
	Visible      int8           `gorm:"type:tinyint;not null;default:1;comment:是否可见：0-隐藏，1-显示" json:"visible"`
	Status       int8           `gorm:"type:tinyint;not null;default:1;index:idx_status;comment:状态：0-禁用，1-启用" json:"status"`
	KeepAlive    int8           `gorm:"type:tinyint;not null;default:0;comment:是否缓存：0-否，1-是" json:"keep_alive"`
	AlwaysShow   int8           `gorm:"type:tinyint;not null;default:0;comment:是否总是显示：0-否，1-是" json:"always_show"`
	ExternalLink int8           `gorm:"type:tinyint;not null;default:0;comment:是否外链：0-否，1-是" json:"external_link"`
	Remark       string         `gorm:"type:varchar(255);comment:备注" json:"remark"`
	Children     []*SysMenu     `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	Roles        []*SysRole     `gorm:"many2many:sys_role_menu;foreignKey:ID;joinForeignKey:MenuID;References:ID;joinReferences:RoleID" json:"roles,omitempty"`
	CreatedBy    *uint64        `gorm:"comment:创建人ID" json:"created_by"`
	UpdatedBy    *uint64        `gorm:"comment:更新人ID" json:"updated_by"`
	CreatedAt    time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt    time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 指定表名
func (SysMenu) TableName() string {
	return "sys_menu"
}
