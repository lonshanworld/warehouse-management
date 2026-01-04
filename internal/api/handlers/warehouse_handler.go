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

// WarehouseHandler handles warehouse-related requests
type WarehouseHandler struct {
	service service.WarehouseService
}

// NewWarehouseHandler creates a new warehouse handler
func NewWarehouseHandler(service service.WarehouseService) *WarehouseHandler {
	return &WarehouseHandler{service: service}
}

// CreateWarehouse godoc
// @Summary Create a new warehouse
// @Description Create a new warehouse in the system
// @Tags warehouses
// @Accept json
// @Produce json
// @Param warehouse body domain.Warehouse true "Warehouse data"
// @Success 201 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /warehouses [post]
func (h *WarehouseHandler) CreateWarehouse(c *gin.Context) {
	var warehouse domain.Warehouse
	if err := c.ShouldBindJSON(&warehouse); err != nil {
		response.BadRequest(c, err)
		return
	}

	if err := h.service.CreateWarehouse(&warehouse); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Created(c, warehouse, "Warehouse created successfully")
}

// GetWarehouse godoc
// @Summary Get a warehouse by ID
// @Description Retrieve a warehouse by its ID
// @Tags warehouses
// @Produce json
// @Param id path int true "Warehouse ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 404 {object} response.JSON
// @Router /warehouses/{id} [get]
func (h *WarehouseHandler) GetWarehouse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid warehouse ID"))
		return
	}

	warehouse, err := h.service.GetWarehouse(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, errors.New("warehouse not found"))
		} else {
			response.InternalError(c, err)
		}
		return
	}

	response.Success(c, warehouse, "Warehouse retrieved successfully")
}

// ListWarehouses godoc
// @Summary List all warehouses
// @Description Get a paginated list of warehouses
// @Tags warehouses
// @Produce json
// @Param limit query int false "Limit" default(10)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /warehouses [get]
func (h *WarehouseHandler) ListWarehouses(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	warehouses, err := h.service.ListWarehouses(limit, offset)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, warehouses, "Warehouses retrieved successfully")
}

// UpdateWarehouse godoc
// @Summary Update a warehouse
// @Description Update an existing warehouse
// @Tags warehouses
// @Accept json
// @Produce json
// @Param id path int true "Warehouse ID"
// @Param warehouse body domain.Warehouse true "Warehouse data"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /warehouses/{id} [put]
func (h *WarehouseHandler) UpdateWarehouse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid warehouse ID"))
		return
	}

	var warehouse domain.Warehouse
	if err := c.ShouldBindJSON(&warehouse); err != nil {
		response.BadRequest(c, err)
		return
	}

	warehouse.ID = uint(id)
	if err := h.service.UpdateWarehouse(&warehouse); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, warehouse, "Warehouse updated successfully")
}

// DeleteWarehouse godoc
// @Summary Delete a warehouse
// @Description Delete a warehouse by ID
// @Tags warehouses
// @Produce json
// @Param id path int true "Warehouse ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /warehouses/{id} [delete]
func (h *WarehouseHandler) DeleteWarehouse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid warehouse ID"))
		return
	}

	if err := h.service.DeleteWarehouse(uint(id)); err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, nil, "Warehouse deleted successfully")
}
