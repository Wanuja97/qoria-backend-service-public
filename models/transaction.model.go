package models

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Transaction represents the main business entity
type Transaction struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	TransactionID   string    `json:"transaction_id" gorm:"uniqueIndex;not null"`
	TransactionDate time.Time `json:"transaction_date" gorm:"not null;index"`
	UserID          string    `json:"user_id" gorm:"index"`
	Country         string    `json:"country" gorm:"not null;index"`
	Region          string    `json:"region" gorm:"index"`
	ProductID       string    `json:"product_id" gorm:"index"`
	ProductName     string    `json:"product_name" gorm:"not null;index"`
	Category        string    `json:"category" gorm:"index"`
	Price           float64   `json:"price" gorm:"not null"`
	Quantity        int       `json:"quantity" gorm:"not null;default:1"`
	TotalPrice      float64   `json:"total_price" gorm:"not null;index"`
	StockQuantity   int       `json:"stock_quantity" gorm:"default:0"`
	AddedDate       time.Time `json:"added_date" gorm:"default:CURRENT_DATE"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// TableName overrides the table name
func (Transaction) TableName() string {
	return "transactions"
}

// BeforeCreate GORM hook
func (t *Transaction) BeforeCreate(tx *gorm.DB) error {
	if t.TransactionID == "" {
		// Generate transaction ID if not provided
		t.TransactionID = generateTransactionID()
	}

	// Auto-calculate total price
	t.TotalPrice = t.Price * float64(t.Quantity)

	return nil
}

// BeforeUpdate GORM hook
func (t *Transaction) BeforeUpdate(tx *gorm.DB) error {
	// Recalculate total price on update
	t.TotalPrice = t.Price * float64(t.Quantity)
	return nil
}

func generateTransactionID() string {
	// Simple transaction ID generation
	return fmt.Sprintf("TXN_%d", time.Now().UnixNano())
}
