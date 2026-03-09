package api

import (
	"net/http"
	"strconv"

	"github.com/fsj00/smart-english-tutor/internal/middleware"
	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/service"
	"github.com/gin-gonic/gin"
)

// ProgressHandler 进度处理器
type ProgressHandler struct {
	progressService *service.ProgressService
}

// NewProgressHandler 创建进度处理器
func NewProgressHandler(progressService *service.ProgressService) *ProgressHandler {
	return &ProgressHandler{
		progressService: progressService,
	}
}

// GetOverview 获取学习进度概览
// @Summary 获取学习进度概览
// @Description 获取当前用户的学习进度统计概览
// @Tags 学习进度
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} Response{data=model.ProgressOverview}
// @Failure 401 {object} Response
// @Router /api/v1/progress/overview [get]
func (h *ProgressHandler) GetOverview(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	overview, err := h.progressService.GetOverview(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get overview: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    overview,
	})
}

// GetProgressList 获取学习进度列表
// @Summary 获取学习进度列表
// @Description 获取当前用户的学习进度列表
// @Tags 学习进度
// @Accept json
// @Produce json
// @Security Bearer
// @Param page query int false "页码 (默认1)"
// @Param page_size query int false "每页数量 (默认20)"
// @Success 200 {object} Response{data=model.ProgressListData}
// @Failure 401 {object} Response
// @Router /api/v1/progress [get]
func (h *ProgressHandler) GetProgressList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}

	data, err := h.progressService.GetProgressList(c.Request.Context(), userID, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get progress list: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    data,
	})
}

// StartMaterial 开始学习教材
// @Summary 开始学习教材
// @Description 开始或继续学习指定教材
// @Tags 学习进度
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.StartMaterialRequest true "开始请求"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/progress/start [post]
func (h *ProgressHandler) StartMaterial(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.StartMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	err := h.progressService.StartMaterial(c.Request.Context(), userID, req.MaterialID)
	if err != nil {
		if err.Error() == "material not found" {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "Material not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to start material: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Material started successfully",
	})
}

// UpdateProgress 更新学习进度
// @Summary 更新学习进度
// @Description 更新当前用户的学习进度
// @Tags 学习进度
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.UpdateProgressRequest true "更新请求"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/progress [put]
func (h *ProgressHandler) UpdateProgress(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.UpdateProgressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	err := h.progressService.UpdateProgress(c.Request.Context(), userID, &req)
	if err != nil {
		if err.Error() == "progress not found, please start the material first" {
			c.JSON(http.StatusBadRequest, Response{
				Code:    400,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to update progress: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Progress updated successfully",
	})
}

// CompleteMaterial 完成学习
// @Summary 完成学习
// @Description 标记教材为已完成状态
// @Tags 学习进度
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.CompleteMaterialRequest true "完成请求"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/progress/complete [post]
func (h *ProgressHandler) CompleteMaterial(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.CompleteMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	err := h.progressService.CompleteMaterial(c.Request.Context(), userID, req.MaterialID)
	if err != nil {
		if err.Error() == "progress not found" {
			c.JSON(http.StatusBadRequest, Response{
				Code:    400,
				Message: err.Error(),
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to complete material: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Material completed successfully",
	})
}

// GetStats 获取学习统计
// @Summary 获取学习统计
// @Description 获取指定日期范围内的学习统计数据
// @Tags 学习进度
// @Accept json
// @Produce json
// @Security Bearer
// @Param start_date query string true "开始日期 (YYYY-MM-DD)"
// @Param end_date query string true "结束日期 (YYYY-MM-DD)"
// @Success 200 {object} Response{data=model.StatsQueryData}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/progress/stats [get]
func (h *ProgressHandler) GetStats(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.StatsQueryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	data, err := h.progressService.GetStats(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get stats: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    data,
	})
}
