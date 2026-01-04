package domain

import (
	"time"
)

// Warehouse represents a physical storage location
type Warehouse struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Code        string    `gorm:"uniqueIndex;not null" json:"code"`
	Name        string    `gorm:"not null" json:"name"`
	Location    string    `json:"location"`
	MaxCapacity int       `gorm:"not null" json:"max_capacity"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
