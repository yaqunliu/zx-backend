package middleware

import (
	"net/http"
	"strings"
	"zx-backend/internal/service"
	"zx-backend/internal/types"
	appErrors "zx-backend/pkg/errors"
	"zx-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

const (
	UserUUIDKey = "user_uuid"
	TokenKey    = "token"
)

var loginStateService service.LoginStateService

// SetLoginStateService 设置登录态服务（用于依赖注入）
func SetLoginStateService(s service.LoginStateService) {
	loginStateService = s
}

// Auth JWT 认证中间件
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 中获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, types.Error(appErrors.CodeTokenMissing, appErrors.ErrTokenMissing.Message))
			c.Abort()
			return
		}

		// 移除 "Bearer " 前缀
		token := authHeader
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = authHeader[7:]
		}

		// 验证 token
		claims, err := utils.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, types.Error(appErrors.CodeTokenInvalid, appErrors.ErrTokenInvalid.Message))
			c.Abort()
			return
		}

		// 检查 Redis 中的登录态
		if loginStateService != nil {
			loginState, err := loginStateService.CheckLoginState(token)
			if err != nil {
				c.JSON(http.StatusUnauthorized, types.Error(appErrors.CodeInternalError, "Failed to check login state"))
				c.Abort()
				return
			}
			if loginState == nil {
				c.JSON(http.StatusUnauthorized, types.Error(appErrors.CodeTokenInvalid, "Login session not found or expired"))
				c.Abort()
				return
			}
			// 验证 userUUID 是否匹配
			if loginState.UserUUID != claims.UserUUID {
				c.JSON(http.StatusUnauthorized, types.Error(appErrors.CodeTokenInvalid, "Token user mismatch"))
				c.Abort()
				return
			}
		}

		// 将用户 UUID 和 token 存储到 context 中
		c.Set(UserUUIDKey, claims.UserUUID)
		c.Set(TokenKey, token)

		c.Next()
	}
}

// GetUserUUID 从 context 中获取用户 UUID
func GetUserUUID(c *gin.Context) string {
	if userUUID, exists := c.Get(UserUUIDKey); exists {
		if uuid, ok := userUUID.(string); ok {
			return uuid
		}
	}
	return ""
}

// GetToken 从 context 中获取 token
func GetToken(c *gin.Context) string {
	if token, exists := c.Get(TokenKey); exists {
		if t, ok := token.(string); ok {
			return t
		}
	}
	return ""
}
