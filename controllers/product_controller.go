package controllers

import (
	"fmt"
	"inventory_be/dto"
	"inventory_be/models"
	"inventory_be/repository"
	"inventory_be/utils"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type ProductController struct {
	ProductRepo *repository.ProductRepository
}

func NewProductController(productRepo *repository.ProductRepository) *ProductController {
	return &ProductController{ProductRepo: productRepo}
}

func (ctrl *ProductController) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	// ShouldBind supports both JSON and MultipartForm if headers are set correctly
	if err := c.ShouldBind(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Check if product code already exists
	if _, err := ctrl.ProductRepo.FindByCode(req.Code); err == nil {
		utils.SendError(c, http.StatusBadRequest, "Product code already exists")
		return
	}

	// Handle Image Upload
	// Handle Image Upload
	// Check if "image" file is present
	// Actually, for simplicity, let's look for "image" file.
	// If the client sends a file field named "image", c.FormFile("image") will find it.
	// The req.Image string might be empty or contain the filename depending on binding.

	var imageFilename *string
	if req.Image != nil {
		imageFilename = req.Image
	}

	fileHeader, err := c.FormFile("image")
	if err == nil {
		// File exists
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(fileHeader.Filename))
		uploadPath := filepath.Join("public", "images", "products", filename)

		if err := c.SaveUploadedFile(fileHeader, uploadPath); err != nil {
			utils.SendError(c, http.StatusInternalServerError, "Failed to save image: "+err.Error())
			return
		}
		imageFilename = &filename
	}

	stock := 0
	if req.Stock != nil {
		stock = *req.Stock
	}

	product := &models.Product{
		JenisMID:    req.JenisMID,
		GudangMID:   req.GudangMID,
		SatuanMID:   req.SatuanMID,
		SupplierMID: req.SupplierMID,
		Code:        req.Code,
		Name:        req.Name,
		Price:       req.Price,
		Stock:       stock,
		QrCode:      req.QrCode,
		Image:       imageFilename,
	}

	if err := ctrl.ProductRepo.Create(product); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusCreated, product)
}

func (ctrl *ProductController) GetAll(c *gin.Context) {
	products, err := ctrl.ProductRepo.FindAll()
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, products)
}

func (ctrl *ProductController) GetByID(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	product, err := ctrl.ProductRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Product not found")
		return
	}

	utils.SendSuccess(c, http.StatusOK, product)
}

func (ctrl *ProductController) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	product, err := ctrl.ProductRepo.FindByID(uint(id))
	if err != nil {
		utils.SendError(c, http.StatusNotFound, "Product not found")
		return
	}

	var req dto.UpdateProductRequest
	if err := c.ShouldBind(&req); err != nil {
		utils.SendError(c, http.StatusBadRequest, err.Error())
		return
	}

	// Handle Image Upload
	fileHeader, err := c.FormFile("image")
	if err == nil {
		// File exists
		filename := fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(fileHeader.Filename))
		uploadPath := filepath.Join("public", "images", "products", filename)

		if err := c.SaveUploadedFile(fileHeader, uploadPath); err != nil {
			utils.SendError(c, http.StatusInternalServerError, "Failed to save image: "+err.Error())
			return
		}
		product.Image = &filename
	} else if req.Image != nil {
		// If no file uploaded but image string is provided (e.g. JSON update), update it
		// Note: If sending multipart, req.Image might be empty if not explicitly sent as text field.
		// We only update if explicitly provided or file uploaded.
		product.Image = req.Image
	}

	if req.JenisMID != 0 {
		product.JenisMID = req.JenisMID
	}
	if req.GudangMID != 0 {
		product.GudangMID = req.GudangMID
	}
	if req.SatuanMID != 0 {
		product.SatuanMID = req.SatuanMID
	}
	if req.SupplierMID != nil {
		product.SupplierMID = req.SupplierMID
	}
	if req.Code != "" {
		if req.Code != product.Code {
			if _, err := ctrl.ProductRepo.FindByCode(req.Code); err == nil {
				utils.SendError(c, http.StatusBadRequest, "Product code already exists")
				return
			}
		}
		product.Code = req.Code
	}
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Price != 0 {
		product.Price = req.Price
	}
	if req.QrCode != "" {
		product.QrCode = req.QrCode
	}

	if err := ctrl.ProductRepo.Update(product); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, product)
}

func (ctrl *ProductController) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))

	if err := ctrl.ProductRepo.Delete(uint(id)); err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccess(c, http.StatusOK, gin.H{"message": "Product deleted successfully"})
}

func (ctrl *ProductController) Search(c *gin.Context) {
	var req dto.SearchProductRequest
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

	products, count, err := ctrl.ProductRepo.Search(req.Page, req.Limit, req.Order, req.SupplierMID, req.JenisMID, req.GudangMID, req.QrCode)
	if err != nil {
		utils.SendError(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SendSuccessWithCount(c, http.StatusOK, products, count)
}
