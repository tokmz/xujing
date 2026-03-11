package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type Impl[T schema.Tabler] struct {
	db        *gorm.DB
	batchSize int
}

func NewImpl[T schema.Tabler](db *gorm.DB, batchSize int) *Impl[T] {
	return &Impl[T]{db: db, batchSize: batchSize}
}

func (i *Impl[T]) Get(ctx context.Context) *gorm.DB {
	return i.db.WithContext(ctx)
}

func (i *Impl[T]) GetWithModel(ctx context.Context) *gorm.DB {
	return i.Get(ctx).Model(new(T))
}

func (i *Impl[T]) WithTx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return i.db.WithContext(ctx).Transaction(fn)
}

// --- 写入 ---

func (i *Impl[T]) Create(ctx context.Context, entity *T) error {
	return i.GetWithModel(ctx).Create(entity).Error
}

func (i *Impl[T]) CreateBatch(ctx context.Context, entities []*T) error {
	if len(entities) == 0 {
		return nil
	}
	if i.batchSize <= 0 {
		return i.GetWithModel(ctx).Create(entities).Error
	}
	return i.GetWithModel(ctx).CreateInBatches(entities, i.batchSize).Error
}

func (i *Impl[T]) Save(ctx context.Context, entity *T) error {
	// Save 需要基于实体主键生成条件；预先绑定空模型在部分场景会触发
	// "WHERE conditions required"。直接对实体执行 Save 更稳妥。
	return i.Get(ctx).Save(entity).Error
}

func (i *Impl[T]) Update(ctx context.Context, id uint64, entity *T) error {
	return i.GetWithModel(ctx).Where("id = ?", id).Updates(entity).Error
}

func (i *Impl[T]) UpdateFields(ctx context.Context, id uint64, fields map[string]any) error {
	if len(fields) == 0 {
		return nil
	}
	return i.GetWithModel(ctx).Where("id = ?", id).Updates(fields).Error
}

func (i *Impl[T]) UpdateFieldsBatch(ctx context.Context, ids []uint64, fields map[string]any) error {
	if len(ids) == 0 || len(fields) == 0 {
		return nil
	}

	// 如果未设置 batchSize 或数据量小于等于 batchSize，直接一次性更新
	if i.batchSize <= 0 || len(ids) <= i.batchSize {
		return i.GetWithModel(ctx).Where("id IN ?", ids).Updates(fields).Error
	}

	// 分批更新：每批独立执行，避免单个事务过大
	// 注意：这里不使用事务包装，因为：
	// 1. 每个 UPDATE 语句本身是原子的
	// 2. 分批更新通常用于大数据量场景，单个大事务可能导致锁等待
	// 3. 如果需要事务语义，调用方应使用 WithTx 包装
	for j := 0; j < len(ids); j += i.batchSize {
		end := min(j+i.batchSize, len(ids))
		if err := i.GetWithModel(ctx).Where("id IN ?", ids[j:end]).Updates(fields).Error; err != nil {
			// 返回第一个错误，调用方可根据需要决定是否回滚已执行的批次
			return err
		}
	}
	return nil
}

// --- 删除 ---

func (i *Impl[T]) Delete(ctx context.Context, id uint64) error {
	return i.GetWithModel(ctx).Delete(new(T), id).Error
}

func (i *Impl[T]) DeleteBatch(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}

	// 如果未设置 batchSize 或数据量小于等于 batchSize，直接一次性删除
	if i.batchSize <= 0 || len(ids) <= i.batchSize {
		return i.GetWithModel(ctx).Where("id IN ?", ids).Delete(new(T)).Error
	}

	// 分批删除
	for j := 0; j < len(ids); j += i.batchSize {
		end := min(j+i.batchSize, len(ids))
		if err := i.GetWithModel(ctx).Where("id IN ?", ids[j:end]).Delete(new(T)).Error; err != nil {
			return err
		}
	}
	return nil
}

func (i *Impl[T]) DeletePhysical(ctx context.Context, id uint64) error {
	return i.GetWithModel(ctx).Unscoped().Delete(new(T), id).Error
}

func (i *Impl[T]) DeletePhysicalBatch(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}

	// 如果未设置 batchSize 或数据量小于等于 batchSize，直接一次性删除
	if i.batchSize <= 0 || len(ids) <= i.batchSize {
		return i.GetWithModel(ctx).Unscoped().Where("id IN ?", ids).Delete(new(T)).Error
	}

	// 分批物理删除
	for j := 0; j < len(ids); j += i.batchSize {
		end := min(j+i.batchSize, len(ids))
		if err := i.GetWithModel(ctx).Unscoped().Where("id IN ?", ids[j:end]).Delete(new(T)).Error; err != nil {
			return err
		}
	}
	return nil
}

func (i *Impl[T]) Restore(ctx context.Context, id uint64) error {
	return i.GetWithModel(ctx).Unscoped().Where("id = ?", id).Update("deleted_at", nil).Error
}

func (i *Impl[T]) RestoreBatch(ctx context.Context, ids []uint64) error {
	if len(ids) == 0 {
		return nil
	}

	// 如果未设置 batchSize 或数据量小于等于 batchSize，直接一次性恢复
	if i.batchSize <= 0 || len(ids) <= i.batchSize {
		return i.GetWithModel(ctx).Unscoped().Where("id IN ?", ids).Update("deleted_at", nil).Error
	}

	// 分批恢复
	for j := 0; j < len(ids); j += i.batchSize {
		end := min(j+i.batchSize, len(ids))
		if err := i.GetWithModel(ctx).Unscoped().Where("id IN ?", ids[j:end]).Update("deleted_at", nil).Error; err != nil {
			return err
		}
	}
	return nil
}

// --- 查询 ---

func (i *Impl[T]) FindByID(ctx context.Context, id uint64, fields ...string) (*T, error) {
	var entity T
	db := i.GetWithModel(ctx)
	if len(fields) > 0 {
		db = db.Select(fields)
	}
	if err := db.Where("id = ?", id).First(&entity).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

func (i *Impl[T]) FindByField(ctx context.Context, field string, value any, fields ...string) (*T, error) {
	if !isValidFieldName(field) {
		return nil, fmt.Errorf("invalid field name: %s", field)
	}
	var entity T
	db := i.GetWithModel(ctx)
	if len(fields) > 0 {
		db = db.Select(fields)
	}
	if err := db.Where(field+" = ?", value).First(&entity).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

func (i *Impl[T]) Exists(ctx context.Context, field string, value any, excludeID ...uint64) (bool, error) {
	if !isValidFieldName(field) {
		return false, fmt.Errorf("invalid field name: %s", field)
	}
	var count int64
	db := i.GetWithModel(ctx).Where(field+" = ?", value)
	if len(excludeID) > 0 && excludeID[0] > 0 {
		db = db.Where("id <> ?", excludeID[0])
	}
	err := db.Select("id").Limit(1).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// isValidFieldName 验证字段名是否安全（只允许字母、数字、下划线）
func isValidFieldName(field string) bool {
	if field == "" || len(field) > 64 {
		return false
	}
	for _, c := range field {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_') {
			return false
		}
	}
	return true
}

// ErrNotFound 判断是否为记录不存在错误
func ErrNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
