package services

import (
	"danteshop-be/component/dto"
	"danteshop-be/component/models"
	"danteshop-be/component/repositories"

	"gorm.io/gorm"
)

type CategoryService interface {
	GetCategoryTree(db *gorm.DB) ([]dto.CategoryResponse, error)
	CreateCategory(db *gorm.DB, category *models.Category) error
}

type categoryService struct {
	repo repositories.CategoryRepository
}

func NewCategoryService(repo repositories.CategoryRepository) CategoryService {
	return &categoryService{repo: repo}
}

func (s *categoryService) GetCategoryTree(db *gorm.DB) ([]dto.CategoryResponse, error) {
	categories, err := s.repo.GetAll(db)
	if err != nil {
		return nil, err
	}

	var topCategories []dto.CategoryResponse
	subcategoriesMap := make(map[string][]dto.CategoryResponse)

	for _, cat := range categories {
		resp := dto.CategoryResponse{
			ID:            cat.ID,
			Name:          cat.Name,
			Level:         "",
			ParentID:      cat.ParentID,
			Subcategories: []dto.CategoryResponse{},
		}

		if cat.ParentID == nil || *cat.ParentID == "" {
			topCategories = append(topCategories, resp)
		} else {
			parentKey := *cat.ParentID
			subcategoriesMap[parentKey] = append(subcategoriesMap[parentKey], resp)
		}
	}

	for i := range topCategories {
		parentKey := topCategories[i].ID
		if subs, exists := subcategoriesMap[parentKey]; exists {
			topCategories[i].Subcategories = subs
		}
	}

	return topCategories, nil
}

func (s *categoryService) CreateCategory(db *gorm.DB, category *models.Category) error {
	if category.ID == "" || category.Name == "" {
		return gorm.ErrInvalidData
	}

	// Check if already exists
	if _, err := s.repo.GetByID(db, category.ID); err == nil {
		return gorm.ErrDuplicatedKey
	}

	return s.repo.Create(db, category)
}


