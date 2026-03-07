package rules

import (
	"github.com/casbin/casbin/v3/model"
	"gorm.io/gorm"
)

// Backend 表示策略存储后端类型。
type Backend string

const (
	// BackendCSV 使用本地 CSV 文件作为策略存储，适合开发/测试环境。
	BackendCSV Backend = "csv"
	// BackendGorm 使用 GORM 数据库作为策略存储，适合生产环境。
	BackendGorm Backend = "gorm"
)

// Config 是创建 Manager 时的顶层配置。
//
// 模型来源二选一：
//   - Model：直接传入已构建的 casbin.Model 对象。
//   - ModelPath：从文件路径加载模型（如 "resources/casbin/rbac.conf"）。
//
// 后端按 Backend 字段选择对应子配置（CSV 或 Gorm）。
type Config struct {
	// Backend 指定策略存储后端，取值为 BackendCSV 或 BackendGorm。
	Backend Backend
	// Model 直接传入已构建的 Casbin 模型，与 ModelPath 二选一。
	Model model.Model
	// ModelPath 从文件路径加载 Casbin 模型，与 Model 二选一。
	ModelPath string
	// CSV 为 BackendCSV 后端的专属配置。
	CSV CSVConfig
	// Gorm 为 BackendGorm 后端的专属配置。
	Gorm GormConfig
}

// CSVConfig 是 CSV 后端的配置。
type CSVConfig struct {
	// PolicyPath 为 Casbin 策略文件的路径（如 "resources/casbin/policy.csv"）。
	PolicyPath string
}

// GormConfig 是 GORM 后端的配置。
type GormConfig struct {
	// DB 为已初始化的 GORM 数据库连接，必填。
	DB *gorm.DB
	// TableName 指定策略存储的表名，留空则使用默认表名 "casbin_rule"。
	TableName string
}
