package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID         uint           `gorm:"primarykey" json:"id"`
	UUID       string         `gorm:"type:varchar(36);uniqueIndex;not null" json:"uuid"`
	Phone      string         `gorm:"type:varchar(20);uniqueIndex;not null" json:"phone"`
	Name       string         `gorm:"type:varchar(64)" json:"name"`
	Avatar     string         `gorm:"type:mediumtext" json:"avatar"`
	WxOpenid   string         `gorm:"type:varchar(64);uniqueIndex" json:"wx_openid"`
	WxUnionid  string         `gorm:"type:varchar(64)" json:"wx_unionid"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "zx_user_info"
}
