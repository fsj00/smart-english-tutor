package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/fsj00/smart-english-tutor/internal/config"
	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/repository"
	"github.com/google/uuid"
)

// ChatService AI对话服务
type ChatService struct {
	conversationRepo *repository.ConversationRepository
	userRepo         *repository.UserRepository
	materialRepo     *repository.MaterialRepository
	cfg              *config.Config
}

// NewChatService 创建对话服务实例
func NewChatService(
	conversationRepo *repository.ConversationRepository,
	userRepo *repository.UserRepository,
	materialRepo *repository.MaterialRepository,
	cfg *config.Config,
) *ChatService {
	return &ChatService{
		conversationRepo: conversationRepo,
		userRepo:         userRepo,
		materialRepo:     materialRepo,
		cfg:              cfg,
	}
}

// CreateSession 创建对话会话
func (s *ChatService) CreateSession(ctx context.Context, userID uint64, req *model.CreateSessionRequest) (*model.CreateSessionResponse, error) {
	sessionID := uuid.New().String()

	var materialID *uint64
	if req.MaterialID > 0 {
		materialID = &req.MaterialID
	}

	// 创建系统消息
	systemContent := s.generateSystemPrompt(req.Scenario)
	conversation := &model.ConversationHistory{
		UserID:      userID,
		SessionID:   sessionID,
		MaterialID:  materialID,
		Role:        model.ConversationRoleSystem,
		Content:     systemContent,
		ContentType: model.ContentTypeText,
		CreatedAt:   time.Now(),
	}

	if err := s.conversationRepo.Create(ctx, conversation); err != nil {
		return nil, err
	}

	// 获取欢迎消息
	welcomeMessage := s.generateWelcomeMessage(req.Scenario)

	return &model.CreateSessionResponse{
		SessionID:      sessionID,
		WelcomeMessage: welcomeMessage,
	}, nil
}

// SendMessage 发送文本消息
func (s *ChatService) SendMessage(ctx context.Context, userID uint64, req *model.SendMessageRequest) (*model.SendMessageResponse, error) {
	// 保存用户消息
	userMsg := &model.ConversationHistory{
		UserID:      userID,
		SessionID:   req.SessionID,
		Role:        model.ConversationRoleUser,
		Content:     req.Message,
		ContentType: model.ContentTypeText,
		CreatedAt:   time.Now(),
	}
	if err := s.conversationRepo.Create(ctx, userMsg); err != nil {
		return nil, err
	}

	// 获取对话上下文
	context, err := s.getConversationContext(ctx, req.SessionID)
	if err != nil {
		return nil, err
	}

	// 调用AI生成回复
	aiResponse, err := s.callAI(ctx, context, req.Message)
	if err != nil {
		return nil, err
	}

	// 保存AI回复
	aiMsg := &model.ConversationHistory{
		UserID:      userID,
		SessionID:   req.SessionID,
		Role:        model.ConversationRoleAssistant,
		Content:     aiResponse.Content,
		ContentType: model.ContentTypeText,
		TokensUsed:  aiResponse.TokensUsed,
		LatencyMs:   aiResponse.LatencyMs,
		CreatedAt:   time.Now(),
	}
	if err := s.conversationRepo.Create(ctx, aiMsg); err != nil {
		return nil, err
	}

	return &model.SendMessageResponse{
		MessageID:   fmt.Sprintf("%d", aiMsg.ID),
		Role:        model.ConversationRoleAssistant,
		Content:     aiResponse.Content,
		Suggestions: aiResponse.Suggestions,
		GrammarTips: aiResponse.GrammarTips,
	}, nil
}

