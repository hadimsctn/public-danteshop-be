package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type WarehouseStockRepository interface {
	GetByWarehouseAndProduct(db *gorm.DB, warehouseID, productID string) (*models.WarehouseStock, error)
	GetByWarehouseID(db *gorm.DB, warehouseID string) ([]models.WarehouseStock, error)
	GetByProductID(db *gorm.DB, productID string) ([]models.WarehouseStock, error)
	Create(db *gorm.DB, stock *models.WarehouseStock) error
	Update(db *gorm.DB, stock *models.WarehouseStock) error
	Delete(db *gorm.DB, warehouseID, productID string) error
}

type warehouseStockRepository struct{}

func NewWarehouseStockRepository() WarehouseStockRepository {
	return &warehouseStockRepository{}
}

func (r *warehouseStockRepository) GetByWarehouseAndProduct(db *gorm.DB, warehouseID, productID string) (*models.WarehouseStock, error) {
	var stock models.WarehouseStock
	if err := db.First(&stock, "warehouse_id = ? AND product_id = ?", warehouseID, productID).Error; err != nil {
		return nil, err
	}
	return &stock, nil
}

func (r *warehouseStockRepository) GetByWarehouseID(db *gorm.DB, warehouseID string) ([]models.WarehouseStock, error) {
	var stocks []models.WarehouseStock
	if err := db.Find(&stocks, "warehouse_id = ?", warehouseID).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *warehouseStockRepository) GetByProductID(db *gorm.DB, productID string) ([]models.WarehouseStock, error) {
	var stocks []models.WarehouseStock
	if err := db.Find(&stocks, "product_id = ?", productID).Error; err != nil {
		return nil, err
	}
	return stocks, nil
}

func (r *warehouseStockRepository) Create(db *gorm.DB, stock *models.WarehouseStock) error {
	return db.Create(stock).Error
}

func (r *warehouseStockRepository) Update(db *gorm.DB, stock *models.WarehouseStock) error {
	return db.Save(stock).Error
}

func (r *warehouseStockRepository) Delete(db *gorm.DB, warehouseID, productID string) error {
	return db.Delete(&models.WarehouseStock{}, "warehouse_id = ? AND product_id = ?", warehouseID, productID).Error
}
