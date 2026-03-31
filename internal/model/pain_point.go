package model

import "time"

// PainPoint 痛点库模型
type PainPoint struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	SerialNumber   string    `gorm:"column:serial_number;type:varchar(50)" json:"serial_number"`
	Name           string    `gorm:"column:name" json:"name"`
	Description    string    `gorm:"column:description;type:text" json:"description"`
	Tag1           string    `gorm:"column:tag1" json:"tag1"`
	Tag1Weight     string    `gorm:"column:tag1_weight" json:"tag1_weight"`
	Tag2           string    `gorm:"column:tag2" json:"tag2"`
	Tag2Weight     string    `gorm:"column:tag2_weight" json:"tag2_weight"`
	Tag3           string    `gorm:"column:tag3" json:"tag3"`
	Tag3Weight     string    `gorm:"column:tag3_weight" json:"tag3_weight"`
	Tag4           string    `gorm:"column:tag4" json:"tag4"`
	Tag4Weight     string    `gorm:"column:tag4_weight" json:"tag4_weight"`
	Tag5           string    `gorm:"column:tag5" json:"tag5"`
	Tag5Weight     string    `gorm:"column:tag5_weight" json:"tag5_weight"`
	Tag6           string    `gorm:"column:tag6" json:"tag6"`
	Tag6Weight     string    `gorm:"column:tag6_weight" json:"tag6_weight"`
	Solution       string    `gorm:"column:solution;type:text" json:"solution"`
	Opportunity1   string    `gorm:"column:opportunity1;type:text" json:"opportunity1"`
	Opportunity2   string    `gorm:"column:opportunity2;type:text" json:"opportunity2"`
	Opportunity3   string    `gorm:"column:opportunity3;type:text" json:"opportunity3"`
	Sku1           string    `gorm:"column:sku1" json:"sku1"`
	Sku2           string    `gorm:"column:sku2" json:"sku2"`
	Sku3           string    `gorm:"column:sku3" json:"sku3"`
	Sku4           string    `gorm:"column:sku4" json:"sku4"`
	CoreConflict   string    `gorm:"column:core_conflict;type:text" json:"core_conflict"`
	PotentialRisk  string    `gorm:"column:potential_risk;type:text" json:"potential_risk"`
	ExpectedEffect string    `gorm:"column:expected_effect;type:text" json:"expected_effect"`
	CreatedAt      time.Time `gorm:"column:created_at" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at" json:"updated_at"`
}

func (PainPoint) TableName() string {
	return "zx_pain_points"
}
