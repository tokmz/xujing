package rules

import (
	"fmt"
	"strings"

	"github.com/casbin/casbin/v3/model"
)

// loadModelFromConf 从 Config 中加载 Casbin 模型。
//
// 约束：cfg.Model 与 cfg.ModelPath 必须二选一：
//   - 两者都设置或都不设置，均返回 ErrInvalidModelConfig。
//   - 优先使用 cfg.Model（内联对象）；否则从 cfg.ModelPath 文件加载。
func loadModelFromConf(cfg Config) (model.Model, error) {
	hasModel := cfg.Model != nil
	hasModelPath := strings.TrimSpace(cfg.ModelPath) != ""

	// XOR 校验：两者相等意味着同时设置或同时为空，均属于无效配置。
	if hasModel == hasModelPath {
		return nil, fmt.Errorf("%w: exactly one of model or model_path must be set", ErrInvalidModelConfig)
	}

	if hasModel {
		return cfg.Model, nil
	}

	// 从文件路径加载模型。
	m, err := model.NewModelFromFile(cfg.ModelPath)
	if err != nil {
		return nil, fmt.Errorf("load model from file %q: %w", cfg.ModelPath, err)
	}
	return m, nil
}
