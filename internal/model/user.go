package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID            uint64    `gorm:"primaryKey;autoIncrement" json:"id"`
	Username      string    `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Email         string    `gorm:"size:100;uniqueIndex;not null" json:"email"`
	PasswordHash  string    `gorm:"size:255;not null" json:"-"`
	Nickname      string    `gorm:"size:50" json:"nickname"`
	AvatarURL     string    `gorm:"size:255" json:"avatar_url"`
	Age           int       `gorm:"check:age >= 3 AND age <= 100" json:"age"`
	EnglishLevel  string    `gorm:"size:20;default:'beginner'" json:"english_level"`
	LearningGoal  string    `gorm:"type:text" json:"learning_goal"`
	DailyGoalMin  int       `gorm:"default:15" json:"daily_goal_min"`
	Status        int       `gorm:"default:1" json:"status"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// UserResponse 用户响应结构（不包含敏感信息）
type UserResponse struct {
	ID           uint64    `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	Nickname     string    `json:"nickname"`
	AvatarURL    string    `json:"avatar_url"`
	Age          int       `json:"age"`
	EnglishLevel string    `json:"english_level"`
	LearningGoal string    `json:"learning_goal"`
	DailyGoalMin int       `json:"daily_goal_min"`
	Status       int       `json:"status"`
	LastLoginAt  *time.Time `json:"last_login_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// ToResponse 转换为响应结构
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:           u.ID,
		Username:     u.Username,
		Email:        u.Email,
		Nickname:     u.Nickname,
		AvatarURL:    u.AvatarURL,
		Age:          u.Age,
		EnglishLevel: u.EnglishLevel,
		LearningGoal: u.LearningGoal,
		DailyGoalMin: u.DailyGoalMin,
		Status:       u.Status,
		LastLoginAt:  u.LastLoginAt,
		CreatedAt:    u.CreatedAt,
	}
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname" binding:"max=50"`
	Age      int    `json:"age" binding:"min=3,max=100"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// UpdateProfileRequest 更新资料请求
type UpdateProfileRequest struct {
	Nickname     string `json:"nickname" binding:"max=50"`
	Age          int    `json:"age" binding:"min=3,max=100"`
	EnglishLevel string `json:"english_level" binding:"oneof=beginner intermediate advanced"`
	LearningGoal string `json:"learning_goal"`
	DailyGoalMin int    `json:"daily_goal_min" binding:"min=1,max=180"`
}

// AuthResponse 认证响应
type AuthResponse struct {
	UserID       uint64 `json:"user_id"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Nickname     string `json:"nickname"`
	AvatarURL    string `json:"avatar_url"`
	EnglishLevel string `json:"english_level"`
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// RefreshTokenRequest 刷新Token请求
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
