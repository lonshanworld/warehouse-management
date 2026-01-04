package service

import (
	"errors"
	"fmt"
	"warehouse-management/internal/domain"
	"warehouse-management/internal/repository"

	"gorm.io/gorm"
)

// InventoryService defines the interface for inventory business logic
type InventoryService interface {
	// Stock management
	AddStock(productID, warehouseID uint, quantity int, notes string) error
	RemoveStock(productID, warehouseID uint, quantity int, notes string) error
	AdjustStock(productID, warehouseID uint, newQuantity int, notes string) error
	TransferStock(request TransferStockRequest) error
	
	// Query operations
	GetStockByWarehouse(warehouseID uint) ([]domain.StockItem, error)
	GetStockByProduct(productID uint) ([]domain.StockItem, error)
	GetStockItem(productID, warehouseID uint) (*domain.StockItem, error)
}

// TransferStockRequest represents a stock transfer request
type TransferStockRequest struct {
	ProductID          uint   `json:"product_id" binding:"required"`
	SourceWarehouseID  uint   `json:"source_warehouse_id" binding:"required"`
	DestWarehouseID    uint   `json:"dest_warehouse_id" binding:"required"`
	Quantity           int    `json:"quantity" binding:"required,gt=0"`
	Notes              string `json:"notes"`
}

// inventoryService is the implementation
type inventoryService struct {
	db                  *gorm.DB
	stockItemRepo       repository.StockItemRepository
	stockMovementRepo   repository.StockMovementRepository
	warehouseRepo       repository.WarehouseRepository
}

// NewInventoryService creates a new inventory service
func NewInventoryService(
	db *gorm.DB,
	stockItemRepo repository.StockItemRepository,
	stockMovementRepo repository.StockMovementRepository,
	warehouseRepo repository.WarehouseRepository,
) InventoryService {
	return &inventoryService{
		db:                db,
		stockItemRepo:     stockItemRepo,
		stockMovementRepo: stockMovementRepo,
		warehouseRepo:     warehouseRepo,
	}
}

// TransferStock implements the deep detail database logic with transaction and locking
func (s *inventoryService) TransferStock(request TransferStockRequest) error {
	// Validate source and destination are different
	if request.SourceWarehouseID == request.DestWarehouseID {
		return errors.New("source and destination warehouses must be different")
	}

	// Start transaction
	tx := s.db.Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}
	
	// Ensure rollback on any error
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Step 1: Lock the source row using FOR UPDATE
	sourceStock, err := s.stockItemRepo.FindByCompositeKeyWithLock(tx, request.ProductID, request.SourceWarehouseID)
	if err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("source stock not found for product %d in warehouse %d", request.ProductID, request.SourceWarehouseID)
		}
		return fmt.Errorf("failed to lock source stock: %w", err)
	}

	// Step 2: Check if source.Quantity >= request.Quantity
	if sourceStock.Quantity < request.Quantity {
		tx.Rollback()
		return fmt.Errorf("insufficient stock: requested %d but only %d available", request.Quantity, sourceStock.Quantity)
	}

	// Step 3: Get destination warehouse to check capacity
	destWarehouse, err := s.warehouseRepo.FindByID(request.DestWarehouseID)
	if err != nil {
		tx.Rollback()
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("destination warehouse %d not found", request.DestWarehouseID)
		}
		return fmt.Errorf("failed to find destination warehouse: %w", err)
	}

	// Step 4: Check destination capacity: Sum(StockItem.Quantity) + request.Quantity <= Warehouse.MaxCapacity
	currentTotal, err := s.stockItemRepo.GetTotalQuantityInWarehouse(request.DestWarehouseID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to calculate warehouse capacity: %w", err)
	}

	if currentTotal+request.Quantity > destWarehouse.MaxCapacity {
		tx.Rollback()
		return fmt.Errorf("destination warehouse capacity exceeded: current=%d, incoming=%d, max=%d",
			currentTotal, request.Quantity, destWarehouse.MaxCapacity)
	}

	// Step 5: Update source stock
	sourceStock.Quantity -= request.Quantity
	if err := s.stockItemRepo.UpdateWithTx(tx, sourceStock); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to update source stock: %w", err)
	}

	// Step 6: Update or create destination stock
	destStock, err := s.stockItemRepo.FindByCompositeKeyWithLock(tx, request.ProductID, request.DestWarehouseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Create new stock item at destination
			destStock = &domain.StockItem{
				ProductID:   request.ProductID,
				WarehouseID: request.DestWarehouseID,
				Quantity:    request.Quantity,
			}
			if err := tx.Create(destStock).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to create destination stock: %w", err)
			}
		} else {
			tx.Rollback()
			return fmt.Errorf("failed to lock destination stock: %w", err)
		}
	} else {
		// Update existing stock
		destStock.Quantity += request.Quantity
		if err := s.stockItemRepo.UpdateWithTx(tx, destStock); err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to update destination stock: %w", err)
		}
	}

	// Step 7: Create StockMovement log
	movement := &domain.StockMovement{
		ProductID:         request.ProductID,
		SourceWarehouseID: &request.SourceWarehouseID,
		DestWarehouseID:   &request.DestWarehouseID,
		Quantity:          request.Quantity,
		MovementType:      domain.MovementTypeTransfer,
		Notes:             request.Notes,
	}
	if err := s.stockMovementRepo.CreateWithTx(tx, movement); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to create movement log: %w", err)
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// AddStock adds stock to a warehouse
func (s *inventoryService) AddStock(productID, warehouseID uint, quantity int, notes string) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	// Check warehouse capacity
	warehouse, err := s.warehouseRepo.FindByID(warehouseID)
	if err != nil {
		return fmt.Errorf("warehouse not found: %w", err)
	}

	currentTotal, err := s.stockItemRepo.GetTotalQuantityInWarehouse(warehouseID)
	if err != nil {
		return fmt.Errorf("failed to calculate capacity: %w", err)
	}

	if currentTotal+quantity > warehouse.MaxCapacity {
		return fmt.Errorf("warehouse capacity exceeded")
	}

	// Use transaction
	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// Find or create stock item
	stockItem, err := s.stockItemRepo.FindByCompositeKey(productID, warehouseID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			stockItem = &domain.StockItem{
				ProductID:   productID,
				WarehouseID: warehouseID,
				Quantity:    quantity,
			}
			if err := tx.Create(stockItem).Error; err != nil {
				tx.Rollback()
				return fmt.Errorf("failed to create stock: %w", err)
			}
		} else {
			tx.Rollback()
			return err
		}
	} else {
		stockItem.Quantity += quantity
		if err := tx.Save(stockItem).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to update stock: %w", err)
		}
	}

	// Log movement
	movement := &domain.StockMovement{
		ProductID:       productID,
		DestWarehouseID: &warehouseID,
		Quantity:        quantity,
		MovementType:    domain.MovementTypeIn,
		Notes:           notes,
	}
	if err := s.stockMovementRepo.CreateWithTx(tx, movement); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to log movement: %w", err)
	}

	return tx.Commit().Error
}

