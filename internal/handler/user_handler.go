package handler

import (
	"errors"
	"net/http"
	"zx-backend/internal/middleware"
	"zx-backend/internal/service"
	"zx-backend/internal/types"
	appErrors "zx-backend/pkg/errors"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetUserInfo 获取用户信息
// @Summary      获取当前用户信息
// @Description  根据 token 获取当前登录用户的详细信息
// @Tags         用户
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} types.Response{data=model.User} "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/user/info [get]
func (h *UserHandler) GetUserInfo(c *gin.Context) {
	// 从 context 中获取用户 UUID（由认证中间件设置）
	userUUID := middleware.GetUserUUID(c)
	if userUUID == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeUnauthorized, appErrors.ErrUnauthorized.Message))
		return
	}

	// 查询用户信息
	user, err := h.userService.GetUserByUUID(c, userUUID)
	if err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(user))
}
