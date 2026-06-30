package models

import "time"

// TransferType represents bank transaction direction
type TransferType string

const (
	TransferTypeIn  TransferType = "in"
	TransferTypeOut TransferType = "out"
)

// Transaction represents financial movements logged from SePay
type Transaction struct {
	ID          string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	Time        time.Time `json:"time"`
	Account     string    `gorm:"type:varchar(100)" json:"account"`
	Value       float64   `gorm:"type:decimal(12,2)" json:"value"`
	Balance     float64   `gorm:"type:decimal(12,2)" json:"balance"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"createdAt"`
}


