package controllers

import (
	"fmt"
	"inventory_be/dto"
	"inventory_be/services"
	"inventory_be/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type TransactionController struct {
	TransactionService *services.TransactionService
}

func NewTransactionController(transactionService *services.TransactionService) *TransactionController {
	return &TransactionController{TransactionService: transactionService}
}

func (ctrl *TransactionController) Create(c *gin.Context) {
	var req dto.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	transaction, err := ctrl.TransactionService.CreateTransaction(req)
	if err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusCreated, transaction)
}

func (ctrl *TransactionController) GetAll(c *gin.Context) {
	transactions, err := ctrl.TransactionService.GetAllTransactions()
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, transactions)
}

func (ctrl *TransactionController) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	transaction, err := ctrl.TransactionService.GetTransactionByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Transaction not found")
		return
	}

	utils.SendSuccess(c, http.StatusOK, transaction)
}

func (ctrl *TransactionController) GetByProductID(c *gin.Context) {
	productID, _ := strconv.Atoi(c.Param("productId"))

	transactions, err := ctrl.TransactionService.GetTransactionsByProductID(uint(productID))
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, transactions)
}

func (ctrl *TransactionController) Search(c *gin.Context) {
	var req dto.SearchTransactionRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Set defaults
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 10
	}

	transactions, count, err := ctrl.TransactionService.TransactionRepo.Search(
		req.Page, req.Limit, req.Order, req.Type, req.DatetimeFrom, req.DatetimeTo,
	)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccessWithCount(c, http.StatusOK, transactions, count)
}

func (ctrl *TransactionController) Export(c *gin.Context) {
	var req dto.SearchTransactionRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	buffer, err := ctrl.TransactionService.ExportTransactions(req)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	filename := fmt.Sprintf("transactions_export_%d.xlsx", time.Now().Unix())
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Length", fmt.Sprintf("%d", buffer.Len()))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buffer.Bytes())
}
