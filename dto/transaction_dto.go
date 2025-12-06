package dto

import "time"

type CreateTransactionRequest struct {
	Type          string    `json:"type" binding:"required,oneof=in out"`
	TransactionID string    `json:"transaction_id" binding:"required"`
	Datetime      time.Time `json:"datetime" binding:"required"`
	ProductMID    uint      `json:"product_m_id" binding:"required"`
	Qty           int       `json:"qty" binding:"required,min=1"`
}

type TransactionResponse struct {
	ID            uint      `json:"id"`
	TransactionID string    `json:"transaction_id"`
	Type          string    `json:"type"`
	Datetime      time.Time `json:"datetime"`
	ProductMID    uint      `json:"product_m_id"`
	Qty           int       `json:"qty"`
}
