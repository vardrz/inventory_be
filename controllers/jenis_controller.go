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

type JenisController struct {
	JenisRepo *repository.JenisRepository
}

func NewJenisController(jenisRepo *repository.JenisRepository) *JenisController {
	return &JenisController{JenisRepo: jenisRepo}
}

func (ctrl *JenisController) Create(c *gin.Context) {
	var req dto.CreateJenisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	jenis := &models.Jenis{
		Name: req.Name,
		Desc: req.Desc,
	}

	if err := ctrl.JenisRepo.Create(jenis); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusCreated, jenis)
}

func (ctrl *JenisController) GetAll(c *gin.Context) {
	jeniss, err := ctrl.JenisRepo.FindAll()
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, jeniss)
}

func (ctrl *JenisController) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	jenis, err := ctrl.JenisRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Jenis not found")
		return
	}

	utils.SendSuccess(c, http.StatusOK, jenis)
}

func (ctrl *JenisController) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	jenis, err := ctrl.JenisRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Jenis not found")
		return
	}

	var req dto.UpdateJenisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Name != "" {
		jenis.Name = req.Name
	}
	if req.Desc != nil {
		jenis.Desc = req.Desc
	}

	if err := ctrl.JenisRepo.Update(jenis); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, jenis)
}

func (ctrl *JenisController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := ctrl.JenisRepo.Delete(uint(id)); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, gin.H{"message": "Jenis deleted successfully"})
}

func (ctrl *JenisController) Search(c *gin.Context) {
	var req dto.SearchJenisRequest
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

	jeniss, count, err := ctrl.JenisRepo.Search(req.Page, req.Limit, req.Order)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccessWithCount(c, http.StatusOK, jeniss, count)
}
