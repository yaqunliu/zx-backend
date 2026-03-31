package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"zx-backend/internal/middleware"
	"zx-backend/internal/service"
	"zx-backend/internal/types"
	appErrors "zx-backend/pkg/errors"
)

type QAHandler struct {
	qaService service.QAService
}

func NewQAHandler(qaService service.QAService) *QAHandler {
	return &QAHandler{
		qaService: qaService,
	}
}

// SendMessage 发送消息（新建或继续对话）
// @Summary      发送消息
// @Description  发送问题并触发异步生成，前端轮询获取回答
// @Tags         问答
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body types.SendMessageRequest true "发送消息请求"
// @Success      200 {object} types.Response{data=types.SendMessageResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/qa/message [post]
func (h *QAHandler) SendMessage(c *gin.Context) {
	var req types.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.qaService.SendMessage(c.Request.Context(), userUUID, &req)
	if err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(resp))
}

// GetConversation 获取对话详情
// @Summary      获取对话详情
// @Description  获取对话的基本信息
// @Tags         问答
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "对话ID"
// @Success      200 {object} types.Response{data=types.GetConversationResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/qa/conversation/{id} [get]
func (h *QAHandler) GetConversation(c *gin.Context) {
	var uriParams struct {
		ID string `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&uriParams); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.qaService.GetConversation(c.Request.Context(), userUUID, uriParams.ID)
	if err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(resp))
}

// GetMessages 获取消息列表
// @Summary      获取消息列表
// @Description  获取对话的所有消息（前端轮询此接口获取最新回答）
// @Tags         问答
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id path string true "对话ID"
// @Success      200 {object} types.Response{data=types.GetMessagesResponse} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/qa/conversation/{id}/messages [get]
func (h *QAHandler) GetMessages(c *gin.Context) {
	var uriParams struct {
		ID string `uri:"id" binding:"required"`
	}
	if err := c.ShouldBindUri(&uriParams); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	resp, err := h.qaService.GetMessages(c.Request.Context(), userUUID, uriParams.ID)
	if err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(resp))
}
