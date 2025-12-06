package dto

type CreateJenisRequest struct {
	Name string  `json:"name" binding:"required"`
	Desc *string `json:"desc"`
}

type UpdateJenisRequest struct {
	Name string  `json:"name"`
	Desc *string `json:"desc"`
}

type JenisResponse struct {
	ID   uint    `json:"id"`
	Name string  `json:"name"`
	Desc *string `json:"desc"`
}
