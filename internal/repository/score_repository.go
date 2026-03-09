package repository

import (
	"context"
	"time"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"gorm.io/gorm"
)

// ScoreRepository 评分数据访问层
type ScoreRepository struct {
	db *gorm.DB
}

// NewScoreRepository 创建评分仓库实例
func NewScoreRepository(db *gorm.DB) *ScoreRepository {
	return &ScoreRepository{db: db}
}

// Create 创建评分记录
func (r *ScoreRepository) Create(ctx context.Context, record *model.ScoreRecord) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// GetByID 根据ID获取评分记录
func (r *ScoreRepository) GetByID(ctx context.Context, id int64) (*model.ScoreRecord, error) {
	var record model.ScoreRecord
	err := r.db.WithContext(ctx).First(&record, id).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

// ListByUser 获取用户的评分记录列表
func (r *ScoreRepository) ListByUser(ctx context.Context, userID int64, scoreType string, page, pageSize int) ([]model.ScoreRecord, int64, error) {
	var records []model.ScoreRecord
	var total int64

	query := r.db.WithContext(ctx).Model(&model.ScoreRecord{}).Where("user_id = ?", userID)

	if scoreType != "" {
		query = query.Where("score_type = ?", scoreType)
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

// GetStats 获取评分统计
func (r *ScoreRepository) GetStats(ctx context.Context, userID int64, scoreType string) (*model.ScoreStats, error) {
	stats := &model.ScoreStats{}

	query := r.db.WithContext(ctx).Model(&model.ScoreRecord{}).Where("user_id = ?", userID)
	if scoreType != "" {
		query = query.Where("score_type = ?", scoreType)
	}

	// 获取总记录数
	if err := query.Count(&stats.TotalRecords).Error; err != nil {
		return nil, err
	}

	// 获取平均分
	if err := query.Select("AVG(overall_score)").Scan(&stats.AverageScore).Error; err != nil {
		return nil, err
	}

	// 获取最高分
	if err := query.Select("MAX(overall_score)").Scan(&stats.HighestScore).Error; err != nil {
		return nil, err
	}

	// 获取最低分
	if err := query.Select("MIN(overall_score)").Scan(&stats.LowestScore).Error; err != nil {
		return nil, err
	}

	// 计算最近进步（最近7天平均分 vs 之前7天平均分）
	now := time.Now()
	recentStart := now.AddDate(0, 0, -7)
	previousStart := now.AddDate(0, 0, -14)

	var recentAvg, previousAvg float64

	// 最近7天平均分
	recentQuery := r.db.WithContext(ctx).Model(&model.ScoreRecord{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, recentStart, now)
	if scoreType != "" {
		recentQuery = recentQuery.Where("score_type = ?", scoreType)
	}
	if err := recentQuery.Select("AVG(overall_score)").Scan(&recentAvg).Error; err != nil {
		return nil, err
	}

	// 之前7天平均分
	previousQuery := r.db.WithContext(ctx).Model(&model.ScoreRecord{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, previousStart, recentStart)
	if scoreType != "" {
		previousQuery = previousQuery.Where("score_type = ?", scoreType)
	}
	if err := previousQuery.Select("AVG(overall_score)").Scan(&previousAvg).Error; err != nil {
		return nil, err
	}

	if previousAvg > 0 {
		stats.RecentImprovement = recentAvg - previousAvg
	}

	return stats, nil
}

// GetTrend 获取评分趋势
func (r *ScoreRepository) GetTrend(ctx context.Context, userID int64, scoreType string, startDate, endDate time.Time) ([]model.ScoreTrend, error) {
	var trends []model.ScoreTrend

	query := r.db.WithContext(ctx).Model(&model.ScoreRecord{}).
		Where("user_id = ? AND created_at >= ? AND created_at <= ?", userID, startDate, endDate)

	if scoreType != "" {
		query = query.Where("score_type = ?", scoreType)
	}

	// 按日期分组计算平均分
	type dailyScore struct {
		Date  string  `gorm:"column:date"`
		Score float64 `gorm:"column:avg_score"`
	}

	var results []dailyScore
	err := query.Select("DATE(created_at) as date, AVG(overall_score) as avg_score").
		Group("DATE(created_at)").
		Order("date ASC").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	// 填充缺失日期
	dateMap := make(map[string]float64)
	for _, r := range results {
		dateMap[r.Date] = r.Score
	}

	for d := startDate; !d.After(endDate); d = d.AddDate(0, 0, 1) {
		dateStr := d.Format("2006-01-02")
		score := 0.0
		if s, ok := dateMap[dateStr]; ok {
			score = s
		}
		trends = append(trends, model.ScoreTrend{
			Date:  dateStr,
			Score: score,
		})
	}

	return trends, nil
}

// GetLatestByUserAndType 获取用户最新的评分记录
func (r *ScoreRepository) GetLatestByUserAndType(ctx context.Context, userID int64, scoreType string) (*model.ScoreRecord, error) {
	var record model.ScoreRecord
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND score_type = ?", userID, scoreType).
		Order("created_at DESC").
		First(&record).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

// GetAverageScoreByDateRange 获取日期范围内的平均分
func (r *ScoreRepository) GetAverageScoreByDateRange(ctx context.Context, userID int64, scoreType string, startDate, endDate time.Time) (float64, error) {
	var avgScore float64
	query := r.db.WithContext(ctx).Model(&model.ScoreRecord{}).
		Where("user_id = ? AND created_at >= ? AND created_at <= ?", userID, startDate, endDate)

	if scoreType != "" {
		query = query.Where("score_type = ?", scoreType)
	}

	err := query.Select("AVG(overall_score)").Scan(&avgScore).Error
	return avgScore, err
}
