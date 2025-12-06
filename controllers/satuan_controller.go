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

type SatuanController struct {
	SatuanRepo *repository.SatuanRepository
}

func NewSatuanController(satuanRepo *repository.SatuanRepository) *SatuanController {
	return &SatuanController{SatuanRepo: satuanRepo}
}

func (ctrl *SatuanController) Create(c *gin.Context) {
	var req dto.CreateSatuanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	satuan := &models.Satuan{
		Name: req.Name,
	}

	if err := ctrl.SatuanRepo.Create(satuan); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusCreated, satuan)
}

func (ctrl *SatuanController) GetAll(c *gin.Context) {
	satuans, err := ctrl.SatuanRepo.FindAll()
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, satuans)
}

func (ctrl *SatuanController) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	satuan, err := ctrl.SatuanRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Satuan not found")
		return
	}

	utils.SendSuccess(c, http.StatusOK, satuan)
}

func (ctrl *SatuanController) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	satuan, err := ctrl.SatuanRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Satuan not found")
		return
	}

	var req dto.UpdateSatuanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Name != "" {
		satuan.Name = req.Name
	}

	if err := ctrl.SatuanRepo.Update(satuan); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, satuan)
}

func (ctrl *SatuanController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := ctrl.SatuanRepo.Delete(uint(id)); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, gin.H{"message": "Satuan deleted successfully"})
}

func (ctrl *SatuanController) Search(c *gin.Context) {
	var req dto.SearchSatuanRequest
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

	satuans, count, err := ctrl.SatuanRepo.Search(req.Page, req.Limit, req.Order)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccessWithCount(c, http.StatusOK, satuans, count)
}
