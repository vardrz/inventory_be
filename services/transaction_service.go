package services

import (
	"bytes"
	"errors"
	"fmt"
	"inventory_be/dto"
	"inventory_be/models"
	"inventory_be/repository"

	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

type TransactionService struct {
	TransactionRepo *repository.TransactionRepository
	ProductRepo     *repository.ProductRepository
}

func NewTransactionService(transactionRepo *repository.TransactionRepository, productRepo *repository.ProductRepository) *TransactionService {
	return &TransactionService{
		TransactionRepo: transactionRepo,
		ProductRepo:     productRepo,
	}
}

func (s *TransactionService) CreateTransaction(req dto.CreateTransactionRequest) (*models.Transaction, error) {
	// Validate product exists
	product, err := s.ProductRepo.FindByID(req.ProductMID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	// Check stock for "out" transactions
	if req.Type == "out" {
		if product.Stock < req.Qty {
			return nil, fmt.Errorf("Stok tidak mencukupi. Tersedia: %d, Diminta: %d", product.Stock, req.Qty)
		}
	}

	// Check if transaction exists for same product, date, and type
	dateStr := req.Datetime.Format("2006-01-02")
	existingTrx, err := s.TransactionRepo.FindByProductDateAndType(req.ProductMID, dateStr, req.Type)

	if err == nil {
		// Transaction exists, update quantity
		newQty := existingTrx.Qty + req.Qty

		// Start transaction for atomic update
		err = s.TransactionRepo.DB.Transaction(func(tx *gorm.DB) error {
			// Update transaction qty
			if err := tx.Model(&models.Transaction{}).Where("id = ?", existingTrx.ID).Update("qty", newQty).Error; err != nil {
				return err
			}

			// Update product stock
			newStock := product.Stock
			if req.Type == "in" {
				newStock += req.Qty
			} else if req.Type == "out" {
				newStock -= req.Qty
			}

			if err := tx.Model(&models.Product{}).Where("id = ?", req.ProductMID).Update("stock", newStock).Error; err != nil {
				return err
			}

			return nil
		})

		if err != nil {
			return nil, err
		}

		// Return updated transaction
		existingTrx.Qty = newQty
		return existingTrx, nil

	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// Database error
		return nil, err
	}

	// Transaction does not exist, create new
	transaction := &models.Transaction{
		TransactionID: req.TransactionID,
		Type:          req.Type,
		Datetime:      req.Datetime,
		ProductMID:    req.ProductMID,
		Qty:           req.Qty,
	}

	// Start transaction
	err = s.TransactionRepo.DB.Transaction(func(tx *gorm.DB) error {
		// Create transaction record
		if err := tx.Create(transaction).Error; err != nil {
			return err
		}

		// Update product stock
		newStock := product.Stock
		if req.Type == "in" {
			newStock += req.Qty
		} else if req.Type == "out" {
			newStock -= req.Qty
		}

		if err := tx.Model(&models.Product{}).Where("id = ?", req.ProductMID).Update("stock", newStock).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return transaction, nil
}

func (s *TransactionService) GetAllTransactions() ([]models.Transaction, error) {
	return s.TransactionRepo.FindAll()
}

func (s *TransactionService) GetTransactionByID(id uint) (*models.Transaction, error) {
	return s.TransactionRepo.FindByID(id)
}

func (s *TransactionService) GetTransactionsByProductID(productID uint) ([]models.Transaction, error) {
	return s.TransactionRepo.FindByProductID(productID)
}

func (s *TransactionService) ExportTransactions(req dto.SearchTransactionRequest) (*bytes.Buffer, error) {
	transactions, err := s.TransactionRepo.FindAllWithFilter(req.Type, req.DatetimeFrom, req.DatetimeTo)
	if err != nil {
		return nil, err
	}

	f := excelize.NewFile()
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()

	// Create Sheet
	sheetName := "Transactions"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, err
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1") // Delete default sheet

	// Set Headers
	headers := []string{"Transaction ID", "Tanggal", "Waktu", "Type", "Product Name", "QR Code", "Gudang", "Supplier", "Qty", "Total"}
	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	// Style Header
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#CCCCCC"}, Pattern: 1},
	})
	f.SetCellStyle(sheetName, "A1", "J1", style)

	// Populate Data
	for i, trx := range transactions {
		row := i + 2

		// Format Date and Time
		tanggal := trx.Datetime.Format("02/01/2006")
		waktu := trx.Datetime.Format("15:04")

		// Calculate Total
		total := trx.Product.Price * float64(trx.Qty)

		// Supplier Name (handle nil)
		supplierName := "-"
		if trx.Product.Supplier != nil {
			supplierName = trx.Product.Supplier.Name
		}

		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), trx.TransactionID)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), tanggal)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), waktu)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), trx.Type)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), trx.Product.Name)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), trx.Product.QrCode)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), trx.Product.Gudang.Name)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), supplierName)
		f.SetCellValue(sheetName, fmt.Sprintf("I%d", row), trx.Qty)
		f.SetCellValue(sheetName, fmt.Sprintf("J%d", row), total)
	}

	// Adjust column width (optional, simple estimation)
	f.SetColWidth(sheetName, "A", "A", 20)
	f.SetColWidth(sheetName, "B", "C", 15)
	f.SetColWidth(sheetName, "D", "D", 10)
	f.SetColWidth(sheetName, "E", "E", 30)
	f.SetColWidth(sheetName, "F", "H", 20)
	f.SetColWidth(sheetName, "I", "J", 15)

	return f.WriteToBuffer()
}
