package model

import (
	"time"
)

// StudyRecord 学习记录模型
type StudyRecord struct {
	ID          uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint64    `gorm:"not null;index" json:"user_id"`
	MaterialID  *uint64   `gorm:"index" json:"material_id"`
	RecordType  string    `gorm:"size:30;not null" json:"record_type"`
	SectionID   int       `json:"section_id"`
	UserInput   string    `gorm:"type:text" json:"user_input"`
	AIResponse  string    `gorm:"type:text" json:"ai_response"`
	AudioURL    string    `gorm:"size:255" json:"audio_url"`
	DurationSec int       `json:"duration_sec"`
	StudyDate   string    `gorm:"type:date;index" json:"study_date"`
	CreatedAt   time.Time `json:"created_at"`

	// 关联
	Material *Material `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
}

// TableName 指定表名
func (StudyRecord) TableName() string {
	return "study_records"
}

// StudyRecordType 学习记录类型
const (
	StudyRecordTypeDialogue      = "dialogue"
	StudyRecordTypeVocabulary    = "vocabulary"
	StudyRecordTypePronunciation = "pronunciation"
	StudyRecordTypeGrammar       = "grammar"
)

// StudyRecordListRequest 学习记录列表请求
type StudyRecordListRequest struct {
	RecordType string `form:"record_type"`
	Page       int    `form:"page,default=1" binding:"min=1"`
	PageSize   int    `form:"page_size,default=20" binding:"min=1,max=100"`
}

// StudyRecordResponse 学习记录响应
type StudyRecordResponse struct {
	ID          uint64    `json:"id"`
	UserID      uint64    `json:"user_id"`
	MaterialID  *uint64   `json:"material_id"`
	RecordType  string    `json:"record_type"`
	SectionID   int       `json:"section_id"`
	UserInput   string    `json:"user_input"`
	AIResponse  string    `json:"ai_response"`
	AudioURL    string    `json:"audio_url"`
	DurationSec int       `json:"duration_sec"`
	StudyDate   string    `json:"study_date"`
	CreatedAt   time.Time `json:"created_at"`

	// 关联信息
	MaterialTitle *string `json:"material_title,omitempty"`
}

// ToResponse 转换为响应结构
func (r *StudyRecord) ToResponse() *StudyRecordResponse {
	resp := &StudyRecordResponse{
		ID:          r.ID,
		UserID:      r.UserID,
		MaterialID:  r.MaterialID,
		RecordType:  r.RecordType,
		SectionID:   r.SectionID,
		UserInput:   r.UserInput,
		AIResponse:  r.AIResponse,
		AudioURL:    r.AudioURL,
		DurationSec: r.DurationSec,
		StudyDate:   r.StudyDate,
		CreatedAt:   r.CreatedAt,
	}

	if r.Material != nil {
		resp.MaterialTitle = &r.Material.Title
	}

	return resp
}

// StudyRecordListData 学习记录列表数据
type StudyRecordListData struct {
	List       []*StudyRecordResponse `json:"list"`
	Pagination *Pagination            `json:"pagination"`
}

// CreateStudyRecordRequest 创建学习记录请求
type CreateStudyRecordRequest struct {
	MaterialID  uint64 `json:"material_id"`
	RecordType  string `json:"record_type" binding:"required,oneof=dialogue vocabulary pronunciation grammar"`
	SectionID   int    `json:"section_id"`
	UserInput   string `json:"user_input"`
	AIResponse  string `json:"ai_response"`
	AudioURL    string `json:"audio_url"`
	DurationSec int    `json:"duration_sec" binding:"min=0"`
}

// TodayStudySummary 今日学习摘要
type TodayStudySummary struct {
	TotalDurationMin int `json:"total_duration_min"`
	DialogueCount    int `json:"dialogue_count"`
	VocabularyCount  int `json:"vocabulary_count"`
	RecordCount      int `json:"record_count"`
}
