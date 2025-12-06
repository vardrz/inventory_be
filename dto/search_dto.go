package dto

type SearchRequest struct {
	Page  int    `json:"page" form:"page"`
	Limit int    `json:"limit" form:"limit"`
	Order string `json:"order" form:"order"`
}

type SearchGudangRequest struct {
	SearchRequest
}

type SearchSupplierRequest struct {
	SearchRequest
}

type SearchJenisRequest struct {
	SearchRequest
}

type SearchSatuanRequest struct {
	SearchRequest
}

type SearchProductRequest struct {
	SearchRequest
	SupplierMID *uint   `json:"supplier_m_id" form:"supplier_m_id"`
	JenisMID    *uint   `json:"jenis_m_id" form:"jenis_m_id"`
	GudangMID   *uint   `json:"gudang_m_id" form:"gudang_m_id"`
	QrCode      *string `json:"qr_code" form:"qr_code"`
}

type SearchTransactionRequest struct {
	SearchRequest
	Type         *string `json:"type" form:"type"`
	DatetimeFrom *string `json:"datetime_from" form:"datetime_from"`
	DatetimeTo   *string `json:"datetime_to" form:"datetime_to"`
}
