package service

import (
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/internal/repository"
	"zx-backend/pkg/errors"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type UserService interface {
	GetUserByUUID(c *gin.Context, uuid string) (*model.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{
		userRepo: userRepo,
	}
}

// GetUserByUUID 根据 UUID 获取用户信息
func (s *userService) GetUserByUUID(c *gin.Context, uuid string) (*model.User, error) {
	user, err := s.userRepo.FindByUUID(uuid)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.ErrUserNotFound
		}
		logger.ErrorCtx(c, "Failed to query user by UUID",
			zap.Error(err),
			zap.String("uuid", uuid),
		)
		return nil, errors.ErrUserQueryFailed
	}
	return user, nil
}
