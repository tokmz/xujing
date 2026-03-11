package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type Repo[T schema.Tabler] interface {
	// --- 底层访问 ---

	// Get 获取gorm.DB实例
	Get(ctx context.Context) *gorm.DB

	// GetWithModel 获取gorm.DB实例并绑定模型
	GetWithModel(ctx context.Context) *gorm.DB

	// WithTx 在事务中执行操作
	WithTx(ctx context.Context, fn func(tx *gorm.DB) error) error

	// --- 写入 ---

	// Create 创建记录
	Create(ctx context.Context, entity *T) error

	// CreateBatch 批量创建记录
	CreateBatch(ctx context.Context, entities []*T) error

	// Save 保存记录（存在则更新，不存在则创建）
	Save(ctx context.Context, entity *T) error

	// Update 更新记录
	// 注意：使用 struct 更新时，GORM 默认不会更新零值字段（如 0, "", false）。
	// 如需更新零值，请使用 UpdateFields 方法。
	Update(ctx context.Context, id uint64, entity *T) error

	// UpdateFields 更新记录的指定字段
	UpdateFields(ctx context.Context, id uint64, fields map[string]any) error

	// UpdateFieldsBatch 批量更新记录的指定字段
	// 注意：分批执行，不在单个事务中。如需事务语义，请使用 WithTx 包装。
	UpdateFieldsBatch(ctx context.Context, ids []uint64, fields map[string]any) error

	// --- 删除 ---

	// Delete 删除记录（软删除）
	Delete(ctx context.Context, id uint64) error

	// DeleteBatch 批量删除记录
	// 注意：分批执行，不在单个事务中。如需事务语义，请使用 WithTx 包装。
	DeleteBatch(ctx context.Context, ids []uint64) error

	// DeletePhysical 物理删除记录
	DeletePhysical(ctx context.Context, id uint64) error

	// DeletePhysicalBatch 批量物理删除记录
	// 注意：分批执行，不在单个事务中。如需事务语义，请使用 WithTx 包装。
	DeletePhysicalBatch(ctx context.Context, ids []uint64) error

	// Restore 恢复记录（软删除恢复）
	Restore(ctx context.Context, id uint64) error

	// RestoreBatch 批量恢复记录
	// 注意：分批执行，不在单个事务中。如需事务语义，请使用 WithTx 包装。
	RestoreBatch(ctx context.Context, ids []uint64) error

	// --- 查询 ---

	// FindByID 根据 ID 查询单条记录，可选指定返回字段
	FindByID(ctx context.Context, id uint64, fields ...string) (*T, error)

	// FindByField 根据字段查询单条记录，可选指定返回字段
	FindByField(ctx context.Context, field string, value any, fields ...string) (*T, error)

	// Exists 判断记录是否存在，可选排除指定 ID。
	Exists(ctx context.Context, field string, value any, excludeID ...uint64) (bool, error)
}
