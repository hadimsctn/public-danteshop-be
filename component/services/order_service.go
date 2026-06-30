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

type OrderService interface {
	ValidateCheckout(db *gorm.DB, req *dto.ValidateCheckoutRequest) (*dto.ValidateCheckoutResponse, error)
	CreateOrder(db *gorm.DB, req *dto.OrderInput) (*models.Order, error)
	GetOrder(db *gorm.DB, id string) (*models.Order, error)
}

type orderService struct {
	orderRepo    repositories.OrderRepository
	productRepo  repositories.ProductRepository
	discountRepo repositories.DiscountRepository
}

func NewOrderService(
	orderRepo repositories.OrderRepository,
	productRepo repositories.ProductRepository,
	discountRepo repositories.DiscountRepository,
) OrderService {
	return &orderService{
		orderRepo:    orderRepo,
		productRepo:  productRepo,
		discountRepo: discountRepo,
	}
}

func (s *orderService) GetOrder(db *gorm.DB, id string) (*models.Order, error) {
	return s.orderRepo.GetByID(db, id)
}

func (s *orderService) ValidateCheckout(db *gorm.DB, req *dto.ValidateCheckoutRequest) (*dto.ValidateCheckoutResponse, error) {
	if len(req.CartItems) == 0 {
		return &dto.ValidateCheckoutResponse{Valid: false, Message: "Cart is empty"}, nil
	}

	// 1. Verify stock availability for each item
	for _, item := range req.CartItems {
		product, err := s.productRepo.GetByID(db, item.Product.ID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &dto.ValidateCheckoutResponse{
					Valid:   false,
					Message: fmt.Sprintf("Product %q does not exist.", item.Product.ID),
				}, nil
			}
			return nil, err
		}

		if product.Quantity < item.Quantity {
			return &dto.ValidateCheckoutResponse{
				Valid:   false,
				Message: fmt.Sprintf("Product %q only has %d units in stock (cart requested %d).", product.Name, product.Quantity, item.Quantity),
			}, nil
		}
	}

	// 2. Validate coupon if provided
	var discountAmount float64 = 0
	var appliedDiscount interface{} = nil

	if couponCode := strings.TrimSpace(req.CouponCode); couponCode != "" {
		discount, err := s.discountRepo.GetByID(db, couponCode)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return &dto.ValidateCheckoutResponse{Valid: false, Message: "Discount code does not exist"}, nil
			}
			return nil, err
		}

		if discount.Status != models.DiscountStatusActive {
			return &dto.ValidateCheckoutResponse{Valid: false, Message: "Discount code is expired or inactive"}, nil
		}

		if discount.Limit > 0 && discount.Count >= discount.Limit {
			return &dto.ValidateCheckoutResponse{Valid: false, Message: "Discount code usage limit reached"}, nil
		}

		// Calculate eligible amount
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
				return &dto.ValidateCheckoutResponse{Valid: false, Message: "Discount code does not apply to any products in the cart"}, nil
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
				return &dto.ValidateCheckoutResponse{Valid: false, Message: "Discount code does not apply to categories in the cart"}, nil
			}
		} else {
			eligibleTotal = req.CartTotal
			if eligibleTotal <= 0 {
				for _, item := range req.CartItems {
					eligibleTotal += item.Product.Price * float64(item.Quantity)
				}
			}
		}

		if discount.Min > 0 && eligibleTotal < discount.Min {
			return &dto.ValidateCheckoutResponse{
				Valid:   false,
				Message: fmt.Sprintf("Order does not meet the minimum value of %s to apply this discount", utils.FormatNumber(discount.Min)),
			}, nil
		}

		if discount.Value <= 100 {
			discountAmount = float64(int(eligibleTotal * (discount.Value / 100.0)))
		} else {
			discountAmount = discount.Value
			if discountAmount > eligibleTotal {
				discountAmount = eligibleTotal
			}
		}

		appliedDiscount = map[string]interface{}{
			"id":         discount.ID,
			"name":       discount.Name,
			"value":      discount.Value,
			"categoryId": discount.CategoryID,
			"productId":  discount.ProductID,
		}
	}

	return &dto.ValidateCheckoutResponse{
		Valid:           true,
		DiscountAmount:  discountAmount,
		AppliedDiscount: appliedDiscount,
	}, nil
}

func (s *orderService) CreateOrder(db *gorm.DB, req *dto.OrderInput) (*models.Order, error) {
	if req.ID == "" {
		return nil, gorm.ErrInvalidData
	}

	orderTime := utils.ParseTime(req.Time)

	// Map shipping method string to custom type
	shippingMethod := models.ShippingMethod(req.ShippingMethod)
	if shippingMethod == "" {
		shippingMethod = models.ShippingMethodCOD
	}

	orderStatus := models.OrderStatus(req.Status)
	if orderStatus == "" {
		orderStatus = models.OrderStatusPending
	}

	order := models.Order{
		ID:              req.ID,
		Time:            orderTime,
		ProductID:       req.ProductID,
		Total:           req.Total,
		Status:          orderStatus,
		TrackingCode:    req.TrackingCode,
		ShippingMethod:  shippingMethod,
		ShippingAddress: req.ShippingAddress,
	}

	if req.UserID != "" {
		order.UserID = &req.UserID
	}

	if err := s.orderRepo.Create(db, &order); err != nil {
		return nil, err
	}

	return &order, nil
}


