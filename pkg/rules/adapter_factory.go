package rules

import (
	"fmt"
	"strings"

	"github.com/casbin/casbin/v3/persist"
	fileadapter "github.com/casbin/casbin/v3/persist/file-adapter"
	gormadapter "github.com/casbin/gorm-adapter/v3"
)

// newAdapter 根据 cfg.Backend 创建对应的 Casbin 策略适配器。
//
// 支持的后端：
//   - BackendCSV：使用本地 CSV 文件，需提供 cfg.CSV.PolicyPath。
//   - BackendGorm：使用 GORM 数据库，需提供 cfg.Gorm.DB；可选指定 TableName。
func newAdapter(cfg Config) (persist.Adapter, error) {
	switch cfg.Backend {
	case BackendCSV:
		policyPath := strings.TrimSpace(cfg.CSV.PolicyPath)
		if policyPath == "" {
			return nil, fmt.Errorf("%w: csv policy path is required", ErrMissingPolicyPath)
		}
		return fileadapter.NewAdapter(policyPath), nil

	case BackendGorm:
		if cfg.Gorm.DB == nil {
			return nil, fmt.Errorf("%w: gorm db is required", ErrMissingDB)
		}
		tableName := strings.TrimSpace(cfg.Gorm.TableName)
		if tableName != "" {
			// 指定了自定义表名，使用带表名的构造函数。
			a, err := gormadapter.NewAdapterByDBUseTableName(cfg.Gorm.DB, "", tableName)
			if err != nil {
				return nil, fmt.Errorf("create gorm adapter with table %q: %w", tableName, err)
			}
			return a, nil
		}
		// 未指定表名，使用默认表名 "casbin_rule"。
		a, err := gormadapter.NewAdapterByDB(cfg.Gorm.DB)
		if err != nil {
			return nil, fmt.Errorf("create gorm adapter: %w", err)
		}
		return a, nil

	default:
		if cfg.Backend == "" {
			return nil, fmt.Errorf("%w: backend is not set", ErrInvalidBackendConfig)
		}
		return nil, fmt.Errorf("%w: unsupported backend %q", ErrInvalidBackendConfig, cfg.Backend)
	}
}
