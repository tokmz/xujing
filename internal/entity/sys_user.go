package entity

import (
	"time"

	"gorm.io/gorm"
)

// SysUser 系统用户表
type SysUser struct {
	ID            uint64         `gorm:"primarykey" json:"id"`
	Username      string         `gorm:"type:varchar(50);not null;uniqueIndex:uk_username;comment:用户名" json:"username"`
	Password      string         `gorm:"type:varchar(255);not null;comment:密码（加密存储）" json:"password"`
	Nickname      string         `gorm:"type:varchar(50);comment:昵称" json:"nickname"`
	Email         string         `gorm:"type:varchar(100);index:idx_email;comment:邮箱" json:"email"`
	Phone         string         `gorm:"type:varchar(20);index:idx_phone;comment:手机号" json:"phone"`
	Avatar        string         `gorm:"type:varchar(255);comment:头像URL" json:"avatar"`
	Gender        int8           `gorm:"type:tinyint;default:0;comment:性别：0-未知，1-男，2-女" json:"gender"`
	Status        int8           `gorm:"type:tinyint;not null;default:1;index:idx_status;comment:状态：0-禁用，1-启用" json:"status"`
	Remark        string         `gorm:"type:varchar(255);comment:备注" json:"remark"`
	LastLoginTime *time.Time     `gorm:"comment:最后登录时间" json:"last_login_time"`
	LastLoginIP   string         `gorm:"type:varchar(50);comment:最后登录IP" json:"last_login_ip"`
	Roles         []*SysRole     `gorm:"many2many:sys_user_role;foreignKey:ID;joinForeignKey:UserID;References:ID;joinReferences:RoleID" json:"roles,omitempty"`
	CreatedBy     *uint64        `gorm:"comment:创建人ID" json:"created_by"`
	UpdatedBy     *uint64        `gorm:"comment:更新人ID" json:"updated_by"`
	CreatedAt     time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 指定表名
func (SysUser) TableName() string {
	return "sys_user"
}
