package repository

import (
	"context"
	"errors"
	"time"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"gorm.io/gorm"
)

// ProgressRepository 进度数据访问层
type ProgressRepository struct {
	db *gorm.DB
}

// NewProgressRepository 创建进度仓库实例
func NewProgressRepository(db *gorm.DB) *ProgressRepository {
	return &ProgressRepository{db: db}
}

// GetByUserAndMaterial 获取用户特定教材的学习进度
func (r *ProgressRepository) GetByUserAndMaterial(ctx context.Context, userID, materialID int64) (*model.StudentProgress, error) {
	var progress model.StudentProgress
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND material_id = ?", userID, materialID).
		First(&progress).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &progress, nil
}

// Create 创建学习进度
func (r *ProgressRepository) Create(ctx context.Context, progress *model.StudentProgress) error {
	return r.db.WithContext(ctx).Create(progress).Error
}

// Update 更新学习进度
func (r *ProgressRepository) Update(ctx context.Context, progress *model.StudentProgress) error {
	return r.db.WithContext(ctx).Save(progress).Error
}

// ListByUser 获取用户的所有学习进度
func (r *ProgressRepository) ListByUser(ctx context.Context, userID int64, page, pageSize int) ([]model.MaterialProgress, int64, error) {
	var results []model.MaterialProgress
	var total int64

	query := r.db.WithContext(ctx).Table("student_progress sp").
		Select("sp.id, sp.material_id, m.title, m.category, m.difficulty, m.cover_image, sp.status, sp.completion_percent, sp.current_section, sp.total_sections, sp.study_count, sp.last_study_at, sp.completed_at").
		Joins("JOIN materials m ON sp.material_id = m.id").
		Where("sp.user_id = ?", userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("sp.updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Scan(&results).Error

	return results, total, err
}

// GetOverview 获取学习进度概览
func (r *ProgressRepository) GetOverview(ctx context.Context, userID int64) (*model.ProgressOverview, error) {
	overview := &model.ProgressOverview{}

	// 获取教材总数
	var totalMaterials int64
	if err := r.db.WithContext(ctx).Model(&model.Material{}).Where("status = ?", 1).Count(&totalMaterials).Error; err != nil {
		return nil, err
	}
	overview.TotalMaterials = int(totalMaterials)

	// 获取已完成和进行中的数量
	var completedCount, inProgressCount int64
	if err := r.db.WithContext(ctx).Model(&model.StudentProgress{}).
		Where("user_id = ? AND status = ?", userID, "completed").
		Count(&completedCount).Error; err != nil {
		return nil, err
	}
	if err := r.db.WithContext(ctx).Model(&model.StudentProgress{}).
		Where("user_id = ? AND status = ?", userID, "in_progress").
		Count(&inProgressCount).Error; err != nil {
		return nil, err
	}
	overview.CompletedCount = int(completedCount)
	overview.InProgressCount = int(inProgressCount)

	// 获取总学习时长
	var totalStudyMin int
	if err := r.db.WithContext(ctx).
		Raw("SELECT COALESCE(SUM(study_duration_min), 0) FROM learning_stats WHERE user_id = ?", userID).
		Scan(&totalStudyMin).Error; err != nil {
		return nil, err
	}
	overview.TotalStudyMin = totalStudyMin

	// 获取连续学习天数
	var streakDays int
	var stats model.LearningStats
	if err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("stat_date DESC").
		First(&stats).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		streakDays = 0
	} else {
		streakDays = stats.StreakDays
	}
	overview.StreakDays = streakDays

	// 获取今日学习时长
	today := time.Now().Format("2006-01-02")
	var todayStudyMin int
	if err := r.db.WithContext(ctx).
		Raw("SELECT COALESCE(study_duration_min, 0) FROM learning_stats WHERE user_id = ? AND stat_date = ?", userID, today).
		Scan(&todayStudyMin).Error; err != nil {
		todayStudyMin = 0
	}
	overview.TodayStudyMin = todayStudyMin

	// 获取最近7天的学习进度
	var weeklyProgress []model.DailyProgress
	for i := 6; i >= 0; i-- {
		date := time.Now().AddDate(0, 0, -i).Format("2006-01-02")
		weeklyProgress = append(weeklyProgress, model.DailyProgress{
			Date:     date,
			StudyMin: 0,
		})
	}
	
	var dailyStats []model.LearningStats
	weekAgo := time.Now().AddDate(0, 0, -6).Format("2006-01-02")
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND stat_date >= ?", userID, weekAgo).
		Find(&dailyStats).Error; err != nil {
		return nil, err
	}

	// 填充实际数据
	statsMap := make(map[string]int)
	for _, stat := range dailyStats {
		statsMap[stat.StatDate.Format("2006-01-02")] = stat.StudyDurationMin
	}
	for i := range weeklyProgress {
		if min, ok := statsMap[weeklyProgress[i].Date]; ok {
			weeklyProgress[i].StudyMin = min
		}
	}
	overview.WeeklyProgress = weeklyProgress

	return overview, nil
}

// GetOrCreateStats 获取或创建学习统计
func (r *ProgressRepository) GetOrCreateStats(ctx context.Context, userID int64, date time.Time) (*model.LearningStats, error) {
	var stats model.LearningStats
	statDate := date.Format("2006-01-02")
	
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND stat_date = ?", userID, statDate).
		First(&stats).Error
	
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 创建新的统计记录
			stats = model.LearningStats{
				UserID:   userID,
				StatDate: date,
			}
			if err := r.db.WithContext(ctx).Create(&stats).Error; err != nil {
				return nil, err
			}
			return &stats, nil
		}
		return nil, err
	}
	
	return &stats, nil
}

// UpdateStats 更新学习统计
func (r *ProgressRepository) UpdateStats(ctx context.Context, stats *model.LearningStats) error {
	return r.db.WithContext(ctx).Save(stats).Error
}

// GetStatsByDateRange 获取日期范围内的学习统计
func (r *ProgressRepository) GetStatsByDateRange(ctx context.Context, userID int64, startDate, endDate string) ([]model.LearningStats, error) {
	var stats []model.LearningStats
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND stat_date >= ? AND stat_date <= ?", userID, startDate, endDate).
		Order("stat_date ASC").
		Find(&stats).Error
	return stats, err
}