// GetChatHistory 获取对话历史
func (s *ChatService) GetChatHistory(ctx context.Context, userID uint64, req *model.ChatHistoryRequest) (*model.ChatHistoryData, error) {
	conversations, err := s.conversationRepo.GetBySessionID(ctx, req.SessionID, req.Limit, req.BeforeID)
	if err != nil {
		return nil, err
	}

	messages := make([]*model.ChatMessageResponse, len(conversations))
	for i, c := range conversations {
		messages[i] = c.ToChatMessageResponse()
	}

	// 检查是否还有更多
	hasMore := len(conversations) == req.Limit

	return &model.ChatHistoryData{
		Messages: messages,
		HasMore:  hasMore,
	}, nil
}

// EndSession 结束会话
func (s *ChatService) EndSession(ctx context.Context, userID uint64, req *model.EndSessionRequest) error {
	// 可以在这里添加会话结束的处理逻辑
	// 例如：生成学习报告、保存会话摘要等
	return nil
}

// generateSystemPrompt 生成系统提示词
func (s *ChatService) generateSystemPrompt(scenario string) string {
	basePrompt := `You are a friendly and patient English tutor. Your role is to help students practice English conversation.

Guidelines:
1. Always respond in English, but you can provide Chinese translations for difficult words or phrases
2. Be encouraging and supportive
3. Correct grammar mistakes gently
4. Keep responses concise (2-4 sentences for beginners)
5. Ask follow-up questions to keep the conversation going
6. Adapt your language level to the student's ability`

	if scenario != "" {
		basePrompt += fmt.Sprintf("\n\nCurrent scenario: %s", scenario)
	}

	return basePrompt
}

// generateWelcomeMessage 生成欢迎消息
func (s *ChatService) generateWelcomeMessage(scenario string) string {
	if scenario != "" {
		return fmt.Sprintf("Welcome! Let's practice English in the context of: %s. How would you like to start?", scenario)
	}
	return "Hello! I'm your English tutor. What would you like to practice today?"
}

// getConversationContext 获取对话上下文
func (s *ChatService) getConversationContext(ctx context.Context, sessionID string) (*model.ConversationContext, error) {
	// 获取最近10条对话记录作为上下文
	history, err := s.conversationRepo.GetRecentContext(ctx, sessionID, 10)
	if err != nil {
		return nil, err
	}

	context := &model.ConversationContext{
		SessionID: sessionID,
		History:   []model.MessagePair{},
	}

	// 转换为消息对
	for i := 0; i < len(history)-1; i++ {
		if history[i].Role == model.ConversationRoleUser && history[i+1].Role == model.ConversationRoleAssistant {
			context.History = append(context.History, model.MessagePair{
				User:      history[i].Content,
				Assistant: history[i+1].Content,
			})
		}
	}

	return context, nil
}

// AIResponse AI响应结构
type AIResponse struct {
	Content     string
	TokensUsed  int
	LatencyMs   int
	Suggestions []string
	GrammarTips string
}

// callAI 调用AI服务
func (s *ChatService) callAI(ctx context.Context, context *model.ConversationContext, message string) (*AIResponse, error) {
	startTime := time.Now()

	// 这里应该调用实际的AI服务（如阿里云、火山引擎等）
	// 目前使用模拟响应

	// 模拟延迟
	time.Sleep(500 * time.Millisecond)

	// 生成模拟响应
	response := s.generateMockResponse(message)

	latency := int(time.Since(startTime).Milliseconds())

	return &AIResponse{
		Content:     response,
		TokensUsed:  len(message) + len(response),
		LatencyMs:   latency,
		Suggestions: []string{"Try asking about hobbies", "Practice introducing yourself"},
		GrammarTips: "Remember to use 'I am' instead of 'I is'",
	}, nil
}

// generateMockResponse 生成模拟响应
func (s *ChatService) generateMockResponse(message string) string {
	// 简单的模拟响应逻辑
	responses := []string{
		"That's interesting! Tell me more about that.",
		"Great job! Your English is improving. Let's practice some more.",
		"I understand. Can you explain that in another way?",
		"Excellent! You're doing well. Keep practicing!",
		"That's a good point. What do you think about...?",
	}

	// 根据消息长度选择响应
	index := len(message) % len(responses)
	return responses[index]
}

