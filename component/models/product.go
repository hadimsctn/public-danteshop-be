package models

import "time"

// Product represents card listings in inventory
type Product struct {
	ID         string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	Name       string    `gorm:"type:varchar(255);not null" json:"name"`
	Image      string    `gorm:"type:text" json:"image"`
	Quantity   int       `gorm:"default:0" json:"quantity"`
	Price      float64   `gorm:"type:decimal(12,2);default:0.00" json:"price"`
	PosID      string    `gorm:"type:varchar(100);column:pos_id" json:"posId"`
	CategoryID *string   `gorm:"type:varchar(50);column:category_id" json:"categoryId"`
	Category   *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	ShopeeID   string    `gorm:"type:varchar(100);column:shopee_id" json:"shopeeId"`
	Type       string    `gorm:"type:varchar(50)" json:"type"`
	Note       string    `gorm:"type:text" json:"note"`
	Language   string    `gorm:"type:varchar(50)" json:"language"`
	Code       string    `gorm:"type:varchar(100)" json:"code"`
	Foil       string    `gorm:"type:varchar(100)" json:"foil"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updatedAt"`
}


