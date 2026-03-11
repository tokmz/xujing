package entity

import (
	"time"

	"gorm.io/gorm"
)

// SysConfig 系统配置表（键值对形式存储系统级参数）
type SysConfig struct {
	ID          uint64         `gorm:"primarykey" json:"id"`
	ConfigName  string         `gorm:"type:varchar(100);not null;comment:配置名称" json:"config_name"`
	ConfigKey   string         `gorm:"type:varchar(100);not null;uniqueIndex:uk_config_key;comment:配置键（唯一标识）" json:"config_key"`
	ConfigVal   string         `gorm:"type:text;not null;comment:配置值" json:"config_val"`
	ValueType   string         `gorm:"type:varchar(20);not null;default:'string';comment:值类型：string/number/boolean/json" json:"value_type"`
	ConfigGroup string         `gorm:"column:group;type:varchar(50);not null;default:'default';index:idx_group;comment:配置分组" json:"config_group"`
	Builtin     int8           `gorm:"type:tinyint;not null;default:0;comment:是否内置：0-自定义，1-内置（内置配置不允许删除）" json:"builtin"`
	Remark      string         `gorm:"type:varchar(255);comment:备注" json:"remark"`
	CreatedBy   *uint64        `gorm:"comment:创建人ID" json:"created_by"`
	UpdatedBy   *uint64        `gorm:"comment:更新人ID" json:"updated_by"`
	CreatedAt   time.Time      `gorm:"comment:创建时间" json:"created_at"`
	UpdatedAt   time.Time      `gorm:"comment:更新时间" json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index;comment:删除时间" json:"-"`
}

// TableName 指定表名
func (SysConfig) TableName() string {
	return "sys_config"
}
