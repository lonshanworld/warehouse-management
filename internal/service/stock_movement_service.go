package service

import (
	"warehouse-management/internal/domain"
	"warehouse-management/internal/repository"
)

// StockMovementService defines the interface for stock movement queries
type StockMovementService interface {
	GetMovement(id uint) (*domain.StockMovement, error)
	ListMovements(limit, offset int) ([]domain.StockMovement, error)
	ListMovementsByProduct(productID uint, limit, offset int) ([]domain.StockMovement, error)
	ListMovementsByWarehouse(warehouseID uint, limit, offset int) ([]domain.StockMovement, error)
}

type stockMovementService struct {
	repo repository.StockMovementRepository
}

func NewStockMovementService(repo repository.StockMovementRepository) StockMovementService {
	return &stockMovementService{repo: repo}
}

func (s *stockMovementService) GetMovement(id uint) (*domain.StockMovement, error) {
	return s.repo.FindByID(id)
}

func (s *stockMovementService) ListMovements(limit, offset int) ([]domain.StockMovement, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.FindAll(limit, offset)
}

func (s *stockMovementService) ListMovementsByProduct(productID uint, limit, offset int) ([]domain.StockMovement, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.FindByProductID(productID, limit, offset)
}

func (s *stockMovementService) ListMovementsByWarehouse(warehouseID uint, limit, offset int) ([]domain.StockMovement, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.repo.FindByWarehouseID(warehouseID, limit, offset)
}
