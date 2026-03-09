package api

import (
	"net/http"
	"strconv"

	"github.com/fsj00/smart-english-tutor/internal/middleware"
	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/service"
	"github.com/gin-gonic/gin"
)

// ScoreHandler 评分处理器
type ScoreHandler struct {
	scoreService *service.ScoreService
}

// NewScoreHandler 创建评分处理器
func NewScoreHandler(scoreService *service.ScoreService) *ScoreHandler {
	return &ScoreHandler{
		scoreService: scoreService,
	}
}

// ScorePronunciation 发音评分
// @Summary 发音评分
// @Description 对用户的发音进行评分
// @Tags 评分
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.PronunciationScoreRequest true "发音评分请求"
// @Success 200 {object} Response{data=model.PronunciationScoreResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/scores/pronunciation [post]
func (h *ScoreHandler) ScorePronunciation(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.PronunciationScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	resp, err := h.scoreService.ScorePronunciation(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to score pronunciation: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Pronunciation scored successfully",
		Data:    resp,
	})
}

// CheckGrammar 语法检查
// @Summary 语法检查
// @Description 检查用户输入的语法错误
// @Tags 评分
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.GrammarCheckRequest true "语法检查请求"
// @Success 200 {object} Response{data=model.GrammarCheckResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/scores/grammar [post]
func (h *ScoreHandler) CheckGrammar(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.GrammarCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	resp, err := h.scoreService.CheckGrammar(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to check grammar: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Grammar checked successfully",
		Data:    resp,
	})
}

// ScoreFluency 流利度评分
// @Summary 流利度评分
// @Description 对用户的口语流利度进行评分
// @Tags 评分
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.FluencyScoreRequest true "流利度评分请求"
// @Success 200 {object} Response{data=model.FluencyScoreResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/scores/fluency [post]
func (h *ScoreHandler) ScoreFluency(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.FluencyScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	resp, err := h.scoreService.ScoreFluency(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to score fluency: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Fluency scored successfully",
		Data:    resp,
	})
}

// GetScoreHistory 获取评分历史
// @Summary 获取评分历史
// @Description 获取用户的评分历史记录
// @Tags 评分
// @Accept json
// @Produce json
// @Security Bearer
// @Param score_type query string false "评分类型 (pronunciation/grammar/fluency)"
// @Param page query int false "页码 (默认1)"
// @Param page_size query int false "每页数量 (默认20)"
// @Success 200 {object} Response{data=model.ScoreHistoryData}
// @Failure 401 {object} Response
// @Router /api/v1/scores/history [get]
func (h *ScoreHandler) GetScoreHistory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.ScoreHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 20
	}

	data, err := h.scoreService.GetScoreHistory(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get score history: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    data,
	})
}

// GetScoreStats 获取评分统计
// @Summary 获取评分统计
// @Description 获取用户的评分统计数据
// @Tags 评分
// @Accept json
// @Produce json
// @Security Bearer
// @Param score_type query string false "评分类型"
// @Success 200 {object} Response{data=model.ScoreStats}
// @Failure 401 {object} Response
// @Router /api/v1/scores/stats [get]
func (h *ScoreHandler) GetScoreStats(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	scoreType := c.Query("score_type")

	stats, err := h.scoreService.GetScoreStats(c.Request.Context(), userID, scoreType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get score stats: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    stats,
	})
}

// GetScoreTrend 获取评分趋势
// @Summary 获取评分趋势
// @Description 获取用户指定天数内的评分趋势
// @Tags 评分
// @Accept json
// @Produce json
// @Security Bearer
// @Param score_type query string false "评分类型"
// @Param days query int false "天数 (默认30)"
// @Success 200 {object} Response{data=model.ScoreTrendData}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/scores/trend [get]
func (h *ScoreHandler) GetScoreTrend(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	scoreType := c.Query("score_type")
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	if days <= 0 || days > 365 {
		days = 30
	}

	data, err := h.scoreService.GetScoreTrend(c.Request.Context(), userID, scoreType, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get score trend: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    data,
	})
}
