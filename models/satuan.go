package models

import "gorm.io/gorm"

type Satuan struct {
	gorm.Model
	Name string `gorm:"not null" json:"name"`
}

func (Satuan) TableName() string {
	return "satuan_m"
}
