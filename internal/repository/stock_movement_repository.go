package repository

import (
	"warehouse-management/internal/domain"

	"gorm.io/gorm"
)

// StockMovementRepository defines the interface for stock movement data access
type StockMovementRepository interface {
	Create(movement *domain.StockMovement) error
	CreateWithTx(tx *gorm.DB, movement *domain.StockMovement) error
	FindByID(id uint) (*domain.StockMovement, error)
	FindAll(limit, offset int) ([]domain.StockMovement, error)
	FindByProductID(productID uint, limit, offset int) ([]domain.StockMovement, error)
	FindByWarehouseID(warehouseID uint, limit, offset int) ([]domain.StockMovement, error)
}

// stockMovementRepository is the GORM implementation
type stockMovementRepository struct {
	db *gorm.DB
}

// NewStockMovementRepository creates a new stock movement repository
func NewStockMovementRepository(db *gorm.DB) StockMovementRepository {
	return &stockMovementRepository{db: db}
}

func (r *stockMovementRepository) Create(movement *domain.StockMovement) error {
	return r.db.Create(movement).Error
}

func (r *stockMovementRepository) CreateWithTx(tx *gorm.DB, movement *domain.StockMovement) error {
	return tx.Create(movement).Error
}

func (r *stockMovementRepository) FindByID(id uint) (*domain.StockMovement, error) {
	var movement domain.StockMovement
	err := r.db.Preload("Product").
		Preload("SourceWarehouse").
		Preload("DestinationWarehouse").
		First(&movement, id).Error
	if err != nil {
		return nil, err
	}
	return &movement, nil
}

func (r *stockMovementRepository) FindAll(limit, offset int) ([]domain.StockMovement, error) {
	var movements []domain.StockMovement
	err := r.db.Preload("Product").
		Preload("SourceWarehouse").
		Preload("DestinationWarehouse").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error
	return movements, err
}

func (r *stockMovementRepository) FindByProductID(productID uint, limit, offset int) ([]domain.StockMovement, error) {
	var movements []domain.StockMovement
	err := r.db.Where("product_id = ?", productID).
		Preload("Product").
		Preload("SourceWarehouse").
		Preload("DestinationWarehouse").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error
	return movements, err
}

func (r *stockMovementRepository) FindByWarehouseID(warehouseID uint, limit, offset int) ([]domain.StockMovement, error) {
	var movements []domain.StockMovement
	err := r.db.Where("source_warehouse_id = ? OR dest_warehouse_id = ?", warehouseID, warehouseID).
		Preload("Product").
		Preload("SourceWarehouse").
		Preload("DestinationWarehouse").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&movements).Error
	return movements, err
}
