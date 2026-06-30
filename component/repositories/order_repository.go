package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type OrderRepository interface {
	GetByID(db *gorm.DB, id string) (*models.Order, error)
	Create(db *gorm.DB, order *models.Order) error
	Update(db *gorm.DB, order *models.Order) error
}

type orderRepository struct{}

func NewOrderRepository() OrderRepository {
	return &orderRepository{}
}

func (r *orderRepository) GetByID(db *gorm.DB, id string) (*models.Order, error) {
	var order models.Order
	if err := db.First(&order, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *orderRepository) Create(db *gorm.DB, order *models.Order) error {
	return db.Create(order).Error
}

func (r *orderRepository) Update(db *gorm.DB, order *models.Order) error {
	return db.Save(order).Error
}


