package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type WarehouseRepository interface {
	GetByID(db *gorm.DB, id string) (*models.Warehouse, error)
	GetAll(db *gorm.DB) ([]models.Warehouse, error)
	Create(db *gorm.DB, warehouse *models.Warehouse) error
	Update(db *gorm.DB, warehouse *models.Warehouse) error
	Delete(db *gorm.DB, id string) error
}

type warehouseRepository struct{}

func NewWarehouseRepository() WarehouseRepository {
	return &warehouseRepository{}
}

func (r *warehouseRepository) GetByID(db *gorm.DB, id string) (*models.Warehouse, error) {
	var warehouse models.Warehouse
	if err := db.First(&warehouse, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &warehouse, nil
}

func (r *warehouseRepository) GetAll(db *gorm.DB) ([]models.Warehouse, error) {
	var warehouses []models.Warehouse
	if err := db.Find(&warehouses).Error; err != nil {
		return nil, err
	}
	return warehouses, nil
}

func (r *warehouseRepository) Create(db *gorm.DB, warehouse *models.Warehouse) error {
	return db.Create(warehouse).Error
}

func (r *warehouseRepository) Update(db *gorm.DB, warehouse *models.Warehouse) error {
	return db.Save(warehouse).Error
}

func (r *warehouseRepository) Delete(db *gorm.DB, id string) error {
	return db.Delete(&models.Warehouse{}, "id = ?", id).Error
}
