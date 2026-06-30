package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type CategoryRepository interface {
	GetAll(db *gorm.DB) ([]models.Category, error)
	GetByID(db *gorm.DB, id string) (*models.Category, error)
	GetByName(db *gorm.DB, name string) (*models.Category, error)
	Create(db *gorm.DB, category *models.Category) error
}

type categoryRepository struct{}

func NewCategoryRepository() CategoryRepository {
	return &categoryRepository{}
}

func (r *categoryRepository) GetAll(db *gorm.DB) ([]models.Category, error) {
	var categories []models.Category
	if err := db.Find(&categories).Error; err != nil {
		return nil, err
	}
	return categories, nil
}

func (r *categoryRepository) GetByID(db *gorm.DB, id string) (*models.Category, error) {
	var category models.Category
	if err := db.First(&category, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) GetByName(db *gorm.DB, name string) (*models.Category, error) {
	var category models.Category
	if err := db.First(&category, "LOWER(name) = LOWER(?)", name).Error; err != nil {
		return nil, err
	}
	return &category, nil
}

func (r *categoryRepository) Create(db *gorm.DB, category *models.Category) error {
	return db.Create(category).Error
}


