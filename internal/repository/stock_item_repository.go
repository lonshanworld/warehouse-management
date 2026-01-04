package repository

import (
	"warehouse-management/internal/domain"

	"gorm.io/gorm"
)

// StockItemRepository defines the interface for stock item data access
type StockItemRepository interface {
	Create(stockItem *domain.StockItem) error
	FindByCompositeKey(productID, warehouseID uint) (*domain.StockItem, error)
	FindByWarehouseID(warehouseID uint) ([]domain.StockItem, error)
	FindByProductID(productID uint) ([]domain.StockItem, error)
	Update(stockItem *domain.StockItem) error
	Delete(productID, warehouseID uint) error
	GetTotalQuantityInWarehouse(warehouseID uint) (int, error)
	// For transaction support
	FindByCompositeKeyWithLock(tx *gorm.DB, productID, warehouseID uint) (*domain.StockItem, error)
	UpdateWithTx(tx *gorm.DB, stockItem *domain.StockItem) error
}

// stockItemRepository is the GORM implementation
type stockItemRepository struct {
	db *gorm.DB
}

// NewStockItemRepository creates a new stock item repository
func NewStockItemRepository(db *gorm.DB) StockItemRepository {
	return &stockItemRepository{db: db}
}

func (r *stockItemRepository) Create(stockItem *domain.StockItem) error {
	return r.db.Create(stockItem).Error
}

func (r *stockItemRepository) FindByCompositeKey(productID, warehouseID uint) (*domain.StockItem, error) {
	var stockItem domain.StockItem
	err := r.db.Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).
		Preload("Product").
		Preload("Warehouse").
		First(&stockItem).Error
	if err != nil {
		return nil, err
	}
	return &stockItem, nil
}

func (r *stockItemRepository) FindByWarehouseID(warehouseID uint) ([]domain.StockItem, error) {
	var stockItems []domain.StockItem
	err := r.db.Where("warehouse_id = ?", warehouseID).
		Preload("Product").
		Preload("Warehouse").
		Find(&stockItems).Error
	return stockItems, err
}

func (r *stockItemRepository) FindByProductID(productID uint) ([]domain.StockItem, error) {
	var stockItems []domain.StockItem
	err := r.db.Where("product_id = ?", productID).
		Preload("Product").
		Preload("Warehouse").
		Find(&stockItems).Error
	return stockItems, err
}

func (r *stockItemRepository) Update(stockItem *domain.StockItem) error {
	return r.db.Save(stockItem).Error
}

func (r *stockItemRepository) Delete(productID, warehouseID uint) error {
	return r.db.Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).
		Delete(&domain.StockItem{}).Error
}

func (r *stockItemRepository) GetTotalQuantityInWarehouse(warehouseID uint) (int, error) {
	var total int64
	err := r.db.Model(&domain.StockItem{}).
		Where("warehouse_id = ?", warehouseID).
		Select("COALESCE(SUM(quantity), 0)").
		Scan(&total).Error
	return int(total), err
}

// FindByCompositeKeyWithLock finds a stock item with row-level locking (FOR UPDATE)
func (r *stockItemRepository) FindByCompositeKeyWithLock(tx *gorm.DB, productID, warehouseID uint) (*domain.StockItem, error) {
	var stockItem domain.StockItem
	err := tx.Set("gorm:query_option", "FOR UPDATE").
		Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).
		First(&stockItem).Error
	if err != nil {
		return nil, err
	}
	return &stockItem, nil
}

// UpdateWithTx updates a stock item within a transaction
func (r *stockItemRepository) UpdateWithTx(tx *gorm.DB, stockItem *domain.StockItem) error {
	return tx.Save(stockItem).Error
}
