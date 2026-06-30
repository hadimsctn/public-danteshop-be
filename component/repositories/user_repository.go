package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type UserRepository interface {
	GetByID(db *gorm.DB, id string) (*models.User, error)
	Create(db *gorm.DB, user *models.User) error
	Update(db *gorm.DB, user *models.User, updates map[string]interface{}) error
}

type userRepository struct{}

func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) GetByID(db *gorm.DB, id string) (*models.User, error) {
	var user models.User
	if err := db.Preload("Address").First(&user, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) Create(db *gorm.DB, user *models.User) error {
	return db.Create(user).Error
}

func (r *userRepository) Update(db *gorm.DB, user *models.User, updates map[string]interface{}) error {
	return db.Model(user).Updates(updates).Error
}


