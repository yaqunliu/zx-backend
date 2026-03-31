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

type SMSLoginHandler struct {
	smsLoginService   service.SMSLoginService
	loginStateService service.LoginStateService
}

func NewSMSLoginHandler(smsLoginService service.SMSLoginService, loginStateService service.LoginStateService) *SMSLoginHandler {
	return &SMSLoginHandler{
		smsLoginService:   smsLoginService,
		loginStateService: loginStateService,
	}
}

type SendCodeRequest struct {
	Phone string `json:"phone" binding:"required"`
}

type LoginRequest struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

type LoginResponse struct {
	Token string      `json:"token"`
	User  interface{} `json:"user"`
}

// SendCode 发送验证码
// @Summary      发送短信验证码
// @Description  向指定手机号发送登录验证码（当前固定为 123456）
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        request body SendCodeRequest true "手机号"
// @Success      200 {object} types.Response "成功"
// @Failure      500 {object} types.Response "失败"
// @Router       /v1/sms/send [post]
func (h *SMSLoginHandler) SendCode(c *gin.Context) {
	var req SendCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	clientIP := c.ClientIP()
	if err := h.smsLoginService.SendCode(c, req.Phone, clientIP); err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(nil))
}

// Login 验证码登录
// @Summary      短信验证码登录
// @Description  使用手机号和验证码登录，返回 JWT token
// @Tags         认证
// @Accept       json
// @Produce      json
// @Param        request body LoginRequest true "登录信息"
// @Success      200 {object} types.Response{data=LoginResponse} "登录成功"
// @Failure      500 {object} types.Response "登录失败"
// @Router       /v1/sms/login [post]
func (h *SMSLoginHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeInvalidParams, appErrors.ErrInvalidParams.Message))
		return
	}

	clientIP := c.ClientIP()
	token, user, err := h.smsLoginService.VerifyAndLogin(c, req.Phone, req.Code, clientIP)
	if err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	response := LoginResponse{
		Token: token,
		User:  user,
	}
	c.JSON(http.StatusOK, types.Success(response))
}

// Logout 登出
// @Summary      用户登出
// @Description  清除当前设备的登录态
// @Tags         认证
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} types.Response "登出成功"
// @Failure      500 {object} types.Response "登出失败"
// @Router       /v1/auth/logout [post]
func (h *SMSLoginHandler) Logout(c *gin.Context) {
	// 从 context 中获取 token（由认证中间件设置）
	token := middleware.GetToken(c)
	if token == "" {
		c.JSON(http.StatusOK, types.Error(appErrors.CodeTokenMissing, appErrors.ErrTokenMissing.Message))
		return
	}

	// 从 Redis 中移除登录态
	if err := h.loginStateService.RemoveLoginState(token); err != nil {
		var appErr *appErrors.AppError
		if errors.As(err, &appErr) {
			c.JSON(http.StatusOK, types.Error(appErr.Code, appErr.Message))
		} else {
			c.JSON(http.StatusOK, types.Error(appErrors.CodeInternalError, err.Error()))
		}
		return
	}

	c.JSON(http.StatusOK, types.Success(nil))
}
