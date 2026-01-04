package repository

import (
	"warehouse-management/internal/domain"

	"gorm.io/gorm"
)

// WarehouseRepository defines the interface for warehouse data access
type WarehouseRepository interface {
	Create(warehouse *domain.Warehouse) error
	FindByID(id uint) (*domain.Warehouse, error)
	FindByCode(code string) (*domain.Warehouse, error)
	FindAll(limit, offset int) ([]domain.Warehouse, error)
	Update(warehouse *domain.Warehouse) error
	Delete(id uint) error
}

// warehouseRepository is the GORM implementation
type warehouseRepository struct {
	db *gorm.DB
}

// NewWarehouseRepository creates a new warehouse repository
func NewWarehouseRepository(db *gorm.DB) WarehouseRepository {
	return &warehouseRepository{db: db}
}

func (r *warehouseRepository) Create(warehouse *domain.Warehouse) error {
	return r.db.Create(warehouse).Error
}

func (r *warehouseRepository) FindByID(id uint) (*domain.Warehouse, error) {
	var warehouse domain.Warehouse
	err := r.db.First(&warehouse, id).Error
	if err != nil {
		return nil, err
	}
	return &warehouse, nil
}

func (r *warehouseRepository) FindByCode(code string) (*domain.Warehouse, error) {
	var warehouse domain.Warehouse
	err := r.db.Where("code = ?", code).First(&warehouse).Error
	if err != nil {
		return nil, err
	}
	return &warehouse, nil
}

func (r *warehouseRepository) FindAll(limit, offset int) ([]domain.Warehouse, error) {
	var warehouses []domain.Warehouse
	err := r.db.Limit(limit).Offset(offset).Find(&warehouses).Error
	return warehouses, err
}

func (r *warehouseRepository) Update(warehouse *domain.Warehouse) error {
	return r.db.Save(warehouse).Error
}

func (r *warehouseRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Warehouse{}, id).Error
}
