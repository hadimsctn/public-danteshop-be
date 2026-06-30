package models

import "time"

// DiscountStatus represents the state of a promo code
type DiscountStatus string

const (
	DiscountStatusActive   DiscountStatus = "active"
	DiscountStatusInactive DiscountStatus = "inactive"
)

// Discount represents promotional coupon codes
type Discount struct {
	ID         string         `gorm:"primaryKey;type:varchar(50)" json:"id"` // The promo code itself
	Name       string         `gorm:"type:varchar(255)" json:"name"`
	CategoryID *string        `gorm:"type:varchar(50);column:category_id" json:"categoryId"`
	ProductID  *string        `gorm:"type:varchar(50);column:product_id" json:"productId"`
	Min        float64        `gorm:"type:decimal(12,2);default:0.00" json:"min"`
	Limit      int            `gorm:"default:0" json:"limit"`
	Value      float64        `gorm:"type:decimal(12,2);default:0.00" json:"value"`
	Status     DiscountStatus `gorm:"type:varchar(20);default:'active'" json:"status"`
	Count      int            `gorm:"default:0" json:"count"`
	CreatedAt  time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt  time.Time      `gorm:"default:CURRENT_TIMESTAMP" json:"updatedAt"`
}


