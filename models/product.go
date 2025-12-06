package models

import "gorm.io/gorm"

type Product struct {
	gorm.Model
	JenisMID    uint    `gorm:"not null" json:"jenis_m_id"`
	GudangMID   uint    `gorm:"not null" json:"gudang_m_id"`
	SatuanMID   uint    `gorm:"not null" json:"satuan_m_id"`
	SupplierMID *uint   `json:"supplier_m_id"`
	Code        string  `gorm:"not null" json:"code"`
	Name        string  `gorm:"not null" json:"name"`
	Price       float64 `gorm:"not null" json:"price"`
	Stock       int     `gorm:"default:0" json:"stock"`
	QrCode      string  `gorm:"not null" json:"qr_code"`
	Image       *string `json:"image"`

	// Relations
	Jenis    Jenis     `gorm:"foreignKey:JenisMID" json:"jenis,omitempty"`
	Gudang   Gudang    `gorm:"foreignKey:GudangMID" json:"gudang,omitempty"`
	Satuan   Satuan    `gorm:"foreignKey:SatuanMID" json:"satuan,omitempty"`
	Supplier *Supplier `gorm:"foreignKey:SupplierMID" json:"supplier,omitempty"`
}

func (Product) TableName() string {
	return "product_m"
}
