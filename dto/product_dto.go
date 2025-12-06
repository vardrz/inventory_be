package dto

type CreateProductRequest struct {
	JenisMID    uint    `json:"jenis_m_id" form:"jenis_m_id" binding:"required"`
	GudangMID   uint    `json:"gudang_m_id" form:"gudang_m_id" binding:"required"`
	SatuanMID   uint    `json:"satuan_m_id" form:"satuan_m_id" binding:"required"`
	SupplierMID *uint   `json:"supplier_m_id" form:"supplier_m_id"`
	Code        string  `json:"code" form:"code" binding:"required"`
	Name        string  `json:"name" form:"name" binding:"required"`
	Price       float64 `json:"price" form:"price" binding:"required"`
	Stock       *int    `json:"stock" form:"stock"`
	QrCode      string  `json:"qr_code" form:"qr_code" binding:"required"`
	Image       *string `json:"image" form:"-"` // Ignore form binding for image file
}

type UpdateProductRequest struct {
	JenisMID    uint    `json:"jenis_m_id" form:"jenis_m_id"`
	GudangMID   uint    `json:"gudang_m_id" form:"gudang_m_id"`
	SatuanMID   uint    `json:"satuan_m_id" form:"satuan_m_id"`
	SupplierMID *uint   `json:"supplier_m_id" form:"supplier_m_id"`
	Code        string  `json:"code" form:"code"`
	Name        string  `json:"name" form:"name"`
	Price       float64 `json:"price" form:"price"`
	QrCode      string  `json:"qr_code" form:"qr_code"`
	Image       *string `json:"image" form:"-"` // Ignore form binding for image file
}

type ProductResponse struct {
	ID          uint    `json:"id"`
	JenisMID    uint    `json:"jenis_m_id"`
	GudangMID   uint    `json:"gudang_m_id"`
	SatuanMID   uint    `json:"satuan_m_id"`
	SupplierMID *uint   `json:"supplier_m_id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	QrCode      string  `json:"qr_code"`
	Image       *string `json:"image"`
}
