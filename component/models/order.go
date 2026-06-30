package models

import "time"

// OrderStatus represents the states of a purchase order
type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusFailed    OrderStatus = "failed"
)

// ShippingMethod represents the shipping payment methods
type ShippingMethod string

const (
	ShippingMethodBankTransfer ShippingMethod = "bank_transfer"
	ShippingMethodCOD          ShippingMethod = "cod"
)

// Order represents purchase transactions
type Order struct {
	ID              string         `gorm:"primaryKey;type:varchar(50)" json:"id"`
	Time            time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"time"`
	UserID          *string        `gorm:"type:varchar(50);column:user_id" json:"userId"`
	User            *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ProductID       string         `gorm:"type:text;column:product_id" json:"productId"` // Comma-separated or raw representation
	Total           float64        `gorm:"type:decimal(12,2);default:0.00" json:"total"`
	Status          OrderStatus    `gorm:"type:varchar(50);default:'pending'" json:"status"`
	TrackingCode    string         `gorm:"type:varchar(100);column:tracking_code" json:"trackingCode"`
	ShippingMethod  ShippingMethod `gorm:"type:varchar(100);column:shipping_method" json:"shippingMethod"`
	ShippingAddress string         `gorm:"type:text;column:shipping_address" json:"shippingAddress"`
	CreatedAt       time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt       time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"updatedAt"`
}


