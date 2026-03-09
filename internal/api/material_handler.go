package api

import (
	"net/http"
	"strconv"

	"github.com/fsj00/smart-english-tutor/internal/middleware"
	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/service"
	"github.com/gin-gonic/gin"
)

// MaterialHandler 教材处理器
type MaterialHandler struct {
	materialService *service.MaterialService
}

// NewMaterialHandler 创建教材处理器
func NewMaterialHandler(materialService *service.MaterialService) *MaterialHandler {
	return &MaterialHandler{
		materialService: materialService,
	}
}

// ListMaterials 获取教材列表
// @Summary 获取教材列表
// @Description 获取所有可用的教材列表，支持筛选和分页
// @Tags 教材
// @Accept json
// @Produce json
// @Param category query string false "分类筛选"
// @Param difficulty query string false "难度筛选 (beginner/intermediate/advanced)"
// @Param content_type query string false "内容类型筛选"
// @Param page query int false "页码 (默认1)"
// @Param page_size query int false "每页数量 (默认20)"
// @Success 200 {object} Response{data=model.MaterialListData}
// @Router /api/v1/materials [get]
func (h *MaterialHandler) ListMaterials(c *gin.Context) {
	var req model.MaterialListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	// 设置默认值
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	// 获取用户ID（可选认证）
	userID := middleware.GetUserID(c)

	data, err := h.materialService.ListMaterials(c.Request.Context(), &req, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get materials: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    data,
	})
}

// GetMaterialDetail 获取教材详情
// @Summary 获取教材详情
// @Description 获取指定教材的详细信息
// @Tags 教材
// @Accept json
// @Produce json
// @Param id path int true "教材ID"
// @Success 200 {object} Response{data=model.MaterialDetailResponse}
// @Failure 404 {object} Response
// @Router /api/v1/materials/{id} [get]
func (h *MaterialHandler) GetMaterialDetail(c *gin.Context) {
	materialID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid material ID",
		})
		return
	}

	// 获取用户ID（可选认证）
	userID := middleware.GetUserID(c)

	detail, err := h.materialService.GetMaterialDetail(c.Request.Context(), materialID, userID)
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
			Message: "Failed to get material detail: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    detail,
	})
}

// GetCategories 获取所有分类
// @Summary 获取所有分类
// @Description 获取所有可用的教材分类
// @Tags 教材
// @Accept json
// @Produce json
// @Success 200 {object} Response{data=[]string}
// @Router /api/v1/materials/categories [get]
func (h *MaterialHandler) GetCategories(c *gin.Context) {
	categories, err := h.materialService.GetCategories(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get categories: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    categories,
	})
}

// GetDifficulties 获取所有难度级别
// @Summary 获取所有难度级别
// @Description 获取所有可用的教材难度级别
// @Tags 教材
// @Accept json
// @Produce json
// @Success 200 {object} Response{data=[]string}
// @Router /api/v1/materials/difficulties [get]
func (h *MaterialHandler) GetDifficulties(c *gin.Context) {
	difficulties, err := h.materialService.GetDifficulties(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get difficulties: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    difficulties,
	})
}
