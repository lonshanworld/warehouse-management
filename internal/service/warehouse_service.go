package service

import (
	"warehouse-management/internal/domain"
	"warehouse-management/internal/repository"
)

// WarehouseService defines the interface for warehouse business logic
type WarehouseService interface {
	CreateWarehouse(warehouse *domain.Warehouse) error
	GetWarehouse(id uint) (*domain.Warehouse, error)
	GetWarehouseByCode(code string) (*domain.Warehouse, error)
	ListWarehouses(limit, offset int) ([]domain.Warehouse, error)
	UpdateWarehouse(warehouse *domain.Warehouse) error
	DeleteWarehouse(id uint) error
}

type warehouseService struct {
	repo repository.WarehouseRepository
}

func NewWarehouseService(repo repository.WarehouseRepository) WarehouseService {
	return &warehouseService{repo: repo}
}

func (s *warehouseService) CreateWarehouse(warehouse *domain.Warehouse) error {
	return s.repo.Create(warehouse)
}

func (s *warehouseService) GetWarehouse(id uint) (*domain.Warehouse, error) {
	return s.repo.FindByID(id)
}

func (s *warehouseService) GetWarehouseByCode(code string) (*domain.Warehouse, error) {
	return s.repo.FindByCode(code)
}

func (s *warehouseService) ListWarehouses(limit, offset int) ([]domain.Warehouse, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.FindAll(limit, offset)
}

func (s *warehouseService) UpdateWarehouse(warehouse *domain.Warehouse) error {
	return s.repo.Update(warehouse)
}

func (s *warehouseService) DeleteWarehouse(id uint) error {
	return s.repo.Delete(id)
}
