package models

import "gorm.io/gorm"

type Gudang struct {
	gorm.Model
	Code string  `gorm:"uniqueIndex;not null" json:"code"`
	Name string  `gorm:"not null" json:"name"`
	Desc *string `json:"desc"`
}

func (Gudang) TableName() string {
	return "gudang_m"
}
