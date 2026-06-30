package repositories

import (
	"danteshop-be/component/models"
	"strings"

	"gorm.io/gorm"
)

type ProductRepository interface {
	GetProducts(db *gorm.DB, offset, limit int, search string, categoryIDs []string, sortBy string) ([]models.Product, int64, error)
	GetByID(db *gorm.DB, id string) (*models.Product, error)
	Create(db *gorm.DB, product *models.Product) error
	Update(db *gorm.DB, product *models.Product, updates map[string]interface{}) error
	Delete(db *gorm.DB, id string) error
}

type productRepository struct{}

func NewProductRepository() ProductRepository {
	return &productRepository{}
}

func (r *productRepository) GetProducts(db *gorm.DB, offset, limit int, search string, categoryIDs []string, sortBy string) ([]models.Product, int64, error) {
	query := db.Model(&models.Product{})

	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("LOWER(name) LIKE LOWER(?) OR LOWER(id) LIKE LOWER(?) OR LOWER(pos_id) LIKE LOWER(?)", searchPattern, searchPattern, searchPattern)
	}

	if len(categoryIDs) > 0 {
		var expandedIDs []string
		for _, catID := range categoryIDs {
			resolvedID := catID
			normalized := strings.ToLower(strings.TrimSpace(catID))
			if normalized == "2" || normalized == "yugioh" || normalized == "yu-gi-oh" || normalized == "the-bai-yugioh" {
				resolvedID = "2"
			} else if normalized == "14" || normalized == "phu-kien" || normalized == "phu-kien-dung-bai" {
				resolvedID = "14"
			}

			var ids []string
			if err := db.Model(&models.Category{}).
				Where("id = ? OR parent_id = ?", resolvedID, resolvedID).
				Pluck("id", &ids).Error; err == nil && len(ids) > 0 {
				expandedIDs = append(expandedIDs, ids...)
			} else {
				expandedIDs = append(expandedIDs, resolvedID)
			}
		}

		uniqueIDs := make(map[string]bool)
		var finalIDs []string
		for _, id := range expandedIDs {
			if !uniqueIDs[id] {
				uniqueIDs[id] = true
				finalIDs = append(finalIDs, id)
			}
		}

		query = query.Where("category_id IN ?", finalIDs)
	}

	var totalItems int64
	if err := query.Count(&totalItems).Error; err != nil {
		return nil, 0, err
	}

	switch sortBy {
	case "price":
		query = query.Order("price ASC")
	case "price-desc":
		query = query.Order("price DESC")
	case "name":
		query = query.Order("name ASC")
	default:
		query = query.Order("created_at DESC")
	}

	var products []models.Product
	if err := query.Preload("Category").Offset(offset).Limit(limit).Find(&products).Error; err != nil {
		return nil, 0, err
	}

	return products, totalItems, nil
}

func (r *productRepository) GetByID(db *gorm.DB, id string) (*models.Product, error) {
	var product models.Product
	if err := db.Preload("Category").First(&product, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &product, nil
}

func (r *productRepository) Create(db *gorm.DB, product *models.Product) error {
	return db.Create(product).Error
}

func (r *productRepository) Update(db *gorm.DB, product *models.Product, updates map[string]interface{}) error {
	return db.Model(product).Updates(updates).Error
}

func (r *productRepository) Delete(db *gorm.DB, id string) error {
	return db.Delete(&models.Product{}, "id = ?", id).Error
}


