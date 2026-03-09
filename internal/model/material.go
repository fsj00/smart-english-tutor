package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// JSONB 自定义JSONB类型
type JSONB map[string]interface{}

// Value 实现driver.Valuer接口
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan 实现sql.Scanner接口
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, j)
	case string:
		return json.Unmarshal([]byte(v), j)
	default:
		return errors.New("unsupported type for JSONB")
	}
}

// Material 教材模型
type Material struct {
	ID             uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Title          string    `gorm:"size:200;not null" json:"title"`
	Description    string    `gorm:"type:text" json:"description"`
	Category       string    `gorm:"size:50" json:"category"`
	Difficulty     string    `gorm:"size:20;default:'beginner'" json:"difficulty"`
	ContentType    string    `gorm:"size:20;default:'dialogue'" json:"content_type"`
	CoverImage     string    `gorm:"size:255" json:"cover_image"`
	AudioURL       string    `gorm:"size:255" json:"audio_url"`
	Content        JSONB     `gorm:"type:jsonb;not null" json:"content"`
	Vocabulary     JSONB     `gorm:"type:jsonb" json:"vocabulary"`
	GrammarPoints  JSONB     `gorm:"type:jsonb" json:"grammar_points"`
	DurationMin    int       `json:"duration_min"`
	OrderNum       int       `gorm:"default:0" json:"order_num"`
	Status         int       `gorm:"default:1" json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// TableName 指定表名
func (Material) TableName() string {
	return "materials"
}

// MaterialProgress 教材进度信息
type MaterialProgress struct {
	Status             string  `json:"status"`
	CompletionPercent  float64 `json:"completion_percent"`
	CurrentSection     int     `json:"current_section"`
	TotalSections      int     `json:"total_sections"`
}

// MaterialListResponse 教材列表响应
type MaterialListResponse struct {
	ID                uint64            `json:"id"`
	Title             string            `json:"title"`
	Description       string            `json:"description"`
	Category          string            `json:"category"`
	Difficulty        string            `json:"difficulty"`
	ContentType       string            `json:"content_type"`
	CoverImage        string            `json:"cover_image"`
	DurationMin       int               `json:"duration_min"`
	Progress          *MaterialProgress `json:"progress,omitempty"`
}

// MaterialDetailResponse 教材详情响应
type MaterialDetailResponse struct {
	ID              uint64            `json:"id"`
	Title           string            `json:"title"`
	Description     string            `json:"description"`
	Category        string            `json:"category"`
	Difficulty      string            `json:"difficulty"`
	ContentType     string            `json:"content_type"`
	CoverImage      string            `json:"cover_image"`
	AudioURL        string            `json:"audio_url"`
	Content         JSONB             `json:"content"`
	Vocabulary      JSONB             `json:"vocabulary"`
	GrammarPoints   JSONB             `json:"grammar_points"`
	DurationMin     int               `json:"duration_min"`
	Progress        *MaterialProgress `json:"progress,omitempty"`
}

// ToListResponse 转换为列表响应
func (m *Material) ToListResponse() *MaterialListResponse {
	return &MaterialListResponse{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		Category:    m.Category,
		Difficulty:  m.Difficulty,
		ContentType: m.ContentType,
		CoverImage:  m.CoverImage,
		DurationMin: m.DurationMin,
	}
}

// ToDetailResponse 转换为详情响应
func (m *Material) ToDetailResponse() *MaterialDetailResponse {
	return &MaterialDetailResponse{
		ID:            m.ID,
		Title:         m.Title,
		Description:   m.Description,
		Category:      m.Category,
		Difficulty:    m.Difficulty,
		ContentType:   m.ContentType,
		CoverImage:    m.CoverImage,
		AudioURL:      m.AudioURL,
		Content:       m.Content,
		Vocabulary:    m.Vocabulary,
		GrammarPoints: m.GrammarPoints,
		DurationMin:   m.DurationMin,
	}
}

// MaterialListRequest 教材列表请求
type MaterialListRequest struct {
	Category    string `form:"category"`
	Difficulty  string `form:"difficulty"`
	ContentType string `form:"content_type"`
	Page        int    `form:"page,default=1" binding:"min=1"`
	PageSize    int    `form:"page_size,default=20" binding:"min=1,max=100"`
}

// MaterialListData 教材列表数据
type MaterialListData struct {
	List       []*MaterialListResponse `json:"list"`
	Pagination *Pagination             `json:"pagination"`
}

// Pagination 分页信息
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

// DialogueContent 对话内容结构
type DialogueContent struct {
	Dialogues []DialogueItem `json:"dialogues"`
}

// DialogueItem 对话项
type DialogueItem struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

// VocabularyItem 词汇项
type VocabularyItem struct {
	Word     string `json:"word"`
	Meaning  string `json:"meaning"`
	Phonetic string `json:"phonetic"`
	Example  string `json:"example"`
}

// GrammarPoint 语法要点
type GrammarPoint struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Example     string `json:"example"`
}
