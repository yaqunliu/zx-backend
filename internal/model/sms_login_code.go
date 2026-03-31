package model

import (
	"time"
)

type SMSLoginCode struct {
	ID        uint       `gorm:"primarykey" json:"id"`
	Phone     string     `gorm:"type:varchar(20);index;not null" json:"phone"`
	Code      string     `gorm:"type:varchar(10);not null" json:"code"`
	UsedAt    *time.Time `json:"used_at"`
	ExpiredAt time.Time  `gorm:"index;not null" json:"expired_at"`
	SendIP    string     `gorm:"type:varchar(45)" json:"send_ip"`
	VerifyIP  string     `gorm:"type:varchar(45)" json:"verify_ip"`
	CreatedAt time.Time  `json:"created_at"`
}

func (SMSLoginCode) TableName() string {
	return "zx_sms_login_code"
}
