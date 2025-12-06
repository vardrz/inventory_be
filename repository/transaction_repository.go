package repository

import (
	"inventory_be/models"
	"time"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	DB *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{DB: db}
}

func (r *TransactionRepository) Create(transaction *models.Transaction) error {
	return r.DB.Create(transaction).Error
}

func (r *TransactionRepository) FindAll() ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.DB.Preload("Product").Order("datetime DESC").Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) FindByID(id uint) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.DB.Preload("Product").First(&transaction, id).Error
	return &transaction, err
}

func (r *TransactionRepository) FindByProductID(productID uint) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.DB.Where("product_m_id = ?", productID).Order("datetime DESC").Find(&transactions).Error
	return transactions, err
}

func (r *TransactionRepository) Delete(id uint) error {
	return r.DB.Delete(&models.Transaction{}, id).Error
}

func (r *TransactionRepository) FindByProductDateAndType(productID uint, date string, transactionType string) (*models.Transaction, error) {
	var transaction models.Transaction
	// Use DATE() function for MariaDB/MySQL to compare date part only
	err := r.DB.Where("product_m_id = ? AND DATE(datetime) = ? AND type = ?", productID, date, transactionType).First(&transaction).Error
	return &transaction, err
}

func (r *TransactionRepository) UpdateQty(id uint, newQty int) error {
	return r.DB.Model(&models.Transaction{}).Where("id = ?", id).Update("qty", newQty).Error
}

func (r *TransactionRepository) Search(page, limit int, order string, transactionType *string, datetimeFrom, datetimeTo *string) ([]models.Transaction, int64, error) {
	var transactions []models.Transaction
	var count int64

	query := r.DB.Model(&models.Transaction{})

	// Apply filters
	if transactionType != nil && *transactionType != "" {
		query = query.Where("type = ?", *transactionType)
	}
	if datetimeFrom != nil && *datetimeFrom != "" {
		// Try to parse and format to standard DB datetime
		if t, err := time.Parse(time.RFC3339, *datetimeFrom); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime >= ?", formatted)
		} else if t, err := time.Parse("2006-01-02 15:04:05", *datetimeFrom); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime >= ?", formatted)
		} else {
			// Fallback to raw string
			query = query.Where("datetime >= ?", *datetimeFrom)
		}
	}
	if datetimeTo != nil && *datetimeTo != "" {
		// Try to parse and format to standard DB datetime
		if t, err := time.Parse(time.RFC3339, *datetimeTo); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime <= ?", formatted)
		} else if t, err := time.Parse("2006-01-02 15:04:05", *datetimeTo); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime <= ?", formatted)
		} else {
			// Fallback to raw string
			query = query.Where("datetime <= ?", *datetimeTo)
		}
	}

	// Count total records
	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	// Apply ordering
	if order == "" {
		order = "datetime DESC"
	}

	// Apply pagination and preload relations
	offset := (page - 1) * limit
	if err := query.Preload("Product.Gudang").Preload("Product.Supplier").Order(order).Limit(limit).Offset(offset).Find(&transactions).Error; err != nil {
		return nil, 0, err
	}

	return transactions, count, nil
}

func (r *TransactionRepository) FindAllWithFilter(transactionType *string, datetimeFrom, datetimeTo *string) ([]models.Transaction, error) {
	var transactions []models.Transaction

	query := r.DB.Model(&models.Transaction{})

	// Apply filters
	if transactionType != nil && *transactionType != "" {
		query = query.Where("type = ?", *transactionType)
	}
	if datetimeFrom != nil && *datetimeFrom != "" {
		// Try to parse and format to standard DB datetime
		if t, err := time.Parse(time.RFC3339, *datetimeFrom); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime >= ?", formatted)
		} else if t, err := time.Parse("2006-01-02 15:04:05", *datetimeFrom); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime >= ?", formatted)
		} else {
			query = query.Where("datetime >= ?", *datetimeFrom)
		}
	}
	if datetimeTo != nil && *datetimeTo != "" {
		// Try to parse and format to standard DB datetime
		if t, err := time.Parse(time.RFC3339, *datetimeTo); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime <= ?", formatted)
		} else if t, err := time.Parse("2006-01-02 15:04:05", *datetimeTo); err == nil {
			formatted := t.Format("2006-01-02 15:04:05")
			query = query.Where("datetime <= ?", formatted)
		} else {
			query = query.Where("datetime <= ?", *datetimeTo)
		}
	}

	// Preload relations and order
	if err := query.Preload("Product.Gudang").Preload("Product.Supplier").Order("datetime DESC").Find(&transactions).Error; err != nil {
		return nil, err
	}

	return transactions, nil
}
