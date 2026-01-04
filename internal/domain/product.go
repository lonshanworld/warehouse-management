package domain

import (
	"time"
)

// Product represents an item that can be stored in warehouses
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	SKU         string    `gorm:"uniqueIndex;not null" json:"sku"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	UnitPrice   float64   `gorm:"type:decimal(10,2)" json:"unit_price"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