// ProcessAudioMessage 处理语音消息
func (s *ChatService) ProcessAudioMessage(ctx context.Context, userID uint64, sessionID string, audioData []byte) (*model.SendAudioMessageResponse, error) {
	// 这里应该调用语音识别服务
	// 模拟语音识别结果
	transcription := "Hello, how are you today?"

	// 保存用户消息
	userMsg := &model.ConversationHistory{
		UserID:      userID,
		SessionID:   sessionID,
		Role:        model.ConversationRoleUser,
		Content:     transcription,
		ContentType: model.ContentTypeAudio,
		CreatedAt:   time.Now(),
	}
	if err := s.conversationRepo.Create(ctx, userMsg); err != nil {
		return nil, err
	}

	// 获取对话上下文
	context, err := s.getConversationContext(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	// 调用AI生成回复
	aiResponse, err := s.callAI(ctx, context, transcription)
	if err != nil {
		return nil, err
	}

	// 保存AI回复
	aiMsg := &model.ConversationHistory{
		UserID:      userID,
		SessionID:   sessionID,
		Role:        model.ConversationRoleAssistant,
		Content:     aiResponse.Content,
		ContentType: model.ContentTypeText,
		TokensUsed:  aiResponse.TokensUsed,
		LatencyMs:   aiResponse.LatencyMs,
		CreatedAt:   time.Now(),
	}
	if err := s.conversationRepo.Create(ctx, aiMsg); err != nil {
		return nil, err
	}

	return &model.SendAudioMessageResponse{
		MessageID:     fmt.Sprintf("%d", aiMsg.ID),
		Transcription: transcription,
		Role:          model.ConversationRoleAssistant,
		Content:       aiResponse.Content,
		PronunciationScore: &model.PronunciationScore{
			Overall:  85.5,
			Accuracy: 88.0,
			Fluency:  83.0,
		},
	}, nil
}

// GetSessionList 获取用户的会话列表
func (s *ChatService) GetSessionList(ctx context.Context, userID uint64) ([]string, error) {
	return s.conversationRepo.GetSessionList(ctx, int64(userID))
}

// DeleteSession 删除会话
func (s *ChatService) DeleteSession(ctx context.Context, userID uint64, sessionID string) error {
	return s.conversationRepo.DeleteBySessionID(ctx, sessionID)
}

// WebSocketHandler WebSocket处理器
type WebSocketHandler struct {
	service *ChatService
}

// NewWebSocketHandler 创建WebSocket处理器
func NewWebSocketHandler(service *ChatService) *WebSocketHandler {
	return &WebSocketHandler{service: service}
}

// HandleMessage 处理WebSocket消息
func (h *WebSocketHandler) HandleMessage(ctx context.Context, userID uint64, sessionID string, msgType string, content string) (*model.WebSocketMessage, error) {
	switch msgType {
	case "text":
		req := &model.SendMessageRequest{
			SessionID: sessionID,
			Message:   content,
		}
		resp, err := h.service.SendMessage(ctx, userID, req)
		if err != nil {
			return &model.WebSocketMessage{
				Type:  "error",
				Error: err.Error(),
			}, nil
		}
		return &model.WebSocketMessage{
			Type:      "text",
			Content:   resp.Content,
			MessageID: resp.MessageID,
		}, nil

	case "audio":
		// 处理音频消息
		resp, err := h.service.ProcessAudioMessage(ctx, userID, sessionID, []byte(content))
		if err != nil {
			return &model.WebSocketMessage{
				Type:  "error",
				Error: err.Error(),
			}, nil
		}
		return &model.WebSocketMessage{
			Type:      "text",
			Content:   resp.Content,
			MessageID: resp.MessageID,
		}, nil

	default:
		return nil, errors.New("unsupported message type")
	}
}
