package model

import (
	"time"
)

// ConversationHistory 对话历史模型
type ConversationHistory struct {
	ID           uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID       uint64    `gorm:"not null;index" json:"user_id"`
	SessionID    string    `gorm:"size:64;not null;index" json:"session_id"`
	MaterialID   *uint64   `json:"material_id"`
	Role         string    `gorm:"size:20;not null" json:"role"`
	Content      string    `gorm:"type:text;not null" json:"content"`
	ContentType  string    `gorm:"size:20;default:'text'" json:"content_type"`
	AudioURL     string    `gorm:"size:255" json:"audio_url"`
	Emotion      string    `gorm:"size:20" json:"emotion"`
	TokensUsed   int       `json:"tokens_used"`
	LatencyMs    int       `json:"latency_ms"`
	CreatedAt    time.Time `json:"created_at"`

	// 关联
	Material *Material `gorm:"foreignKey:MaterialID" json:"material,omitempty"`
}

// TableName 指定表名
func (ConversationHistory) TableName() string {
	return "conversation_history"
}

// ConversationRole 对话角色
const (
	ConversationRoleUser      = "user"
	ConversationRoleAssistant = "assistant"
	ConversationRoleSystem    = "system"
)

// ContentType 内容类型
const (
	ContentTypeText  = "text"
	ContentTypeAudio = "audio"
)

// ChatSession 对话会话
type ChatSession struct {
	SessionID   string    `json:"session_id"`
	UserID      uint64    `json:"user_id"`
	MaterialID  *uint64   `json:"material_id"`
	Scenario    string    `json:"scenario"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CreateSessionRequest 创建会话请求
type CreateSessionRequest struct {
	MaterialID uint64 `json:"material_id"`
	Scenario   string `json:"scenario"`
}

// CreateSessionResponse 创建会话响应
type CreateSessionResponse struct {
	SessionID      string `json:"session_id"`
	WelcomeMessage string `json:"welcome_message"`
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	SessionID string `json:"session_id" binding:"required"`
	Message   string `json:"message" binding:"required"`
}

// SendMessageResponse 发送消息响应
type SendMessageResponse struct {
	MessageID    string   `json:"message_id"`
	Role         string   `json:"role"`
	Content      string   `json:"content"`
	AudioURL     string   `json:"audio_url,omitempty"`
	Suggestions  []string `json:"suggestions,omitempty"`
	GrammarTips  string   `json:"grammar_tips,omitempty"`
}

// SendAudioMessageRequest 发送语音消息请求
type SendAudioMessageRequest struct {
	SessionID string `form:"session_id" binding:"required"`
}

// SendAudioMessageResponse 发送语音消息响应
type SendAudioMessageResponse struct {
	MessageID          string             `json:"message_id"`
	Transcription      string             `json:"transcription"`
	Role               string             `json:"role"`
	Content            string             `json:"content"`
	AudioURL           string             `json:"audio_url"`
	PronunciationScore *PronunciationScore `json:"pronunciation_score,omitempty"`
}

// PronunciationScore 发音评分
type PronunciationScore struct {
	Overall    float64 `json:"overall"`
	Accuracy   float64 `json:"accuracy"`
	Fluency    float64 `json:"fluency"`
}

// ChatHistoryRequest 获取对话历史请求
type ChatHistoryRequest struct {
	SessionID string `form:"session_id" binding:"required"`
	Limit     int    `form:"limit,default=50" binding:"min=1,max=100"`
	BeforeID  uint64 `form:"before_id"`
}

// ChatMessageResponse 对话消息响应
type ChatMessageResponse struct {
	ID          uint64    `json:"id"`
	SessionID   string    `json:"session_id"`
	Role        string    `json:"role"`
	Content     string    `json:"content"`
	ContentType string    `json:"content_type"`
	AudioURL    string    `json:"audio_url"`
	Emotion     string    `json:"emotion"`
	CreatedAt   time.Time `json:"created_at"`
}

// ToChatMessageResponse 转换为对话消息响应
func (c *ConversationHistory) ToChatMessageResponse() *ChatMessageResponse {
	return &ChatMessageResponse{
		ID:          c.ID,
		SessionID:   c.SessionID,
		Role:        c.Role,
		Content:     c.Content,
		ContentType: c.ContentType,
		AudioURL:    c.AudioURL,
		Emotion:     c.Emotion,
		CreatedAt:   c.CreatedAt,
	}
}

// ChatHistoryData 对话历史数据
type ChatHistoryData struct {
	Messages []*ChatMessageResponse `json:"messages"`
	HasMore  bool                   `json:"has_more"`
}

// WebSocketMessage WebSocket消息
type WebSocketMessage struct {
	Type      string `json:"type"`       // text, audio, error
	Content   string `json:"content"`    // 文本内容或base64音频
	AudioURL  string `json:"audio_url"`  // 音频URL
	MessageID string `json:"message_id"`
	Error     string `json:"error,omitempty"`
}

// EndSessionRequest 结束会话请求
type EndSessionRequest struct {
	SessionID string `json:"session_id" binding:"required"`
}

// ConversationContext 对话上下文
type ConversationContext struct {
	SessionID    string
	UserID       uint64
	MaterialID   *uint64
	History      []MessagePair
	Scenario     string
	EnglishLevel string
}

// MessagePair 消息对
type MessagePair struct {
	User      string
	Assistant string
}
