package api

import (
	"net/http"

	"github.com/fsj00/smart-english-tutor/internal/middleware"
	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/service"
	"github.com/gin-gonic/gin"
)

// UserHandler 用户处理器
type UserHandler struct {
	userService *service.UserService
}

// NewUserHandler 创建用户处理器
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetProfile 获取用户资料
// @Summary 获取用户资料
// @Description 获取当前登录用户的详细资料
// @Tags 用户
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} Response{data=model.UserResponse}
// @Failure 401 {object} Response
// @Failure 404 {object} Response
// @Router /api/v1/user/profile [get]
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	profile, err := h.userService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get profile: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    profile,
	})
}

// UpdateProfile 更新用户资料
// @Summary 更新用户资料
// @Description 更新当前登录用户的资料信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.UpdateProfileRequest true "更新信息"
// @Success 200 {object} Response{data=model.UserResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/user/profile [put]
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	profile, err := h.userService.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to update profile: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Profile updated successfully",
		Data:    profile,
	})
}

// ChangePasswordRequest 修改密码请求
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=6"`
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 修改当前登录用户的密码
// @Tags 用户
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body ChangePasswordRequest true "密码信息"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/user/password [put]
func (h *UserHandler) ChangePassword(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	err := h.userService.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword)
	if err != nil {
		if err.Error() == "incorrect old password" {
			c.JSON(http.StatusBadRequest, Response{
				Code:    400,
				Message: err.Error(),
			})
			return
		}
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, Response{
				Code:    404,
				Message: "User not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to change password: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Password changed successfully",
	})
}

// UploadAvatar 上传头像
// @Summary 上传头像
// @Description 上传用户头像（预留接口）
// @Tags 用户
// @Accept multipart/form-data
// @Produce json
// @Security Bearer
// @Param avatar formData file true "头像文件"
// @Success 200 {object} Response{data=map[string]string}
// @Failure 400 {object} Response
// @Router /api/v1/user/avatar [post]
func (h *UserHandler) UploadAvatar(c *gin.Context) {
	// 预留接口，实际实现需要文件存储服务
	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Avatar upload endpoint (reserved)",
		Data: gin.H{
			"avatar_url": "",
		},
	})
}
