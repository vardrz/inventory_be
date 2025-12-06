package repository

import (
	"inventory_be/models"

	"gorm.io/gorm"
)

type ProductRepository struct {
	DB *gorm.DB
}

func NewProductRepository(db *gorm.DB) *ProductRepository {
	return &ProductRepository{DB: db}
}

func (r *ProductRepository) Create(product *models.Product) error {
	return r.DB.Create(product).Error
}

func (r *ProductRepository) FindAll() ([]models.Product, error) {
	var products []models.Product
	err := r.DB.Preload("Jenis").Preload("Gudang").Preload("Satuan").Find(&products).Error
	return products, err
}

func (r *ProductRepository) FindByID(id uint) (*models.Product, error) {
	var product models.Product
	err := r.DB.Preload("Jenis").Preload("Gudang").Preload("Satuan").First(&product, id).Error
	return &product, err
}

func (r *ProductRepository) FindByCode(code string) (*models.Product, error) {
	var product models.Product
	err := r.DB.Where("code = ?", code).First(&product).Error
	return &product, err
}

func (r *ProductRepository) Update(product *models.Product) error {
	return r.DB.Save(product).Error
}

func (r *ProductRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Product{}, id).Error
}

func (r *ProductRepository) UpdateStock(id uint, newStock int) error {
	return r.DB.Model(&models.Product{}).Where("id = ?", id).Update("stock", newStock).Error
}

func (r *ProductRepository) Search(page, limit int, order string, supplierID, jenisID, gudangID *uint, qrCode *string) ([]models.Product, int64, error) {
	var products []models.Product
	var count int64

	query := r.DB.Model(&models.Product{})

	// Apply filters
	if supplierID != nil {
		query = query.Where("supplier_m_id = ?", *supplierID)
	}
	if jenisID != nil {
		query = query.Where("jenis_m_id = ?", *jenisID)
	}
	if gudangID != nil {
		query = query.Where("gudang_m_id = ?", *gudangID)
	}
	if qrCode != nil && *qrCode != "" {
		query = query.Where("qr_code = ?", *qrCode)
	}

	// Count total records
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// Apply ordering
	if order == "" {
		order = "id DESC"
	}

	// Apply pagination and preload relations
	offset := (page - 1) * limit
	if err := query.Preload("Jenis").Preload("Gudang").Preload("Satuan").Preload("Supplier").
		Order(order).Limit(limit).Offset(offset).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, count, nil
}
