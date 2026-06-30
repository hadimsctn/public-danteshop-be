package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type RoleRepository interface {
	GetByID(db *gorm.DB, id string) (*models.Role, error)
	GetByName(db *gorm.DB, name string) (*models.Role, error)
	GetAll(db *gorm.DB) ([]models.Role, error)
	Create(db *gorm.DB, role *models.Role) error
	Update(db *gorm.DB, role *models.Role) error
	Delete(db *gorm.DB, id string) error
}

type roleRepository struct{}

func NewRoleRepository() RoleRepository {
	return &roleRepository{}
}

func (r *roleRepository) GetByID(db *gorm.DB, id string) (*models.Role, error) {
	var role models.Role
	if err := db.First(&role, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetByName(db *gorm.DB, name string) (*models.Role, error) {
	var role models.Role
	if err := db.First(&role, "name = ?", name).Error; err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *roleRepository) GetAll(db *gorm.DB) ([]models.Role, error) {
	var roles []models.Role
	if err := db.Find(&roles).Error; err != nil {
		return nil, err
	}
	return roles, nil
}

func (r *roleRepository) Create(db *gorm.DB, role *models.Role) error {
	return db.Create(role).Error
}

func (r *roleRepository) Update(db *gorm.DB, role *models.Role) error {
	return db.Save(role).Error
}

func (r *roleRepository) Delete(db *gorm.DB, id string) error {
	return db.Delete(&models.Role{}, "id = ?", id).Error
}
