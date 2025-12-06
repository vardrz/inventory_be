package repository

import (
	"inventory_be/models"

	"gorm.io/gorm"
)

type JenisRepository struct {
	DB *gorm.DB
}

func NewJenisRepository(db *gorm.DB) *JenisRepository {
	return &JenisRepository{DB: db}
}

func (r *JenisRepository) Create(jenis *models.Jenis) error {
	return r.DB.Create(jenis).Error
}

func (r *JenisRepository) FindAll() ([]models.Jenis, error) {
	var jeniss []models.Jenis
	err := r.DB.Find(&jeniss).Error
	return jeniss, err
}

func (r *JenisRepository) FindByID(id uint) (*models.Jenis, error) {
	var jenis models.Jenis
	err := r.DB.First(&jenis, id).Error
	return &jenis, err
}

func (r *JenisRepository) Update(jenis *models.Jenis) error {
	return r.DB.Save(jenis).Error
}

func (r *JenisRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Jenis{}, id).Error
}

func (r *JenisRepository) Search(page, limit int, order string) ([]models.Jenis, int64, error) {
	var jeniss []models.Jenis
	var count int64

	query := r.DB.Model(&models.Jenis{})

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
	if err := query.Order(order).Limit(limit).Offset(offset).Find(&jeniss).Error; err != nil {
		return nil, 0, err
	}

	return jeniss, count, nil
}
