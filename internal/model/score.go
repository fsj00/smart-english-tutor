package model

import (
	"time"
)

// ScoreRecord 评分记录模型
type ScoreRecord struct {
	ID                 uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID             uint64    `gorm:"not null;index" json:"user_id"`
	StudyRecordID      *uint64   `json:"study_record_id"`
	ScoreType          string    `gorm:"size:30;not null" json:"score_type"`
	OverallScore       float64   `gorm:"type:decimal(4,2);not null" json:"overall_score"`
	Details            JSONB     `gorm:"type:jsonb" json:"details"`
	AccuracyScore      float64   `gorm:"type:decimal(4,2)" json:"accuracy_score"`
	FluencyScore       float64   `gorm:"type:decimal(4,2)" json:"fluency_score"`
	CompletenessScore  float64   `gorm:"type:decimal(4,2)" json:"completeness_score"`
	WordScores         JSONB     `gorm:"type:jsonb" json:"word_scores"`
	ErrorCount         int       `json:"error_count"`
	ErrorDetails       JSONB     `gorm:"type:jsonb" json:"error_details"`
	ReferenceText      string    `gorm:"type:text" json:"reference_text"`
	UserAudioURL       string    `gorm:"size:255" json:"user_audio_url"`
	CreatedAt          time.Time `json:"created_at"`
}

// TableName 指定表名
func (ScoreRecord) TableName() string {
	return "score_records"
}

// ScoreType 评分类型
const (
	ScoreTypePronunciation = "pronunciation"
	ScoreTypeGrammar       = "grammar"
	ScoreTypeFluency       = "fluency"
	ScoreTypeCompleteness  = "completeness"
)

// WordScore 单词评分
type WordScore struct {
	Word     string      `json:"word"`
	Score    float64     `json:"score"`
	Phonemes []PhonemeScore `json:"phonemes,omitempty"`
}

// PhonemeScore 音素评分
type PhonemeScore struct {
	Phoneme string  `json:"phoneme"`
	Score   float64 `json:"score"`
}

// GrammarError 语法错误
type GrammarError struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	Position   [2]int `json:"position"`
	Suggestion string `json:"suggestion"`
}

// PronunciationScoreRequest 发音评分请求
type PronunciationScoreRequest struct {
	ReferenceText string `json:"reference_text" binding:"required"`
	AudioURL      string `json:"audio_url" binding:"required"`
}

// PronunciationScoreResponse 发音评分响应
type PronunciationScoreResponse struct {
	OverallScore       float64       `json:"overall_score"`
	AccuracyScore      float64       `json:"accuracy_score"`
	FluencyScore       float64       `json:"fluency_score"`
	CompletenessScore  float64       `json:"completeness_score"`
	WordScores         []WordScore   `json:"word_scores"`
	Suggestions        []string      `json:"suggestions"`
}

// GrammarCheckRequest 语法检查请求
type GrammarCheckRequest struct {
	Text string `json:"text" binding:"required"`
}

// GrammarCheckResponse 语法检查响应
type GrammarCheckResponse struct {
	Score         float64        `json:"score"`
	Errors        []GrammarError `json:"errors"`
	CorrectedText string         `json:"corrected_text"`
}

// ScoreHistoryRequest 评分历史请求
type ScoreHistoryRequest struct {
	ScoreType string `form:"score_type"`
	Page      int    `form:"page,default=1" binding:"min=1"`
	PageSize  int    `form:"page_size,default=20" binding:"min=1,max=100"`
}

// ScoreHistoryItem 评分历史项
type ScoreHistoryItem struct {
	ID                uint64    `json:"id"`
	ScoreType         string    `json:"score_type"`
	OverallScore      float64   `json:"overall_score"`
	ReferenceText     string    `json:"reference_text"`
	UserAudioURL      string    `json:"user_audio_url"`
	CreatedAt         time.Time `json:"created_at"`
}

// ToHistoryItem 转换为历史项
func (s *ScoreRecord) ToHistoryItem() *ScoreHistoryItem {
	return &ScoreHistoryItem{
		ID:            s.ID,
		ScoreType:     s.ScoreType,
		OverallScore:  s.OverallScore,
		ReferenceText: s.ReferenceText,
		UserAudioURL:  s.UserAudioURL,
		CreatedAt:     s.CreatedAt,
	}
}

// ScoreHistoryData 评分历史数据
type ScoreHistoryData struct {
	List       []*ScoreHistoryItem `json:"list"`
	Pagination *Pagination         `json:"pagination"`
}

// ScoreStats 评分统计
type ScoreStats struct {
	TotalRecords      int64   `json:"total_records"`
	AverageScore      float64 `json:"average_score"`
	HighestScore      float64 `json:"highest_score"`
	LowestScore       float64 `json:"lowest_score"`
	RecentImprovement float64 `json:"recent_improvement"`
}

// ScoreTrend 评分趋势
type ScoreTrend struct {
	Date  string  `json:"date"`
	Score float64 `json:"score"`
}

// ScoreTrendData 评分趋势数据
type ScoreTrendData struct {
	Trends []ScoreTrend `json:"trends"`
}

// FluencyScoreRequest 流利度评分请求
type FluencyScoreRequest struct {
	Text     string `json:"text" binding:"required"`
	AudioURL string `json:"audio_url" binding:"required"`
}

// FluencyScoreResponse 流利度评分响应
type FluencyScoreResponse struct {
	OverallScore float64 `json:"overall_score"`
	SpeedScore   float64 `json:"speed_score"`
	PauseScore   float64 `json:"pause_score"`
	RhythmScore  float64 `json:"rhythm_score"`
	Suggestions  []string `json:"suggestions"`
}
