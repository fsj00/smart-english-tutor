package api

import (
	"net/http"

	"github.com/fsj00/smart-english-tutor/internal/middleware"
	"github.com/fsj00/smart-english-tutor/internal/model"
	"github.com/fsj00/smart-english-tutor/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// ChatHandler 对话处理器
type ChatHandler struct {
	chatService *service.ChatService
	upgrader    websocket.Upgrader
}

// NewChatHandler 创建对话处理器
func NewChatHandler(chatService *service.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 生产环境应该检查来源
			},
		},
	}
}

// CreateSession 创建对话会话
// @Summary 创建对话会话
// @Description 创建一个新的AI对话会话
// @Tags 对话
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.CreateSessionRequest true "创建会话请求"
// @Success 200 {object} Response{data=model.CreateSessionResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/chat/sessions [post]
func (h *ChatHandler) CreateSession(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.CreateSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	resp, err := h.chatService.CreateSession(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to create session: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Session created successfully",
		Data:    resp,
	})
}

// SendMessage 发送消息
// @Summary 发送消息
// @Description 在指定会话中发送文本消息
// @Tags 对话
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.SendMessageRequest true "发送消息请求"
// @Success 200 {object} Response{data=model.SendMessageResponse}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/chat/messages [post]
func (h *ChatHandler) SendMessage(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	resp, err := h.chatService.SendMessage(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to send message: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Message sent successfully",
		Data:    resp,
	})
}

// GetChatHistory 获取对话历史
// @Summary 获取对话历史
// @Description 获取指定会话的历史消息
// @Tags 对话
// @Accept json
// @Produce json
// @Security Bearer
// @Param session_id query string true "会话ID"
// @Param limit query int false "返回数量 (默认50)"
// @Param before_id query int false "在此ID之前的消息"
// @Success 200 {object} Response{data=model.ChatHistoryData}
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/chat/history [get]
func (h *ChatHandler) GetChatHistory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.ChatHistoryRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	data, err := h.chatService.GetChatHistory(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get chat history: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    data,
	})
}

// EndSession 结束会话
// @Summary 结束会话
// @Description 结束指定的对话会话
// @Tags 对话
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body model.EndSessionRequest true "结束会话请求"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/chat/sessions/end [post]
func (h *ChatHandler) EndSession(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	var req model.EndSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "Invalid request: " + err.Error(),
		})
		return
	}

	err := h.chatService.EndSession(c.Request.Context(), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to end session: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Session ended successfully",
	})
}

// GetSessionList 获取会话列表
// @Summary 获取会话列表
// @Description 获取当前用户的所有会话ID列表
// @Tags 对话
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} Response{data=[]string}
// @Failure 401 {object} Response
// @Router /api/v1/chat/sessions [get]
func (h *ChatHandler) GetSessionList(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	sessions, err := h.chatService.GetSessionList(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to get session list: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Success",
		Data:    sessions,
	})
}

// DeleteSession 删除会话
// @Summary 删除会话
// @Description 删除指定的对话会话
// @Tags 对话
// @Accept json
// @Produce json
// @Security Bearer
// @Param session_id query string true "会话ID"
// @Success 200 {object} Response
// @Failure 400 {object} Response
// @Failure 401 {object} Response
// @Router /api/v1/chat/sessions [delete]
func (h *ChatHandler) DeleteSession(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "session_id is required",
		})
		return
	}

	err := h.chatService.DeleteSession(c.Request.Context(), userID, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to delete session: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    200,
		Message: "Session deleted successfully",
	})
}

// WebSocket WebSocket连接
// @Summary WebSocket连接
// @Description 建立WebSocket实时对话连接
// @Tags 对话
// @Security Bearer
// @Router /api/v1/chat/ws [get]
func (h *ChatHandler) WebSocket(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    401,
			Message: "Unauthorized",
		})
		return
	}

	sessionID := c.Query("session_id")
	if sessionID == "" {
		c.JSON(http.StatusBadRequest, Response{
			Code:    400,
			Message: "session_id is required",
		})
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    500,
			Message: "Failed to upgrade connection: " + err.Error(),
		})
		return
	}
	defer conn.Close()

	wsHandler := service.NewWebSocketHandler(h.chatService)

	// 处理WebSocket消息
	for {
		var msg model.WebSocketMessage
		err := conn.ReadJSON(&msg)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				// 记录错误日志
			}
			break
		}

		resp, err := wsHandler.HandleMessage(c.Request.Context(), userID, sessionID, msg.Type, msg.Content)
		if err != nil {
			conn.WriteJSON(model.WebSocketMessage{
				Type:  "error",
				Error: err.Error(),
			})
			continue
		}

		if err := conn.WriteJSON(resp); err != nil {
			break
		}
	}
}
