package repository

import (
	"inventory_be/models"

	"gorm.io/gorm"
)

type SatuanRepository struct {
	DB *gorm.DB
}

func NewSatuanRepository(db *gorm.DB) *SatuanRepository {
	return &SatuanRepository{DB: db}
}

func (r *SatuanRepository) Create(satuan *models.Satuan) error {
	return r.DB.Create(satuan).Error
}

func (r *SatuanRepository) FindAll() ([]models.Satuan, error) {
	var satuans []models.Satuan
	err := r.DB.Find(&satuans).Error
	return satuans, err
}

func (r *SatuanRepository) FindByID(id uint) (*models.Satuan, error) {
	var satuan models.Satuan
	err := r.DB.First(&satuan, id).Error
	return &satuan, err
}

func (r *SatuanRepository) Update(satuan *models.Satuan) error {
	return r.DB.Save(satuan).Error
}

func (r *SatuanRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Satuan{}, id).Error
}

func (r *SatuanRepository) Search(page, limit int, order string) ([]models.Satuan, int64, error) {
	var satuans []models.Satuan
	var count int64

	query := r.DB.Model(&models.Satuan{})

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
	if err := query.Order(order).Limit(limit).Offset(offset).Find(&satuans).Error; err != nil {
		return nil, 0, err
	}

	return satuans, count, nil
}
