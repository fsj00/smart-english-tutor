package api

import (
	"github.com/fsj00/smart-english-tutor/internal/config"
	"github.com/fsj00/smart-english-tutor/internal/middleware"
	"github.com/fsj00/smart-english-tutor/internal/repository"
	"github.com/fsj00/smart-english-tutor/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Router API路由
type Router struct {
	engine          *gin.Engine
	cfg             *config.Config
	db              *gorm.DB
	logger          *zap.Logger
	authHandler     *AuthHandler
	userHandler     *UserHandler
	materialHandler *MaterialHandler
	progressHandler *ProgressHandler
	chatHandler     *ChatHandler
	scoreHandler    *ScoreHandler
}

// NewRouter 创建路由实例
func NewRouter(cfg *config.Config, db *gorm.DB, logger *zap.Logger) *Router {
	// 初始化仓库
	userRepo := repository.NewUserRepository(db)
	materialRepo := repository.NewMaterialRepository(db)
	progressRepo := repository.NewProgressRepository(db)
	conversationRepo := repository.NewConversationRepository(db)
	scoreRepo := repository.NewScoreRepository(db)
	studyRecordRepo := repository.NewStudyRecordRepository(db)

	// 初始化服务
	userService := service.NewUserService(userRepo, cfg)
	materialService := service.NewMaterialService(materialRepo, progressRepo)
	progressService := service.NewProgressService(progressRepo, materialRepo)
	chatService := service.NewChatService(conversationRepo, userRepo, materialRepo, cfg)
	scoreService := service.NewScoreService(scoreRepo, studyRecordRepo)

	// 初始化处理器
	authHandler := NewAuthHandler(userService)
	userHandler := NewUserHandler(userService)
	materialHandler := NewMaterialHandler(materialService)
	progressHandler := NewProgressHandler(progressService)
	chatHandler := NewChatHandler(chatService)
	scoreHandler := NewScoreHandler(scoreService)

	return &Router{
		cfg:             cfg,
		db:              db,
		logger:          logger,
		authHandler:     authHandler,
		userHandler:     userHandler,
		materialHandler: materialHandler,
		progressHandler: progressHandler,
		chatHandler:     chatHandler,
		scoreHandler:    scoreHandler,
	}
}

// Setup 设置路由
func (r *Router) Setup() *gin.Engine {
	// 设置Gin模式
	if r.cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r.engine = gin.New()

	// 使用全局中间件
	r.engine.Use(middleware.Recovery(r.logger))
	r.engine.Use(middleware.Logger(r.logger))
	r.engine.Use(middleware.CORS(nil))
	r.engine.Use(middleware.RequestID())

	// 健康检查
	r.engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
			"time":   "",
		})
	})

	// API版本前缀
	v1 := r.engine.Group("/api/v1")

	// 公开路由（不需要认证）
	r.setupPublicRoutes(v1)

	// 需要认证的路由
	r.setupProtectedRoutes(v1)

	return r.engine
}

// setupPublicRoutes 设置公开路由
func (r *Router) setupPublicRoutes(group *gin.RouterGroup) {
	// 认证相关
	auth := group.Group("/auth")
	{
		auth.POST("/register", r.authHandler.Register)
		auth.POST("/login", r.authHandler.Login)
		auth.POST("/refresh", r.authHandler.RefreshToken)
	}

	// 教材相关（可选认证）
	materials := group.Group("/materials")
	materials.Use(middleware.OptionalAuthMiddleware(r.cfg))
	{
		materials.GET("", r.materialHandler.ListMaterials)
		materials.GET("/categories", r.materialHandler.GetCategories)
		materials.GET("/difficulties", r.materialHandler.GetDifficulties)
		materials.GET("/:id", r.materialHandler.GetMaterialDetail)
	}
}

// setupProtectedRoutes 设置需要认证的路由
func (r *Router) setupProtectedRoutes(group *gin.RouterGroup) {
	// 使用认证中间件
	authorized := group.Group("")
	authorized.Use(middleware.AuthMiddleware(r.cfg))

	// 认证相关
	auth := authorized.Group("/auth")
	{
		auth.POST("/logout", r.authHandler.Logout)
	}

	// 用户相关
	user := authorized.Group("/user")
	{
		user.GET("/profile", r.userHandler.GetProfile)
		user.PUT("/profile", r.userHandler.UpdateProfile)
		user.PUT("/password", r.userHandler.ChangePassword)
		user.POST("/avatar", r.userHandler.UploadAvatar)
	}

	// 学习进度相关
	progress := authorized.Group("/progress")
	{
		progress.GET("/overview", r.progressHandler.GetOverview)
		progress.GET("", r.progressHandler.GetProgressList)
		progress.POST("/start", r.progressHandler.StartMaterial)
		progress.PUT("", r.progressHandler.UpdateProgress)
		progress.POST("/complete", r.progressHandler.CompleteMaterial)
		progress.GET("/stats", r.progressHandler.GetStats)
	}

	// 对话相关
	chat := authorized.Group("/chat")
	{
		chat.GET("/sessions", r.chatHandler.GetSessionList)
		chat.POST("/sessions", r.chatHandler.CreateSession)
		chat.DELETE("/sessions", r.chatHandler.DeleteSession)
		chat.POST("/sessions/end", r.chatHandler.EndSession)
		chat.POST("/messages", r.chatHandler.SendMessage)
		chat.GET("/history", r.chatHandler.GetChatHistory)
		chat.GET("/ws", r.chatHandler.WebSocket)
	}

	// 评分相关
	scores := authorized.Group("/scores")
	{
		scores.POST("/pronunciation", r.scoreHandler.ScorePronunciation)
		scores.POST("/grammar", r.scoreHandler.CheckGrammar)
		scores.POST("/fluency", r.scoreHandler.ScoreFluency)
		scores.GET("/history", r.scoreHandler.GetScoreHistory)
		scores.GET("/stats", r.scoreHandler.GetScoreStats)
		scores.GET("/trend", r.scoreHandler.GetScoreTrend)
	}
}

// GetEngine 获取gin引擎
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}
