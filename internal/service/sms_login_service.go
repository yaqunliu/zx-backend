package service

import (
	"fmt"
	"math/rand"
	"time"
	"zx-backend/internal/logger"
	"zx-backend/internal/model"
	"zx-backend/internal/repository"
	"zx-backend/pkg/errors"
	"zx-backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type SMSLoginService interface {
	SendCode(c *gin.Context, phone string, clientIP string) error
	VerifyAndLogin(c *gin.Context, phone string, code string, clientIP string) (string, *model.User, error)
}

type smsLoginService struct {
	userRepo          repository.UserRepository
	smsCodeRepo       repository.SMSCodeRepository
	loginLogRepo      repository.LoginLogRepository
	loginStateService LoginStateService
	smsClient         *utils.SMSClient
}

func NewSMSLoginService(userRepo repository.UserRepository, smsCodeRepo repository.SMSCodeRepository, loginLogRepo repository.LoginLogRepository, loginStateService LoginStateService, smsClient *utils.SMSClient) SMSLoginService {
	return &smsLoginService{
		userRepo:          userRepo,
		smsCodeRepo:       smsCodeRepo,
		loginLogRepo:      loginLogRepo,
		loginStateService: loginStateService,
		smsClient:         smsClient,
	}
}

// SendCode 发送验证码
func (s *smsLoginService) SendCode(c *gin.Context, phone string, clientIP string) error {
	if phone == "" {
		return errors.ErrSMSPhoneEmpty
	}

	// 检查是否存在未使用且未过期的验证码
	existingCode, err := s.smsCodeRepo.FindLatestValidCode(phone)
	if err == nil && existingCode != nil {
		return errors.ErrSMSCodeExists
	}

	// 生成随机6位数验证码
	code := generateVerificationCode()

	// 创建新的验证码记录
	smsCode := &model.SMSLoginCode{
		Phone:     phone,
		Code:      code,
		ExpiredAt: time.Now().Add(5 * time.Minute), // 5分钟有效期
		SendIP:    clientIP,
	}

	if err := s.smsCodeRepo.Create(smsCode); err != nil {
		logger.ErrorCtx(c, "Failed to create SMS code record",
			zap.Error(err),
			zap.String("phone", phone),
		)
		return errors.ErrSMSSendFailed
	}

	// 发送短信验证码
	if s.smsClient != nil {
		if err := s.smsClient.SendVerificationCode(phone, code); err != nil {
			logger.ErrorCtx(c, "Failed to send SMS",
				zap.Error(err),
				zap.String("phone", phone),
			)
			return errors.ErrSMSSendFailed
		}
		logger.InfoCtx(c, "SMS sent successfully",
			zap.String("phone", phone),
		)
	} else {
		logger.WarnCtx(c, "SMS client not initialized, skipping SMS sending",
			zap.String("phone", phone),
			zap.String("code", code),
		)
	}

	return nil
}

// generateVerificationCode 生成6位数随机验证码
func generateVerificationCode() string {
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := rng.Intn(900000) + 100000 // 生成100000-999999之间的随机数
	return fmt.Sprintf("%06d", code)
}

// VerifyAndLogin 验证验证码并登录
func (s *smsLoginService) VerifyAndLogin(c *gin.Context, phone string, code string, clientIP string) (string, *model.User, error) {
	if phone == "" || code == "" {
		return "", nil, errors.ErrSMSPhoneEmpty
	}

	// 查找最新的有效验证码
	smsCode, err := s.smsCodeRepo.FindLatestValidCode(phone)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil, errors.ErrSMSCodeNotFound
		}
		logger.ErrorCtx(c, "Failed to query SMS code",
			zap.Error(err),
			zap.String("phone", phone),
		)
		return "", nil, errors.ErrSMSCodeQueryFailed
	}

	// 验证验证码
	if smsCode.Code != code {
		return "", nil, errors.ErrSMSCodeInvalid
	}

	// 标记验证码为已使用
	if err := s.smsCodeRepo.MarkAsUsed(smsCode.ID, clientIP); err != nil {
		logger.ErrorCtx(c, "Failed to mark SMS code as used",
			zap.Error(err),
			zap.Uint("sms_code_id", smsCode.ID),
			zap.String("phone", phone),
		)
		return "", nil, errors.ErrSMSCodeMarkUsedFailed
	}

	// 查找用户
	user, err := s.userRepo.FindByPhone(phone)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return "", nil, errors.ErrUserNotRegistered
		}
		logger.ErrorCtx(c, "Failed to query user by phone",
			zap.Error(err),
			zap.String("phone", phone),
		)
		return "", nil, errors.ErrUserQueryFailed
	}

	// 生成 JWT token
	token, err := utils.GenerateToken(user.UUID)
	if err != nil {
		logger.ErrorCtx(c, "Failed to generate JWT token",
			zap.Error(err),
			zap.String("user_uuid", user.UUID),
		)
		return "", nil, errors.ErrTokenGenerateFailed
	}

	// 记录登录日志到数据库
	loginLog := &model.LoginLog{
		UserUUID:  user.UUID,
		Phone:     phone,
		LoginTime: time.Now(),
		LoginIP:   clientIP,
		LoginType: model.LoginTypeSMS,
		Status:    model.LoginStatusSuccess,
	}
	if err := s.loginLogRepo.Create(loginLog); err != nil {
		logger.ErrorCtx(c, "Failed to create login log",
			zap.String("user_uuid", user.UUID),
			zap.String("phone", phone),
			zap.String("ip", clientIP),
			zap.Error(err),
		)
	}

	// 保存登录态到 Redis（支持设备限制）
	if err := s.loginStateService.SaveLoginState(user.UUID, token, clientIP); err != nil {
		logger.ErrorCtx(c, "Failed to save login state to Redis",
			zap.String("user_uuid", user.UUID),
			zap.String("ip", clientIP),
			zap.Error(err),
		)
		return "", nil, errors.ErrLoginStateSaveFailed
	}

	return token, user, nil
}
