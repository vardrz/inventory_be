package models

import "gorm.io/gorm"

type Supplier struct {
	gorm.Model
	Code    string  `gorm:"uniqueIndex;not null" json:"code"`
	Name    string  `gorm:"not null" json:"name"`
	Address string  `gorm:"not null" json:"address"`
	Phone   *string `json:"phone"`
	Email   *string `json:"email"`
}

func (Supplier) TableName() string {
	return "supplier_m"
}
