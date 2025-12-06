package repository

import (
	"inventory_be/models"

	"gorm.io/gorm"
)

type SupplierRepository struct {
	DB *gorm.DB
}

func NewSupplierRepository(db *gorm.DB) *SupplierRepository {
	return &SupplierRepository{DB: db}
}

func (r *SupplierRepository) Create(supplier *models.Supplier) error {
	return r.DB.Create(supplier).Error
}

func (r *SupplierRepository) FindAll() ([]models.Supplier, error) {
	var suppliers []models.Supplier
	err := r.DB.Find(&suppliers).Error
	return suppliers, err
}

func (r *SupplierRepository) FindByID(id uint) (*models.Supplier, error) {
	var supplier models.Supplier
	err := r.DB.First(&supplier, id).Error
	return &supplier, err
}

func (r *SupplierRepository) Update(supplier *models.Supplier) error {
	return r.DB.Save(supplier).Error
}

func (r *SupplierRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Supplier{}, id).Error
}

func (r *SupplierRepository) Search(page, limit int, order string) ([]models.Supplier, int64, error) {
	var suppliers []models.Supplier
	var count int64

	query := r.DB.Model(&models.Supplier{})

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
	if err := query.Order(order).Limit(limit).Offset(offset).Find(&suppliers).Error; err != nil {
		return nil, 0, err
	}

	return suppliers, count, nil
}
