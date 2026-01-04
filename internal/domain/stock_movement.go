package domain

import (
	"time"
)

// MovementType represents the type of stock movement
type MovementType string

const (
	MovementTypeIn       MovementType = "IN"
	MovementTypeOut      MovementType = "OUT"
	MovementTypeTransfer MovementType = "TRANSFER"
	MovementTypeAdjust   MovementType = "ADJUST"
)

// StockMovement represents a log of inventory movements
type StockMovement struct {
	ID                  uint         `gorm:"primaryKey" json:"id"`
	ProductID           uint         `gorm:"not null" json:"product_id"`
	SourceWarehouseID   *uint        `json:"source_warehouse_id,omitempty"`
	DestWarehouseID     *uint        `json:"dest_warehouse_id,omitempty"`
	Quantity            int          `gorm:"not null" json:"quantity"`
	MovementType        MovementType `gorm:"type:varchar(20);not null" json:"movement_type"`
	Notes               string       `json:"notes"`
	Product             Product      `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	SourceWarehouse     *Warehouse   `gorm:"foreignKey:SourceWarehouseID" json:"source_warehouse,omitempty"`
	DestinationWarehouse *Warehouse  `gorm:"foreignKey:DestWarehouseID" json:"destination_warehouse,omitempty"`
	CreatedAt           time.Time    `json:"created_at"`
}
