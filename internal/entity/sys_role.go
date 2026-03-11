package entity

import (
	"time"

	"gorm.io/gorm"
)

// SysRole 系统角色表
type SysRole struct {
	ID        uint64         `gorm:"primarykey" json:"id"`
	RoleName  string         `gorm:"type:varchar(50);not null;comment:角色名称" json:"role_name"`
	RoleCode  string         `gorm:"type:varchar(50);not null;uniqueIndex:uk_role_code;comment:角色编码" json:"role_code"`
	Sort      int            `gorm:"type:int;not null;default:0;comment:排序" json:"sort"`
	Status    int8           `gorm:"type:tinyint;not null;default:1;index:idx_status;comment:状态：0-禁用，1-启用" json:"status"`
	Remark    string         `gorm:"type:varchar(255);comment:备注" json:"remark"`
	Users     []*SysUser     `gorm:"many2many:sys_user_role;foreignKey:ID;joinForeignKey:RoleID;References:ID;joinReferences:UserID" json:"users,omitempty"`
	Menus     []*SysMenu     `gorm:"many2many:sys_role_menu;foreignKey:ID;joinForeignKey:RoleID;References:ID;joinReferences:MenuID" json:"menus,omitempty"`
	CreatedBy *uint64        `gorm:"comment:创建人ID" json:"created_by"`
	UpdatedBy *uint64        `gorm:"comment:更新人ID" json:"updated_by"`
	CreatedAt time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 指定表名
func (SysRole) TableName() string {
	return "sys_role"
}
