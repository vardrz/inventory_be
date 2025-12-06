package models

import (
	"time"
	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	TransactionID string    `gorm:"uniqueIndex;not null" json:"transaction_id"`
	Type          string    `gorm:"not null;type:enum('in','out')" json:"type"`
	Datetime      time.Time `gorm:"not null" json:"datetime"`
	ProductMID    uint      `gorm:"not null" json:"product_m_id"`
	Qty           int       `gorm:"not null" json:"qty"`
	
	// Relation
	Product Product `gorm:"foreignKey:ProductMID" json:"product,omitempty"`
}

func (Transaction) TableName() string {
	return "masuk_keluar_t"
}
