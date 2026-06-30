package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type AddressRepository interface {
	GetAll(db *gorm.DB) ([]models.Address, error)
	GetByID(db *gorm.DB, id string) (*models.Address, error)
}

type addressRepository struct{}

func NewAddressRepository() AddressRepository {
	return &addressRepository{}
}

func (r *addressRepository) GetAll(db *gorm.DB) ([]models.Address, error) {
	var addresses []models.Address
	if err := db.Find(&addresses).Error; err != nil {
		return nil, err
	}
	return addresses, nil
}

func (r *addressRepository) GetByID(db *gorm.DB, id string) (*models.Address, error) {
	var address models.Address
	if err := db.First(&address, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &address, nil
}


