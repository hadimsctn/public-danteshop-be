package services

import (
	"danteshop-be/component/models"
	"danteshop-be/component/repositories"
	"gorm.io/gorm"
)

type ProductService interface {
	GetProducts(db *gorm.DB, page, limit int, search string, categoryIDs []string, sortBy string) ([]models.Product, int64, int, error)
	GetProductByID(db *gorm.DB, id string) (*models.Product, error)
	CreateProduct(db *gorm.DB, product *models.Product) error
	UpdateProduct(db *gorm.DB, id string, updates map[string]interface{}) (*models.Product, error)
	DeleteProduct(db *gorm.DB, id string) error
}

type productService struct {
	repo repositories.ProductRepository
}

func NewProductService(repo repositories.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) GetProducts(db *gorm.DB, page, limit int, search string, categoryIDs []string, sortBy string) ([]models.Product, int64, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	offset := (page - 1) * limit

	products, totalItems, err := s.repo.GetProducts(db, offset, limit, search, categoryIDs, sortBy)
	if err != nil {
		return nil, 0, 0, err
	}

	totalPages := int(totalItems) / limit
	if int(totalItems)%limit != 0 || totalPages == 0 {
		totalPages++
	}

	return products, totalItems, totalPages, nil
}

func (s *productService) GetProductByID(db *gorm.DB, id string) (*models.Product, error) {
	return s.repo.GetByID(db, id)
}

func (s *productService) CreateProduct(db *gorm.DB, product *models.Product) error {
	// Add business validation
	if product.ID == "" || product.Name == "" {
		return gorm.ErrInvalidData
	}
	return s.repo.Create(db, product)
}

func (s *productService) UpdateProduct(db *gorm.DB, id string, updates map[string]interface{}) (*models.Product, error) {
	product, err := s.repo.GetByID(db, id)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Update(db, product, updates); err != nil {
		return nil, err
	}

	// Reload updated product
	return s.repo.GetByID(db, id)
}

func (s *productService) DeleteProduct(db *gorm.DB, id string) error {
	_, err := s.repo.GetByID(db, id)
	if err != nil {
		return err
	}
	return s.repo.Delete(db, id)
}


