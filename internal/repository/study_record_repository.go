package repository

import (
	"context"
	"errors"
	"time"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"gorm.io/gorm"
)

// StudyRecordRepository 学习记录数据访问层
type StudyRecordRepository struct {
	db *gorm.DB
}

// NewStudyRecordRepository 创建学习记录仓库实例
func NewStudyRecordRepository(db *gorm.DB) *StudyRecordRepository {
	return &StudyRecordRepository{db: db}
}

// Create 创建学习记录
func (r *StudyRecordRepository) Create(ctx context.Context, record *model.StudyRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetByID 根据ID获取学习记录
func (r *StudyRecordRepository) GetByID(ctx context.Context, id int64) (*model.StudyRecord, error) {
	var record model.StudyRecord
	err := r.db.WithContext(ctx).Preload("Material").First(&record, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

// ListByUser 获取用户的学习记录列表
func (r *StudyRecordRepository) ListByUser(ctx context.Context, userID int64, recordType string, page, pageSize int) ([]model.StudyRecord, int64, error) {
	var records []model.StudyRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&model.StudyRecord{}).
		Preload("Material").
		Where("user_id = ?", userID)

	if recordType != "" {
		query = query.Where("record_type = ?", recordType)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&records).Error

	return records, total, err
}

// GetTodaySummary 获取今日学习摘要
func (r *StudyRecordRepository) GetTodaySummary(ctx context.Context, userID int64) (*model.TodayStudySummary, error) {
	today := time.Now().Format("2006-01-02")
	summary := &model.TodayStudySummary{}

	// 获取今日总时长和记录数
	var result struct {
		TotalDuration int
		RecordCount   int
	}
	err := r.db.WithContext(ctx).Model(&model.StudyRecord{}).
		Select("COALESCE(SUM(duration_sec), 0) as total_duration, COUNT(*) as record_count").
		Where("user_id = ? AND study_date = ?", userID, today).
		Scan(&result).Error
	if err != nil {
		return nil, err
	}

	summary.TotalDurationMin = result.TotalDuration / 60
	summary.RecordCount = result.RecordCount

	// 获取对话次数
	var dialogueCount int64
	if err := r.db.WithContext(ctx).Model(&model.StudyRecord{}).
		Where("user_id = ? AND study_date = ? AND record_type = ?", userID, today, model.StudyRecordTypeDialogue).
		Count(&dialogueCount).Error; err != nil {
		return nil, err
	}
	summary.DialogueCount = int(dialogueCount)

	// 获取词汇学习数
	var vocabCount int64
	if err := r.db.WithContext(ctx).Model(&model.StudyRecord{}).
		Where("user_id = ? AND study_date = ? AND record_type = ?", userID, today, model.StudyRecordTypeVocabulary).
		Count(&vocabCount).Error; err != nil {
		return nil, err
	}
	summary.VocabularyCount = int(vocabCount)

	return summary, nil
}

// GetByDateRange 获取日期范围内的学习记录
func (r *StudyRecordRepository) GetByDateRange(ctx context.Context, userID int64, startDate, endDate string) ([]model.StudyRecord, error) {
	var records []model.StudyRecord
	err := r.db.WithContext(ctx).
		Preload("Material").
		Where("user_id = ? AND study_date >= ? AND study_date <= ?", userID, startDate, endDate).
		Order("created_at DESC").
		Find(&records).Error
	return records, err
}

// GetRecentRecords 获取最近的学习记录
func (r *StudyRecordRepository) GetRecentRecords(ctx context.Context, userID int64, limit int) ([]model.StudyRecord, error) {
	var records []model.StudyRecord
	err := r.db.WithContext(ctx).
		Preload("Material").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&records).Error
	return records, err
}

// CountByUser 获取用户的学习记录总数
func (r *StudyRecordRepository) CountByUser(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.StudyRecord{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

// CountByType 获取用户某类型学习记录数
func (r *StudyRecordRepository) CountByType(ctx context.Context, userID int64, recordType string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&model.StudyRecord{}).
		Where("user_id = ? AND record_type = ?", userID, recordType).
		Count(&count).Error
	return count, err
}
