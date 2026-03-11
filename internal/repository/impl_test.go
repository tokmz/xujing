package repository

import (
	"context"
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// TestEntity 测试实体
type TestEntity struct {
	ID        uint64         `gorm:"primarykey"`
	Name      string         `gorm:"size:100"`
	Status    int8           `gorm:"default:1"`
	CreatedAt time.Time      `gorm:"autoCreateTime"`
	UpdatedAt time.Time      `gorm:"autoUpdateTime"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

func (TestEntity) TableName() string {
	return "test_entities"
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(&TestEntity{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	return db
}

func TestUpdateFieldsBatch(t *testing.T) {
	db := setupTestDB(t)
	repo := NewImpl[TestEntity](db, 100)

	ctx := context.Background()

	// 创建测试数据
	entities := make([]*TestEntity, 250)
	for i := 0; i < 250; i++ {
		entities[i] = &TestEntity{
			Name:   "test",
			Status: 1,
		}
	}

	if err := repo.CreateBatch(ctx, entities); err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 收集 IDs
	ids := make([]uint64, len(entities))
	for i, e := range entities {
		ids[i] = e.ID
	}

	// 测试批量更新
	err := repo.UpdateFieldsBatch(ctx, ids, map[string]any{
		"status": 2,
	})
	if err != nil {
		t.Fatalf("UpdateFieldsBatch failed: %v", err)
	}

	// 验证更新结果
	var count int64
	if err := db.Model(&TestEntity{}).Where("status = ?", 2).Count(&count).Error; err != nil {
		t.Fatalf("failed to count: %v", err)
	}

	if count != 250 {
		t.Errorf("expected 250 updated records, got %d", count)
	}
}

func TestDeleteBatch(t *testing.T) {
	db := setupTestDB(t)
	repo := NewImpl[TestEntity](db, 100)

	ctx := context.Background()

	// 创建测试数据
	entities := make([]*TestEntity, 250)
	for i := 0; i < 250; i++ {
		entities[i] = &TestEntity{
			Name:   "test",
			Status: 1,
		}
	}

	if err := repo.CreateBatch(ctx, entities); err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	// 收集 IDs
	ids := make([]uint64, len(entities))
	for i, e := range entities {
		ids[i] = e.ID
	}

	// 测试批量删除
	err := repo.DeleteBatch(ctx, ids)
	if err != nil {
		t.Fatalf("DeleteBatch failed: %v", err)
	}

	// 验证删除结果（软删除）
	var count int64
	if err := db.Model(&TestEntity{}).Count(&count).Error; err != nil {
		t.Fatalf("failed to count: %v", err)
	}

	if count != 0 {
		t.Errorf("expected 0 active records after soft delete, got %d", count)
	}

	// 验证软删除记录存在
	if err := db.Model(&TestEntity{}).Unscoped().Count(&count).Error; err != nil {
		t.Fatalf("failed to count unscoped: %v", err)
	}

	if count != 250 {
		t.Errorf("expected 250 soft deleted records, got %d", count)
	}
}

func TestRestoreBatch(t *testing.T) {
	db := setupTestDB(t)
	repo := NewImpl[TestEntity](db, 100)

	ctx := context.Background()

	// 创建并删除测试数据
	entities := make([]*TestEntity, 250)
	for i := 0; i < 250; i++ {
		entities[i] = &TestEntity{
			Name:   "test",
			Status: 1,
		}
	}

	if err := repo.CreateBatch(ctx, entities); err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	ids := make([]uint64, len(entities))
	for i, e := range entities {
		ids[i] = e.ID
	}

	// 先删除
	if err := repo.DeleteBatch(ctx, ids); err != nil {
		t.Fatalf("DeleteBatch failed: %v", err)
	}

	// 测试批量恢复
	err := repo.RestoreBatch(ctx, ids)
	if err != nil {
		t.Fatalf("RestoreBatch failed: %v", err)
	}

	// 验证恢复结果
	var count int64
	if err := db.Model(&TestEntity{}).Count(&count).Error; err != nil {
		t.Fatalf("failed to count: %v", err)
	}

	if count != 250 {
		t.Errorf("expected 250 restored records, got %d", count)
	}
}

func TestBatchOperationsWithSmallDataset(t *testing.T) {
	db := setupTestDB(t)
	repo := NewImpl[TestEntity](db, 100)

	ctx := context.Background()

	// 创建少量数据（小于 batchSize）
	entities := make([]*TestEntity, 50)
	for i := 0; i < 50; i++ {
		entities[i] = &TestEntity{
			Name:   "test",
			Status: 1,
		}
	}

	if err := repo.CreateBatch(ctx, entities); err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	ids := make([]uint64, len(entities))
	for i, e := range entities {
		ids[i] = e.ID
	}

	// 测试小数据集批量更新（应该一次性执行）
	err := repo.UpdateFieldsBatch(ctx, ids, map[string]any{
		"status": 2,
	})
	if err != nil {
		t.Fatalf("UpdateFieldsBatch failed: %v", err)
	}

	// 验证结果
	var count int64
	if err := db.Model(&TestEntity{}).Where("status = ?", 2).Count(&count).Error; err != nil {
		t.Fatalf("failed to count: %v", err)
	}

	if count != 50 {
		t.Errorf("expected 50 updated records, got %d", count)
	}
}

func TestBatchOperationsWithZeroBatchSize(t *testing.T) {
	db := setupTestDB(t)
	repo := NewImpl[TestEntity](db, 0) // batchSize = 0，不分批

	ctx := context.Background()

	// 创建测试数据
	entities := make([]*TestEntity, 250)
	for i := 0; i < 250; i++ {
		entities[i] = &TestEntity{
			Name:   "test",
			Status: 1,
		}
	}

	if err := repo.CreateBatch(ctx, entities); err != nil {
		t.Fatalf("failed to create batch: %v", err)
	}

	ids := make([]uint64, len(entities))
	for i, e := range entities {
		ids[i] = e.ID
	}

	// 测试不分批的批量更新
	err := repo.UpdateFieldsBatch(ctx, ids, map[string]any{
		"status": 2,
	})
	if err != nil {
		t.Fatalf("UpdateFieldsBatch failed: %v", err)
	}

	// 验证结果
	var count int64
	if err := db.Model(&TestEntity{}).Where("status = ?", 2).Count(&count).Error; err != nil {
		t.Fatalf("failed to count: %v", err)
	}

	if count != 250 {
		t.Errorf("expected 250 updated records, got %d", count)
	}
}

// 基准测试
func BenchmarkUpdateFieldsBatch(b *testing.B) {
	db := setupTestDB(&testing.T{})
	repo := NewImpl[TestEntity](db, 100)

	ctx := context.Background()

	// 创建测试数据
	entities := make([]*TestEntity, 1000)
	for i := 0; i < 1000; i++ {
		entities[i] = &TestEntity{
			Name:   "test",
			Status: 1,
		}
	}

	if err := repo.CreateBatch(ctx, entities); err != nil {
		b.Fatalf("failed to create batch: %v", err)
	}

	ids := make([]uint64, len(entities))
	for i, e := range entities {
		ids[i] = e.ID
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_ = repo.UpdateFieldsBatch(ctx, ids, map[string]any{
			"status": int8(i % 10),
		})
	}
}
