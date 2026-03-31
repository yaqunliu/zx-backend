package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// LoginState 登录态信息
type LoginState struct {
	UserUUID  string    `json:"user_uuid"`
	LoginTime time.Time `json:"login_time"`
	IP        string    `json:"ip"`
}

// LoginStateService 登录态管理服务
type LoginStateService interface {
	SaveLoginState(userUUID string, token string, ip string) error
	CheckLoginState(token string) (*LoginState, error)
	RemoveLoginState(token string) error
}

type loginStateService struct {
	redis           *redis.Client
	tokenExpiration time.Duration
}

func NewLoginStateService(redis *redis.Client, tokenExpiration time.Duration) LoginStateService {
	return &loginStateService{
		redis:           redis,
		tokenExpiration: tokenExpiration,
	}
}

// hashToken 对 token 进行哈希，用作 Redis key
func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

// SaveLoginState 保存登录态到 Redis
func (s *loginStateService) SaveLoginState(userUUID string, token string, ip string) error {
	ctx := context.Background()
	tokenHash := hashToken(token)
	now := time.Now()

	// 1. 保存 token -> 登录信息映射
	loginState := LoginState{
		UserUUID:  userUUID,
		LoginTime: now,
		IP:        ip,
	}
	data, err := json.Marshal(loginState)
	if err != nil {
		return err
	}

	tokenKey := fmt.Sprintf("login:token:%s", tokenHash)
	if err := s.redis.Set(ctx, tokenKey, data, s.tokenExpiration).Err(); err != nil {
		return err
	}

	// 2. 将 token 添加到用户的设备列表（sorted set）
	userDevicesKey := fmt.Sprintf("login:user:%s", userUUID)
	if err := s.redis.ZAdd(ctx, userDevicesKey, redis.Z{
		Score:  float64(now.Unix()),
		Member: tokenHash,
	}).Err(); err != nil {
		return err
	}

	// 3. 设置用户设备列表的过期时间（防止永久存储）
	s.redis.Expire(ctx, userDevicesKey, s.tokenExpiration*2)

	return nil
}

// CheckLoginState 检查登录态是否有效
func (s *loginStateService) CheckLoginState(token string) (*LoginState, error) {
	ctx := context.Background()
	tokenHash := hashToken(token)
	tokenKey := fmt.Sprintf("login:token:%s", tokenHash)

	data, err := s.redis.Get(ctx, tokenKey).Result()
	if err == redis.Nil {
		return nil, nil // 未找到登录态
	}
	if err != nil {
		return nil, err
	}

	var loginState LoginState
	if err := json.Unmarshal([]byte(data), &loginState); err != nil {
		return nil, err
	}

	return &loginState, nil
}

// RemoveLoginState 移除指定 token 的登录态
func (s *loginStateService) RemoveLoginState(token string) error {
	ctx := context.Background()
	tokenHash := hashToken(token)

	// 1. 获取登录信息以便找到 userUUID
	loginState, err := s.CheckLoginState(token)
	if err != nil {
		return err
	}
	if loginState == nil {
		return nil // 已经不存在
	}

	// 2. 删除 token 映射
	tokenKey := fmt.Sprintf("login:token:%s", tokenHash)
	if err := s.redis.Del(ctx, tokenKey).Err(); err != nil {
		return err
	}

	// 3. 从用户设备列表中移除
	userDevicesKey := fmt.Sprintf("login:user:%s", loginState.UserUUID)
	return s.redis.ZRem(ctx, userDevicesKey, tokenHash).Err()
}
