package models

import (
	"time"
	"gorm.io/gorm"
)

type User struct {
	ID           uint   `gorm:"primaryKey"`
	Username     string `gorm:"unique;not null"`
	PasswordHash string `gorm:"not null"`
	Role         string `gorm:"not null"` // 'manager' or 'staff'
}

type Category struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"unique;not null"`
	Description string
	Items       []Item `gorm:"foreignKey:CategoryID"`
}

type Item struct {
	ID                uint           `gorm:"primaryKey"`
	Name              string         `gorm:"not null"`
	CategoryID        uint           `gorm:"not null"`
	Quantity          int            `gorm:"not null;default:0"`
	LowStockThreshold int            `gorm:"not null;default:10"`
	IsLowStock        bool           `gorm:"not null;default:false"`
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         gorm.DeletedAt `gorm:"index"`
}

type AuditLog struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null"`
	ItemID    uint      `gorm:"not null"`
	Action    string    `gorm:"not null"` // e.g., "update_quantity", "create_item"
	Timestamp time.Time `gorm:"autoCreateTime"`
}
