package dto

type CreateGudangRequest struct {
	Code string  `json:"code" binding:"required"`
	Name string  `json:"name" binding:"required"`
	Desc *string `json:"desc"`
}

type UpdateGudangRequest struct {
	Code string  `json:"code"`
	Name string  `json:"name"`
	Desc *string `json:"desc"`
}

type GudangResponse struct {
	ID   uint    `json:"id"`
	Code string  `json:"code"`
	Name string  `json:"name"`
	Desc *string `json:"desc"`
}
