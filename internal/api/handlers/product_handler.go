package handlers

import (
	"errors"
	"strconv"
	"warehouse-management/internal/api/response"
	"warehouse-management/internal/domain"
	"warehouse-management/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ProductHandler handles product-related requests
type ProductHandler struct {
	service service.ProductService
}

// NewProductHandler creates a new product handler
func NewProductHandler(service service.ProductService) *ProductHandler {
	return &ProductHandler{service: service}
}

// CreateProduct godoc
// @Summary Create a new product
// @Description Create a new product in the system
// @Tags products
// @Accept json
// @Produce json
// @Param product body domain.Product true "Product data"
// @Success 201 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product domain.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := h.service.CreateProduct(&product); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Created(c, product, "Product created successfully")
}

// GetProduct godoc
// @Summary Get a product by ID
// @Description Retrieve a product by its ID
// @Tags products
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 404 {object} response.JSON
// @Router /products/{id} [get]
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid product ID"))
		return
	}

	product, err := h.service.GetProduct(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, errors.New("product not found"))
		} else {
			response.InternalError(c, err)
		}
		return
	}

	response.Success(c, product, "Product retrieved successfully")
}

// ListProducts godoc
// @Summary List all products
// @Description Get a paginated list of products
// @Tags products
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /products [get]
func (h *ProductHandler) ListProducts(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	products, err := h.service.ListProducts(limit, offset)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, products, "Products retrieved successfully")
}

// UpdateProduct godoc
// @Summary Update a product
// @Description Update an existing product
// @Tags products
// @Accept json
// @Produce json
// @Param id path int true "Product ID"
// @Param product body domain.Product true "Product data"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid product ID"))
		return
	}

	var product domain.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.BadRequest(c, err)
		return
	}

	product.ID = uint(id)
	if err := h.service.UpdateProduct(&product); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, product, "Product updated successfully")
}

// DeleteProduct godoc
// @Summary Delete a product
// @Description Delete a product by ID
// @Tags products
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid product ID"))
		return
	}

	if err := h.service.DeleteProduct(uint(id)); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, nil, "Product deleted successfully")
}
