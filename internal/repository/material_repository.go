package repository

import (
	"context"
	"errors"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"gorm.io/gorm"
)

// MaterialRepository 教材数据访问层
type MaterialRepository struct {
	db *gorm.DB
}

// NewMaterialRepository 创建教材仓库实例
func NewMaterialRepository(db *gorm.DB) *MaterialRepository {
	return &MaterialRepository{db: db}
}

// Create 创建教材
func (r *MaterialRepository) Create(ctx context.Context, material *model.Material) error {
	return r.db.WithContext(ctx).Create(material).Error
}

// GetByID 根据ID获取教材
func (r *MaterialRepository) GetByID(ctx context.Context, id int64) (*model.Material, error) {
	var material model.Material
	err := r.db.WithContext(ctx).First(&material, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &material, nil
}

// List 获取教材列表
func (r *MaterialRepository) List(ctx context.Context, filter model.MaterialFilter) ([]model.Material, int64, error) {
	var materials []model.Material
	var total int64

	query := r.db.WithContext(ctx).Model(&model.Material{}).Where("status = ?", 1)

	if filter.Category != "" {
		query = query.Where("category = ?", filter.Category)
	}
	if filter.Difficulty != "" {
		query = query.Where("difficulty = ?", filter.Difficulty)
	}
	if filter.ContentType != "" {
		query = query.Where("content_type = ?", filter.ContentType)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (filter.Page - 1) * filter.PageSize
	err := query.Order("order_num ASC, id ASC").
		Offset(offset).
		Limit(filter.PageSize).
		Find(&materials).Error

	return materials, total, err
}

// GetCategories 获取所有分类
func (r *MaterialRepository) GetCategories(ctx context.Context) ([]string, error) {
	var categories []string
	err := r.db.WithContext(ctx).
		Model(&model.Material{}).
		Where("status = ?", 1).
		Distinct("category").
		Pluck("category", &categories).Error
	return categories, err
}

// GetDifficulties 获取所有难度级别
func (r *MaterialRepository) GetDifficulties(ctx context.Context) ([]string, error) {
	var difficulties []string
	err := r.db.WithContext(ctx).
		Model(&model.Material{}).
		Where("status = ?", 1).
		Distinct("difficulty").
		Pluck("difficulty", &difficulties).Error
	return difficulties, err
}

// Update 更新教材
func (r *MaterialRepository) Update(ctx context.Context, material *model.Material) error {
	return r.db.WithContext(ctx).Save(material).Error
}

// Delete 删除教材（软删除）
func (r *MaterialRepository) Delete(ctx context.Context, id int64) error {
	return r.db.WithContext(ctx).
		Model(&model.Material{}).
		Where("id = ?", id).
		Update("status", 0).Error
}

// GetTotalCount 获取教材总数
func (r *MaterialRepository) GetTotalCount(ctx context.Context) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.Material{}).Where("status = ?", 1).Count(&count).Error
	return count, err
}
