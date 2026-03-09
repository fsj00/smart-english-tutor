package service

import (
	"context"
	"errors"
	"time"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/repository"
)

// ProgressService 学习进度服务
type ProgressService struct {
	progressRepo *repository.ProgressRepository
	materialRepo *repository.MaterialRepository
}

// NewProgressService 创建进度服务实例
func NewProgressService(progressRepo *repository.ProgressRepository, materialRepo *repository.MaterialRepository) *ProgressService {
	return &ProgressService{
		progressRepo: progressRepo,
		materialRepo: materialRepo,
	}
}

// GetOverview 获取学习进度概览
func (s *ProgressService) GetOverview(ctx context.Context, userID uint64) (*model.ProgressOverview, error) {
	return s.progressRepo.GetOverview(ctx, int64(userID))
}

// GetProgressList 获取学习进度列表
func (s *ProgressService) GetProgressList(ctx context.Context, userID uint64, page, pageSize int) (*model.ProgressListData, error) {
	progressList, total, err := s.progressRepo.ListByUser(ctx, int64(userID), page, pageSize)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &model.ProgressListData{
		List: progressList,
		Pagination: &model.Pagination{
			Page:       page,
			PageSize:   pageSize,
			Total:      total,
			TotalPages: totalPages,
		},
	}, nil
}

// StartMaterial 开始学习教材
func (s *ProgressService) StartMaterial(ctx context.Context, userID uint64, materialID uint64) error {
	// 检查教材是否存在
	material, err := s.materialRepo.GetByID(ctx, int64(materialID))
	if err != nil {
		return err
	}
	if material == nil {
		return errors.New("material not found")
	}

	// 检查是否已有进度记录
	existing, err := s.progressRepo.GetByUserAndMaterial(ctx, int64(userID), int64(materialID))
	if err != nil {
		return err
	}

	if existing != nil {
		// 如果已经在学习中或已完成，不需要重复开始
		if existing.Status == "in_progress" || existing.Status == "completed" {
			return nil
		}
		// 更新为进行中状态
		existing.Status = "in_progress"
		return s.progressRepo.Update(ctx, existing)
	}

	// 获取总章节数
	totalSections := 0
	if content, ok := material.Content["sections"]; ok {
		if sections, ok := content.(float64); ok {
			totalSections = int(sections)
		}
	}

	// 创建新的进度记录
	progress := &model.StudentProgress{
		UserID:        userID,
		MaterialID:    materialID,
		Status:        "in_progress",
		CurrentSection: 0,
		TotalSections: totalSections,
		StudyCount:    1,
		LastStudyAt:   &[]time.Time{time.Now()}[0],
	}

	return s.progressRepo.Create(ctx, progress)
}

// UpdateProgress 更新学习进度
func (s *ProgressService) UpdateProgress(ctx context.Context, userID uint64, req *model.UpdateProgressRequest) error {
	progress, err := s.progressRepo.GetByUserAndMaterial(ctx, int64(userID), int64(req.MaterialID))
	if err != nil {
		return err
	}
	if progress == nil {
		return errors.New("progress not found, please start the material first")
	}

	progress.CurrentSection = req.CurrentSection
	progress.CompletionPercent = req.CompletionPercent
	now := time.Now()
	progress.LastStudyAt = &now
	progress.StudyCount++

	// 如果完成度达到100%，标记为已完成
	if req.CompletionPercent >= 100 {
		progress.Status = "completed"
		progress.CompletionPercent = 100
		if progress.CompletedAt == nil {
			progress.CompletedAt = &now
		}
	}

	return s.progressRepo.Update(ctx, progress)
}

// CompleteMaterial 完成学习
func (s *ProgressService) CompleteMaterial(ctx context.Context, userID uint64, materialID uint64) error {
	progress, err := s.progressRepo.GetByUserAndMaterial(ctx, int64(userID), int64(materialID))
	if err != nil {
		return err
	}
	if progress == nil {
		return errors.New("progress not found")
	}

	now := time.Now()
	progress.Status = "completed"
	progress.CompletionPercent = 100
	progress.CurrentSection = progress.TotalSections
	progress.LastStudyAt = &now
	if progress.CompletedAt == nil {
		progress.CompletedAt = &now
	}

	return s.progressRepo.Update(ctx, progress)
}

// GetStats 获取学习统计
func (s *ProgressService) GetStats(ctx context.Context, userID uint64, req *model.StatsQueryRequest) (*model.StatsQueryData, error) {
	stats, err := s.progressRepo.GetStatsByDateRange(ctx, int64(userID), req.StartDate, req.EndDate)
	if err != nil {
		return nil, err
	}

	dailyStats := make([]model.DailyStats, len(stats))
	for i, stat := range stats {
		dailyStats[i] = model.DailyStats{
			Date:             stat.StatDate.Format("2006-01-02"),
			StudyDurationMin: stat.StudyDurationMin,
			DialogueCount:    stat.DialogueCount,
			VocabularyCount:  stat.VocabularyCount,
			PronunciationAvg: stat.PronunciationAvg,
			GrammarAvg:       stat.GrammarAvg,
			StreakDays:       stat.StreakDays,
		}
	}

	return &model.StatsQueryData{
		Stats: dailyStats,
	}, nil
}

// RecordStudyActivity 记录学习活动
func (s *ProgressService) RecordStudyActivity(ctx context.Context, userID uint64, durationMin int, activityType string) error {
	today := time.Now()
	stats, err := s.progressRepo.GetOrCreateStats(ctx, int64(userID), today)
	if err != nil {
		return err
	}

	stats.StudyDurationMin += durationMin

	switch activityType {
	case model.StudyRecordTypeDialogue:
		stats.DialogueCount++
	case model.StudyRecordTypeVocabulary:
		stats.VocabularyCount++
	}

	return s.progressRepo.UpdateStats(ctx, stats)
}

// UpdatePronunciationAvg 更新发音平均分
func (s *ProgressService) UpdatePronunciationAvg(ctx context.Context, userID uint64, newScore float64) error {
	today := time.Now()
	stats, err := s.progressRepo.GetOrCreateStats(ctx, int64(userID), today)
	if err != nil {
		return err
	}

	// 计算新的平均分
	if stats.PronunciationAvg == 0 {
		stats.PronunciationAvg = newScore
	} else {
		// 简单移动平均
		stats.PronunciationAvg = (stats.PronunciationAvg + newScore) / 2
	}

	return s.progressRepo.UpdateStats(ctx, stats)
}

// UpdateGrammarAvg 更新语法平均分
func (s *ProgressService) UpdateGrammarAvg(ctx context.Context, userID uint64, newScore float64) error {
	today := time.Now()
	stats, err := s.progressRepo.GetOrCreateStats(ctx, int64(userID), today)
	if err != nil {
		return err
	}

	// 计算新的平均分
	if stats.GrammarAvg == 0 {
		stats.GrammarAvg = newScore
	} else {
		// 简单移动平均
		stats.GrammarAvg = (stats.GrammarAvg + newScore) / 2
	}

	return s.progressRepo.UpdateStats(ctx, stats)
}
