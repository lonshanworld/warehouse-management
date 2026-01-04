package handlers

import (
	"errors"
	"strconv"
	"warehouse-management/internal/api/response"
	"warehouse-management/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// InventoryHandler handles inventory-related requests
type InventoryHandler struct {
	service service.InventoryService
}

// NewInventoryHandler creates a new inventory handler
func NewInventoryHandler(service service.InventoryService) *InventoryHandler {
	return &InventoryHandler{service: service}
}

// AddStockRequest represents a request to add stock
type AddStockRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,gt=0"`
	Notes       string `json:"notes"`
}

// RemoveStockRequest represents a request to remove stock
type RemoveStockRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,gt=0"`
	Notes       string `json:"notes"`
}

// AdjustStockRequest represents a request to adjust stock
type AdjustStockRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	NewQuantity int    `json:"new_quantity" binding:"required,gte=0"`
	Notes       string `json:"notes"`
}

// AddStock godoc
// @Summary Add stock to a warehouse
// @Description Add inventory to a specific product in a warehouse
// @Tags inventory
// @Accept json
// @Produce json
// @Param request body AddStockRequest true "Add stock request"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /inventory/add [post]
func (h *InventoryHandler) AddStock(c *gin.Context) {
	var req AddStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := h.service.AddStock(req.ProductID, req.WarehouseID, req.Quantity, req.Notes); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, nil, "Stock added successfully")
}

// RemoveStock godoc
// @Summary Remove stock from a warehouse
// @Description Remove inventory from a specific product in a warehouse
// @Tags inventory
// @Accept json
// @Produce json
// @Param request body RemoveStockRequest true "Remove stock request"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /inventory/remove [post]
func (h *InventoryHandler) RemoveStock(c *gin.Context) {
	var req RemoveStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := h.service.RemoveStock(req.ProductID, req.WarehouseID, req.Quantity, req.Notes); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, nil, "Stock removed successfully")
}

// AdjustStock godoc
// @Summary Adjust stock quantity
// @Description Set stock to a specific quantity for a product in a warehouse
// @Tags inventory
// @Accept json
// @Produce json
// @Param request body AdjustStockRequest true "Adjust stock request"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /inventory/adjust [post]
func (h *InventoryHandler) AdjustStock(c *gin.Context) {
	var req AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := h.service.AdjustStock(req.ProductID, req.WarehouseID, req.NewQuantity, req.Notes); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, nil, "Stock adjusted successfully")
}

// TransferStock godoc
// @Summary Transfer stock between warehouses
// @Description Transfer inventory from one warehouse to another with transaction safety
// @Tags inventory
// @Accept json
// @Produce json
// @Param request body service.TransferStockRequest true "Transfer stock request"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /inventory/transfer [post]
func (h *InventoryHandler) TransferStock(c *gin.Context) {
	var req service.TransferStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := h.service.TransferStock(req); err != nil {
		response.BadRequest(c, err)
		return
	}

	response.Success(c, nil, "Stock transferred successfully")
}

// GetStockByWarehouse godoc
// @Summary Get stock by warehouse
// @Description Retrieve all stock items in a specific warehouse
// @Tags inventory
// @Produce json
// @Param id path int true "Warehouse ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /inventory/warehouse/{id} [get]
func (h *InventoryHandler) GetStockByWarehouse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid warehouse ID"))
		return
	}

	stockItems, err := h.service.GetStockByWarehouse(uint(id))
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, stockItems, "Stock retrieved successfully")
}

// GetStockByProduct godoc
// @Summary Get stock by product
// @Description Retrieve all stock items for a specific product
// @Tags inventory
// @Produce json
// @Param id path int true "Product ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /inventory/product/id/{id} [get]
func (h *InventoryHandler) GetStockByProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid product ID"))
		return
	}

	stockItems, err := h.service.GetStockByProduct(uint(id))
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, stockItems, "Stock retrieved successfully")
}

// GetStockItem godoc
// @Summary Get a specific stock item
// @Description Retrieve stock for a specific product in a specific warehouse
// @Tags inventory
// @Produce json
// @Param product_id path int true "Product ID"
// @Param warehouse_id path int true "Warehouse ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 404 {object} response.JSON
// @Router /inventory/product/{product_id}/warehouse/{warehouse_id} [get]
func (h *InventoryHandler) GetStockItem(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid product ID"))
		return
	}

	warehouseID, err := strconv.ParseUint(c.Param("warehouse_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid warehouse ID"))
		return
	}

	stockItem, err := h.service.GetStockItem(uint(productID), uint(warehouseID))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, errors.New("stock item not found"))
		} else {
			response.InternalError(c, err)
		}
		return
	}

	response.Success(c, stockItem, "Stock item retrieved successfully")
}
