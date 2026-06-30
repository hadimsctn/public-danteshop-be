package services

import (
	"danteshop-be/component/models"
	"danteshop-be/component/repositories"
	"gorm.io/gorm"
)

type AddressService interface {
	GetAllAddresses(db *gorm.DB) ([]models.Address, error)
}

type addressService struct {
	repo repositories.AddressRepository
}

func NewAddressService(repo repositories.AddressRepository) AddressService {
	return &addressService{repo: repo}
}

func (s *addressService) GetAllAddresses(db *gorm.DB) ([]models.Address, error) {
	return s.repo.GetAll(db)
}


