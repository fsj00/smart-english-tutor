package repository

import (
	"context"

	"github.com/fsj00/smart-english-tutor/internal/model"
	"gorm.io/gorm"
)

// ConversationRepository 对话数据访问层
type ConversationRepository struct {
	db *gorm.DB
}

// NewConversationRepository 创建对话仓库实例
func NewConversationRepository(db *gorm.DB) *ConversationRepository {
	return &ConversationRepository{db: db}
}

// Create 创建对话记录
func (r *ConversationRepository) Create(ctx context.Context, conversation *model.ConversationHistory) error {
	return r.db.WithContext(ctx).Create(conversation).Error
}

// GetBySessionID 获取会话的所有对话记录
func (r *ConversationRepository) GetBySessionID(ctx context.Context, sessionID string, limit int, beforeID int64) ([]model.ConversationHistory, error) {
	var conversations []model.ConversationHistory
	
	query := r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at DESC")
	
	if beforeID > 0 {
		query = query.Where("id < ?", beforeID)
	}
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	err := query.Find(&conversations).Error
	
	// 反转顺序，使其按时间正序排列
	for i, j := 0, len(conversations)-1; i < j; i, j = i+1, j-1 {
		conversations[i], conversations[j] = conversations[j], conversations[i]
	}
	
	return conversations, err
}

// GetRecentByUserID 获取用户最近的对话记录
func (r *ConversationRepository) GetRecentByUserID(ctx context.Context, userID int64, limit int) ([]model.ConversationHistory, error) {
	var conversations []model.ConversationHistory
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&conversations).Error
	return conversations, err
}

// GetSessionList 获取用户的会话列表
func (r *ConversationRepository) GetSessionList(ctx context.Context, userID int64) ([]string, error) {
	var sessions []string
	err := r.db.WithContext(ctx).
		Model(&model.ConversationHistory{}).
		Where("user_id = ?", userID).
		Distinct("session_id").
		Pluck("session_id", &sessions).Error
	return sessions, err
}

// DeleteBySessionID 删除会话的所有对话记录
func (r *ConversationRepository) DeleteBySessionID(ctx context.Context, sessionID string) error {
	return r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Delete(&model.ConversationHistory{}).Error
}

// GetRecentContext 获取最近的对话上下文（用于AI对话）
func (r *ConversationRepository) GetRecentContext(ctx context.Context, sessionID string, limit int) ([]model.ConversationHistory, error) {
	var conversations []model.ConversationHistory
	err := r.db.WithContext(ctx).
		Where("session_id = ?", sessionID).
		Order("created_at DESC").
		Limit(limit).
		Find(&conversations).Error
	
	// 反转顺序
	for i, j := 0, len(conversations)-1; i < j; i, j = i+1, j-1 {
		conversations[i], conversations[j] = conversations[j], conversations[i]
	}
	
	return conversations, err
}

// CountByUserID 获取用户的对话记录数
func (r *ConversationRepository) CountByUserID(ctx context.Context, userID int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.ConversationHistory{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}
