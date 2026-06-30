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

type CategoryHandler struct {
	service services.CategoryService
}

func NewCategoryHandler(service services.CategoryService) *CategoryHandler {
	return &CategoryHandler{service: service}
}

// GetCategories returns nested categories
func (h *CategoryHandler) GetCategories(c *fiber.Ctx) error {
	tree, err := h.service.GetCategoryTree(internal.DB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if tree == nil {
		tree = []dto.CategoryResponse{}
	}
	return c.JSON(fiber.Map{"data": tree})
}

// CreateCategory adds a new category
func (h *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	category := new(models.Category)
	if err := c.BodyParser(category); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if category.ID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Category ID is required"})
	}
	if category.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Category name is required"})
	}

	if err := h.service.CreateCategory(internal.DB, category); err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Category already exists"})
		}
		if errors.Is(err, gorm.ErrInvalidData) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Category ID and name are required"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(category)
}


