package rules

import "errors"

// 包级哨兵错误，均可通过 errors.Is 进行匹配。
var (
	// ErrInvalidModelConfig 表示 Model 与 ModelPath 未做到二选一。
	ErrInvalidModelConfig = errors.New("invalid model config")
	// ErrInvalidBackendConfig 表示 Backend 字段为不支持的值。
	ErrInvalidBackendConfig = errors.New("invalid backend config")
	// ErrMissingPolicyPath 表示 CSV 后端未提供策略文件路径。
	ErrMissingPolicyPath = errors.New("missing policy path")
	// ErrMissingDB 表示 GORM 后端未提供 *gorm.DB 实例。
	ErrMissingDB = errors.New("missing gorm db")
)
