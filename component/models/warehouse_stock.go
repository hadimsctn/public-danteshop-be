package models

import "time"

// WarehouseStock tracks inventory quantities per product at different warehouses
type WarehouseStock struct {
	WarehouseID string     `gorm:"primaryKey;type:varchar(50);column:warehouse_id" json:"warehouseId"`
	Warehouse   *Warehouse `gorm:"foreignKey:WarehouseID;constraint:OnDelete:CASCADE" json:"warehouse,omitempty"`
	ProductID   string     `gorm:"primaryKey;type:varchar(50);column:product_id" json:"productId"`
	Product     *Product   `gorm:"foreignKey:ProductID;constraint:OnDelete:CASCADE" json:"product,omitempty"`
	Quantity    int        `gorm:"default:0" json:"quantity"`
	CreatedAt   time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt   time.Time  `gorm:"default:CURRENT_TIMESTAMP" json:"updatedAt"`
}


