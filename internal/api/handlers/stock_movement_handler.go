package handlers

import (
	"errors"
	"strconv"
	"warehouse-management/internal/api/response"
	"warehouse-management/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// StockMovementHandler handles stock movement-related requests
type StockMovementHandler struct {
	service service.StockMovementService
}

// NewStockMovementHandler creates a new stock movement handler
func NewStockMovementHandler(service service.StockMovementService) *StockMovementHandler {
	return &StockMovementHandler{service: service}
}

// GetMovement godoc
// @Summary Get a stock movement by ID
// @Description Retrieve a stock movement log by its ID
// @Tags movements
// @Produce json
// @Param id path int true "Movement ID"
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 404 {object} response.JSON
// @Router /movements/{id} [get]
func (h *StockMovementHandler) GetMovement(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid movement ID"))
		return
	}

	movement, err := h.service.GetMovement(uint(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.NotFound(c, errors.New("movement not found"))
		} else {
			response.InternalError(c, err)
		}
		return
	}

	response.Success(c, movement, "Movement retrieved successfully")
}

// ListMovements godoc
// @Summary List all stock movements
// @Description Get a paginated list of all stock movements
// @Tags movements
// @Produce json
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /movements [get]
func (h *StockMovementHandler) ListMovements(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	movements, err := h.service.ListMovements(limit, offset)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, movements, "Movements retrieved successfully")
}

// ListMovementsByProduct godoc
// @Summary List movements by product
// @Description Get a paginated list of stock movements for a specific product
// @Tags movements
// @Produce json
// @Param id path int true "Product ID"
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /movements/product/{id} [get]
func (h *StockMovementHandler) ListMovementsByProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid product ID"))
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	movements, err := h.service.ListMovementsByProduct(uint(id), limit, offset)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, movements, "Movements retrieved successfully")
}

// ListMovementsByWarehouse godoc
// @Summary List movements by warehouse
// @Description Get a paginated list of stock movements for a specific warehouse
// @Tags movements
// @Produce json
// @Param id path int true "Warehouse ID"
// @Param limit query int false "Limit" default(20)
// @Param offset query int false "Offset" default(0)
// @Success 200 {object} response.JSON
// @Failure 400 {object} response.JSON
// @Failure 500 {object} response.JSON
// @Router /movements/warehouse/{id} [get]
func (h *StockMovementHandler) ListMovementsByWarehouse(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, errors.New("invalid warehouse ID"))
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	movements, err := h.service.ListMovementsByWarehouse(uint(id), limit, offset)
	if err != nil {
		response.InternalError(c, err)
		return
	}

	response.Success(c, movements, "Movements retrieved successfully")
}
