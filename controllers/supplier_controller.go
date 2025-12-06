package controllers

import (
	"inventory_be/dto"
	"inventory_be/models"
	"inventory_be/repository"
	"inventory_be/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type SupplierController struct {
	SupplierRepo *repository.SupplierRepository
}

func NewSupplierController(supplierRepo *repository.SupplierRepository) *SupplierController {
	return &SupplierController{SupplierRepo: supplierRepo}
}

func (ctrl *SupplierController) Create(c *gin.Context) {
	var req dto.CreateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	supplier := &models.Supplier{
		Code:    req.Code,
		Name:    req.Name,
		Address: req.Address,
		Phone:   req.Phone,
		Email:   req.Email,
	}

	if err := ctrl.SupplierRepo.Create(supplier); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusCreated, supplier)
}

func (ctrl *SupplierController) GetAll(c *gin.Context) {
	suppliers, err := ctrl.SupplierRepo.FindAll()
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, suppliers)
}

func (ctrl *SupplierController) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	supplier, err := ctrl.SupplierRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Supplier not found")
		return
	}

	utils.SendSuccess(c, http.StatusOK, supplier)
}

func (ctrl *SupplierController) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	supplier, err := ctrl.SupplierRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Supplier not found")
		return
	}

	var req dto.UpdateSupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Code != "" {
		supplier.Code = req.Code
	}
	if req.Name != "" {
		supplier.Name = req.Name
	}
	if req.Address != "" {
		supplier.Address = req.Address
	}
	if req.Phone != nil {
		supplier.Phone = req.Phone
	}
	if req.Email != nil {
		supplier.Email = req.Email
	}

	if err := ctrl.SupplierRepo.Update(supplier); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, supplier)
}

func (ctrl *SupplierController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := ctrl.SupplierRepo.Delete(uint(id)); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, gin.H{"message": "Supplier deleted successfully"})
}

func (ctrl *SupplierController) Search(c *gin.Context) {
	var req dto.SearchSupplierRequest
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

	suppliers, count, err := ctrl.SupplierRepo.Search(req.Page, req.Limit, req.Order)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccessWithCount(c, http.StatusOK, suppliers, count)
}