// RemoveStock removes stock from a warehouse
func (s *inventoryService) RemoveStock(productID, warehouseID uint, quantity int, notes string) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	stockItem, err := s.stockItemRepo.FindByCompositeKeyWithLock(tx, productID, warehouseID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("stock not found: %w", err)
	}

	if stockItem.Quantity < quantity {
		tx.Rollback()
		return fmt.Errorf("insufficient stock: have %d, requested %d", stockItem.Quantity, quantity)
	}

	stockItem.Quantity -= quantity
	if err := s.stockItemRepo.UpdateWithTx(tx, stockItem); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to update stock: %w", err)
	}

	movement := &domain.StockMovement{
		ProductID:         productID,
		SourceWarehouseID: &warehouseID,
		Quantity:          quantity,
		MovementType:      domain.MovementTypeOut,
		Notes:             notes,
	}
	if err := s.stockMovementRepo.CreateWithTx(tx, movement); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to log movement: %w", err)
	}

	return tx.Commit().Error
}

// AdjustStock adjusts stock to a specific quantity
func (s *inventoryService) AdjustStock(productID, warehouseID uint, newQuantity int, notes string) error {
	if newQuantity < 0 {
		return errors.New("quantity cannot be negative")
	}

	tx := s.db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	stockItem, err := s.stockItemRepo.FindByCompositeKeyWithLock(tx, productID, warehouseID)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("stock not found: %w", err)
	}

	oldQuantity := stockItem.Quantity
	stockItem.Quantity = newQuantity

	if err := s.stockItemRepo.UpdateWithTx(tx, stockItem); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to update stock: %w", err)
	}

	movement := &domain.StockMovement{
		ProductID:       productID,
		DestWarehouseID: &warehouseID,
		Quantity:        newQuantity - oldQuantity,
		MovementType:    domain.MovementTypeAdjust,
		Notes:           fmt.Sprintf("Adjusted from %d to %d: %s", oldQuantity, newQuantity, notes),
	}
	if err := s.stockMovementRepo.CreateWithTx(tx, movement); err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to log movement: %w", err)
	}

	return tx.Commit().Error
}

// GetStockByWarehouse retrieves all stock items in a warehouse
func (s *inventoryService) GetStockByWarehouse(warehouseID uint) ([]domain.StockItem, error) {
	return s.stockItemRepo.FindByWarehouseID(warehouseID)
}

// GetStockByProduct retrieves all stock items for a product
func (s *inventoryService) GetStockByProduct(productID uint) ([]domain.StockItem, error) {
	return s.stockItemRepo.FindByProductID(productID)
}

// GetStockItem retrieves a specific stock item
func (s *inventoryService) GetStockItem(productID, warehouseID uint) (*domain.StockItem, error) {
	return s.stockItemRepo.FindByCompositeKey(productID, warehouseID)
}
