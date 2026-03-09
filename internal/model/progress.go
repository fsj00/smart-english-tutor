package model

import (
	"time"
)

// StudentProgress 学生学习进度模型
type StudentProgress struct {
	ID                 uint64     `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID             uint64     `gorm:"not null;index:idx_user_material,unique" json:"user_id"`
	MaterialID         uint64     `gorm:"not null;index:idx_user_material,unique" json:"material_id"`
	Status             string     `gorm:"size:20;default:'not_started'" json:"status"`
	CompletionPercent  float64    `gorm:"type:decimal(5,2);default:0.00" json:"completion_percent"`
	CurrentSection     int        `gorm:"default:0" json:"current_section"`
	TotalSections      int        `gorm:"default:0" json:"total_sections"`
	StudyCount         int        `gorm:"default:0" json:"study_count"`
	LastStudyAt        *time.Time `json:"last_study_at"`
	CompletedAt        *time.Time `json:"completed_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`

	// 关联
	Material *Material `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
}

// TableName 指定表名
func (StudentProgress) TableName() string {
	return "student_progress"
}

// ProgressOverview 进度概览
type ProgressOverview struct {
	TotalMaterials    int64   `json:"total_materials"`
	CompletedCount    int64   `json:"completed_count"`
	InProgressCount   int64   `json:"in_progress_count"`
	TotalStudyMin     int64   `json:"total_study_min"`
	StreakDays        int     `json:"streak_days"`
	TodayStudyMin     int     `json:"today_study_min"`
	WeeklyProgress    []DailyProgress `json:"weekly_progress"`
}

// DailyProgress 每日进度
type DailyProgress struct {
	Date      string `json:"date"`
	StudyMin  int    `json:"study_min"`
}

// ProgressListItem 进度列表项
type ProgressListItem struct {
	ID                uint64           `json:"id"`
	MaterialID        uint64           `json:"material_id"`
	Title             string           `json:"title"`
	Category          string           `json:"category"`
	Difficulty        string           `json:"difficulty"`
	CoverImage        string           `json:"cover_image"`
	Status            string           `json:"status"`
	CompletionPercent float64          `json:"completion_percent"`
	CurrentSection    int              `json:"current_section"`
	TotalSections     int              `json:"total_sections"`
	StudyCount        int              `json:"study_count"`
	LastStudyAt       *time.Time       `json:"last_study_at"`
	CompletedAt       *time.Time       `json:"completed_at"`
}

// ProgressStats 进度统计
type ProgressStats struct {
	StudyDurationMin int     `json:"study_duration_min"`
	DialogueCount    int     `json:"dialogue_count"`
	VocabularyCount  int     `json:"vocabulary_count"`
	PronunciationAvg float64 `json:"pronunciation_avg"`
	GrammarAvg       float64 `json:"grammar_avg"`
	StreakDays       int     `json:"streak_days"`
}

// StartMaterialRequest 开始学习请求
type StartMaterialRequest struct {
	MaterialID uint64 `json:"material_id" binding:"required"`
}

// UpdateProgressRequest 更新进度请求
type UpdateProgressRequest struct {
	MaterialID        uint64  `json:"material_id" binding:"required"`
	CurrentSection    int     `json:"current_section" binding:"min=0"`
	CompletionPercent float64 `json:"completion_percent" binding:"min=0,max=100"`
}

// CompleteMaterialRequest 完成学习请求
type CompleteMaterialRequest struct {
	MaterialID uint64 `json:"material_id" binding:"required"`
}

// LearningStats 学习统计模型
type LearningStats struct {
	ID                 uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID             uint64    `gorm:"not null;index:idx_user_date,unique" json:"user_id"`
	StatDate           string    `gorm:"type:date;not null;index:idx_user_date,unique" json:"stat_date"`
	StudyDurationMin   int       `gorm:"default:0" json:"study_duration_min"`
	DialogueCount      int       `gorm:"default:0" json:"dialogue_count"`
	VocabularyCount    int       `gorm:"default:0" json:"vocabulary_count"`
	PronunciationAvg   float64   `gorm:"type:decimal(4,2)" json:"pronunciation_avg"`
	GrammarAvg         float64   `gorm:"type:decimal(4,2)" json:"grammar_avg"`
	StreakDays         int       `gorm:"default:0" json:"streak_days"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// TableName 指定表名
func (LearningStats) TableName() string {
	return "learning_stats"
}

// StatsQueryRequest 统计查询请求
type StatsQueryRequest struct {
	StartDate string `form:"start_date" binding:"required"`
	EndDate   string `form:"end_date" binding:"required"`
}

// StatsQueryData 统计查询数据
type StatsQueryData struct {
	Stats []DailyStats `json:"stats"`
}

// DailyStats 每日统计
type DailyStats struct {
	Date             string  `json:"date"`
	StudyDurationMin int     `json:"study_duration_min"`
	DialogueCount    int     `json:"dialogue_count"`
	VocabularyCount  int     `json:"vocabulary_count"`
	PronunciationAvg float64 `json:"pronunciation_avg"`
	GrammarAvg       float64 `json:"grammar_avg"`
	StreakDays       int     `json:"streak_days"`
}
