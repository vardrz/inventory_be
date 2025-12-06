package models

import "gorm.io/gorm"

type Jenis struct {
	gorm.Model
	Name string  `gorm:"not null" json:"name"`
	Desc *string `json:"desc"`
}

func (Jenis) TableName() string {
	return "jenis_m"
}
