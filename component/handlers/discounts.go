package handlers

import (
	"errors"

	"danteshop-be/component/dto"
	"danteshop-be/component/models"
	"danteshop-be/component/services"
	"danteshop-be/internal"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type DiscountHandler struct {
	service services.DiscountService
}

func NewDiscountHandler(service services.DiscountService) *DiscountHandler {
	return &DiscountHandler{service: service}
}

// GetDiscounts retrieves all discount codes
func (h *DiscountHandler) GetDiscounts(c *fiber.Ctx) error {
	discounts, err := h.service.GetAllDiscounts(internal.DB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if discounts == nil {
		discounts = []models.Discount{}
	}
	return c.JSON(fiber.Map{"data": discounts})
}

// CreateDiscount registers a new discount code (Admin)
func (h *DiscountHandler) CreateDiscount(c *fiber.Ctx) error {
	discount := new(models.Discount)
	if err := c.BodyParser(discount); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if err := h.service.CreateDiscount(internal.DB, discount); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Discount code already exists"})
		}
		if errors.Is(err, gorm.ErrInvalidData) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Discount code (ID) is required"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(discount)
}

// UpdateDiscount updates coupon details (Admin)
func (h *DiscountHandler) UpdateDiscount(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Discount ID parameter is required"})
	}

	updates := make(map[string]interface{})
	if err := c.BodyParser(&updates); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	discount, err := h.service.UpdateDiscount(internal.DB, id, updates)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Discount not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(discount)
}

// DeleteDiscount deletes a coupon code (Admin)
func (h *DiscountHandler) DeleteDiscount(c *fiber.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Discount ID parameter is required"})
	}

	if err := h.service.DeleteDiscount(internal.DB, id); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Discount not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"success": true, "message": "Discount deleted successfully"})
}

// ValidateDiscount validates discount code eligibility for a specific cart
func (h *DiscountHandler) ValidateDiscount(c *fiber.Ctx) error {
	req := new(dto.ValidateDiscountRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ValidateDiscountResponse{
			Valid:   false,
			Message: "Invalid request payload",
		})
	}

	res, err := h.service.ValidateDiscount(internal.DB, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ValidateDiscountResponse{
			Valid:   false,
			Message: "Internal server error: " + err.Error(),
		})
	}

	return c.JSON(res)
}


