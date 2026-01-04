package service

import (
	"warehouse-management/internal/domain"
	"warehouse-management/internal/repository"
)

// ProductService defines the interface for product business logic
type ProductService interface {
	CreateProduct(product *domain.Product) error
	GetProduct(id uint) (*domain.Product, error)
	GetProductBySKU(sku string) (*domain.Product, error)
	ListProducts(limit, offset int) ([]domain.Product, error)
	UpdateProduct(product *domain.Product) error
	DeleteProduct(id uint) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) CreateProduct(product *domain.Product) error {
	return s.repo.Create(product)
}

func (s *productService) GetProduct(id uint) (*domain.Product, error) {
	return s.repo.FindByID(id)
}

func (s *productService) GetProductBySKU(sku string) (*domain.Product, error) {
	return s.repo.FindBySKU(sku)
}

func (s *productService) ListProducts(limit, offset int) ([]domain.Product, error) {
	if limit <= 0 {
		limit = 10
	}
	return s.repo.FindAll(limit, offset)
}

func (s *productService) UpdateProduct(product *domain.Product) error {
	return s.repo.Update(product)
}

func (s *productService) DeleteProduct(id uint) error {
	return s.repo.Delete(id)
}
