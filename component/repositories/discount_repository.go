package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type DiscountRepository interface {
	GetAll(db *gorm.DB) ([]models.Discount, error)
	GetByID(db *gorm.DB, id string) (*models.Discount, error)
	Create(db *gorm.DB, discount *models.Discount) error
	Update(db *gorm.DB, discount *models.Discount, updates map[string]interface{}) error
	Delete(db *gorm.DB, id string) error
	IncrementCount(db *gorm.DB, id string) error
}

type discountRepository struct{}

func NewDiscountRepository() DiscountRepository {
	return &discountRepository{}
}

func (r *discountRepository) GetAll(db *gorm.DB) ([]models.Discount, error) {
	var discounts []models.Discount
	if err := db.Order("created_at DESC").Find(&discounts).Error; err != nil {
		return nil, err
	}
	return discounts, nil
}

func (r *discountRepository) GetByID(db *gorm.DB, id string) (*models.Discount, error) {
	var discount models.Discount
	if err := db.First(&discount, "LOWER(id) = LOWER(?)", id).Error; err != nil {
		return nil, err
	}
	return &discount, nil
}

func (r *discountRepository) Create(db *gorm.DB, discount *models.Discount) error {
	return db.Create(discount).Error
}

func (r *discountRepository) Update(db *gorm.DB, discount *models.Discount, updates map[string]interface{}) error {
	return db.Model(discount).Updates(updates).Error
}

func (r *discountRepository) Delete(db *gorm.DB, id string) error {
	return db.Delete(&models.Discount{}, "LOWER(id) = LOWER(?)", id).Error
}

func (r *discountRepository) IncrementCount(db *gorm.DB, id string) error {
	return db.Model(&models.Discount{}).Where("LOWER(id) = LOWER(?)", id).UpdateColumns(map[string]interface{}{
		"count": gorm.Expr("count + 1"),
	}).Error
}


