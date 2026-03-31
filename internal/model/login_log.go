package model

import "time"

// LoginLogType 登录类型
type LoginLogType string

const (
	LoginTypeSMS    LoginLogType = "sms"    // 短信验证码登录
	LoginTypeWechat LoginLogType = "wechat" // 微信登录
)

// LoginLogStatus 登录状态
type LoginLogStatus string

const (
	LoginStatusSuccess LoginLogStatus = "success" // 登录成功
	LoginStatusFailed  LoginLogStatus = "failed"  // 登录失败
)

// LoginLog 登录日志
type LoginLog struct {
	ID         uint            `gorm:"primarykey" json:"id"`
	UserUUID   string          `gorm:"type:varchar(36);index;not null" json:"user_uuid"`
	Phone      string          `gorm:"type:varchar(20);index;not null" json:"phone"`
	LoginTime  time.Time       `gorm:"not null;index" json:"login_time"`
	LoginIP    string          `gorm:"type:varchar(45)" json:"login_ip"`
	DeviceInfo string          `gorm:"type:varchar(255)" json:"device_info"`
	LoginType  LoginLogType    `gorm:"type:varchar(20);not null" json:"login_type"`
	Status     LoginLogStatus  `gorm:"type:varchar(20);not null" json:"status"`
	FailReason string          `gorm:"type:varchar(255)" json:"fail_reason"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (LoginLog) TableName() string {
	return "zx_login_log"
}
