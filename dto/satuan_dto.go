package dto

type CreateSatuanRequest struct {
	Name string `json:"name" binding:"required"`
}

type UpdateSatuanRequest struct {
	Name string `json:"name"`
}

type SatuanResponse struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}
