package domain

import (
	"time"
)

// StockItem represents inventory of a product in a specific warehouse
// Uses composite primary key (product_id, warehouse_id)
type StockItem struct {
	ProductID   uint      `gorm:"primaryKey" json:"product_id"`
	WarehouseID uint      `gorm:"primaryKey" json:"warehouse_id"`
	Quantity    int       `gorm:"not null;default:0" json:"quantity"`
	Product     Product   `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"product,omitempty"`
	Warehouse   Warehouse `gorm:"foreignKey:WarehouseID;constraint:OnDelete:CASCADE" json:"warehouse,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TableName specifies the table name for StockItem
func (StockItem) TableName() string {
	return "stock_items"
}
