package services

import (
	"errors"
	"fmt"
	"strings"

	"danteshop-be/component/dto"
	"danteshop-be/component/models"
	"danteshop-be/component/repositories"
	"danteshop-be/utils"

	"gorm.io/gorm"
)

type DiscountService interface {
	GetAllDiscounts(db *gorm.DB) ([]models.Discount, error)
	CreateDiscount(db *gorm.DB, discount *models.Discount) error
	UpdateDiscount(db *gorm.DB, id string, updates map[string]interface{}) (*models.Discount, error)
	DeleteDiscount(db *gorm.DB, id string) error
	ValidateDiscount(db *gorm.DB, req *dto.ValidateDiscountRequest) (*dto.ValidateDiscountResponse, error)
}

type discountService struct {
	repo repositories.DiscountRepository
}

func NewDiscountService(repo repositories.DiscountRepository) DiscountService {
	return &discountService{repo: repo}
}

func (s *discountService) GetAllDiscounts(db *gorm.DB) ([]models.Discount, error) {
	return s.repo.GetAll(db)
}

func (s *discountService) CreateDiscount(db *gorm.DB, discount *models.Discount) error {
	if discount.ID == "" {
		return gorm.ErrInvalidData
	}
	discount.ID = strings.TrimSpace(discount.ID)

	// Check if already exists
	if _, err := s.repo.GetByID(db, discount.ID); err == nil {
		return gorm.ErrDuplicatedKey
	}

	if discount.Status == "" {
		discount.Status = models.DiscountStatusActive
	}

	return s.repo.Create(db, discount)
}

func (s *discountService) UpdateDiscount(db *gorm.DB, id string, updates map[string]interface{}) (*models.Discount, error) {
	discount, err := s.repo.GetByID(db, id)
	if err != nil {
		return nil, err
	}

	if err := s.repo.Update(db, discount, updates); err != nil {
		return nil, err
	}

	return s.repo.GetByID(db, id)
}

func (s *discountService) DeleteDiscount(db *gorm.DB, id string) error {
	_, err := s.repo.GetByID(db, id)
	if err != nil {
		return err
	}
	return s.repo.Delete(db, id)
}

func (s *discountService) ValidateDiscount(db *gorm.DB, req *dto.ValidateDiscountRequest) (*dto.ValidateDiscountResponse, error) {
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return &dto.ValidateDiscountResponse{Valid: false, Message: "Discount code is empty"}, nil
	}

	discount, err := s.repo.GetByID(db, code)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &dto.ValidateDiscountResponse{Valid: false, Message: "Discount code does not exist"}, nil
		}
		return nil, err
	}

	if discount.Status != models.DiscountStatusActive {
		return &dto.ValidateDiscountResponse{Valid: false, Message: "Discount code is expired or inactive"}, nil
	}

	if discount.Limit > 0 && discount.Count >= discount.Limit {
		return &dto.ValidateDiscountResponse{Valid: false, Message: "Discount code usage limit reached"}, nil
	}

	// Calculate total amount eligible for discount
	var eligibleTotal float64 = 0
	hasTargetProduct := discount.ProductID != nil && *discount.ProductID != ""
	hasTargetCategory := discount.CategoryID != nil && *discount.CategoryID != ""

	if hasTargetProduct {
		targetProdID := strings.ToLower(*discount.ProductID)
		for _, item := range req.CartItems {
			if strings.ToLower(item.Product.ID) == targetProdID {
				eligibleTotal += item.Product.Price * float64(item.Quantity)
			}
		}
		if eligibleTotal == 0 {
			return &dto.ValidateDiscountResponse{Valid: false, Message: "Discount code does not apply to any products in the cart"}, nil
		}
	} else if hasTargetCategory {
		targetCatID := strings.ToLower(*discount.CategoryID)
		for _, item := range req.CartItems {
			itemCats := strings.Split(strings.ToLower(item.Product.CategoryID), ",")
			matched := false
			for _, cat := range itemCats {
				if strings.TrimSpace(cat) == targetCatID {
					matched = true
					break
				}
			}
			if matched {
				eligibleTotal += item.Product.Price * float64(item.Quantity)
			}
		}
		if eligibleTotal == 0 {
			return &dto.ValidateDiscountResponse{Valid: false, Message: "Discount code does not apply to categories in the cart"}, nil
		}
	} else {
		eligibleTotal = req.CartTotal
		if eligibleTotal <= 0 {
			for _, item := range req.CartItems {
				eligibleTotal += item.Product.Price * float64(item.Quantity)
			}
		}
	}

	// Verify minimum order value
	if discount.Min > 0 && eligibleTotal < discount.Min {
		return &dto.ValidateDiscountResponse{
			Valid:   false,
			Message: fmt.Sprintf("Order does not meet the minimum value of %s to apply this discount", utils.FormatNumber(discount.Min)),
		}, nil
	}

	// Calculate discount amount
	var discountAmount float64 = 0
	if discount.Value <= 100 {
		discountAmount = float64(int(eligibleTotal * (discount.Value / 100.0)))
	} else {
		discountAmount = discount.Value
		if discountAmount > eligibleTotal {
			discountAmount = eligibleTotal
		}
	}

	return &dto.ValidateDiscountResponse{
		Valid:          true,
		DiscountAmount: discountAmount,
		AppliedDiscount: map[string]interface{}{
			"id":         discount.ID,
			"name":       discount.Name,
			"value":      discount.Value,
			"categoryId": discount.CategoryID,
			"productId":  discount.ProductID,
		},
	}, nil
}


