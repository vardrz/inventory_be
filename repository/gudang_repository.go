package repository

import (
	"inventory_be/models"

	"gorm.io/gorm"
)

type GudangRepository struct {
	DB *gorm.DB
}

func NewGudangRepository(db *gorm.DB) *GudangRepository {
	return &GudangRepository{DB: db}
}

func (r *GudangRepository) Create(gudang *models.Gudang) error {
	return r.DB.Create(gudang).Error
}

func (r *GudangRepository) FindAll() ([]models.Gudang, error) {
	var gudangs []models.Gudang
	err := r.DB.Find(&gudangs).Error
	return gudangs, err
}

func (r *GudangRepository) FindByID(id uint) (*models.Gudang, error) {
	var gudang models.Gudang
	err := r.DB.First(&gudang, id).Error
	return &gudang, err
}

func (r *GudangRepository) Update(gudang *models.Gudang) error {
	return r.DB.Save(gudang).Error
}

func (r *GudangRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Gudang{}, id).Error
}

func (r *GudangRepository) Search(page, limit int, order string) ([]models.Gudang, int64, error) {
	var gudangs []models.Gudang
	var count int64

	query := r.DB.Model(&models.Gudang{})

	// Count total records
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// Apply ordering
	if order == "" {
		order = "id DESC"
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Order(order).Limit(limit).Offset(offset).Find(&gudangs).Error; err != nil {
		return nil, 0, err
	}

	return gudangs, count, nil
}
