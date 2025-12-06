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

type GudangController struct {
	GudangRepo *repository.GudangRepository
}

func NewGudangController(gudangRepo *repository.GudangRepository) *GudangController {
	return &GudangController{GudangRepo: gudangRepo}
}

func (ctrl *GudangController) Create(c *gin.Context) {
	var req dto.CreateGudangRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	gudang := &models.Gudang{
		Code: req.Code,
		Name: req.Name,
		Desc: req.Desc,
	}

	if err := ctrl.GudangRepo.Create(gudang); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusCreated, gudang)
}

func (ctrl *GudangController) GetAll(c *gin.Context) {
	gudangs, err := ctrl.GudangRepo.FindAll()
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, gudangs)
}

func (ctrl *GudangController) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	gudang, err := ctrl.GudangRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Gudang not found")
		return
	}

	utils.SendSuccess(c, http.StatusOK, gudang)
}

func (ctrl *GudangController) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	gudang, err := ctrl.GudangRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Gudang not found")
		return
	}

	var req dto.UpdateGudangRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Code != "" {
		gudang.Code = req.Code
	}
	if req.Name != "" {
		gudang.Name = req.Name
	}
	if req.Desc != nil {
		gudang.Desc = req.Desc
	}

	if err := ctrl.GudangRepo.Update(gudang); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, gudang)
}

func (ctrl *GudangController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := ctrl.GudangRepo.Delete(uint(id)); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, gin.H{"message": "Gudang deleted successfully"})
}

func (ctrl *GudangController) Search(c *gin.Context) {
	var req dto.SearchGudangRequest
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

	gudangs, count, err := ctrl.GudangRepo.Search(req.Page, req.Limit, req.Order)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccessWithCount(c, http.StatusOK, gudangs, count)
}
