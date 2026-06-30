package handlers

import (
	"danteshop-be/component/models"
	"danteshop-be/component/services"
	"danteshop-be/internal"

	"github.com/gofiber/fiber/v2"
)

type AddressHandler struct {
	service services.AddressService
}

func NewAddressHandler(service services.AddressService) *AddressHandler {
	return &AddressHandler{service: service}
}

// GetAddresses returns all addresses
func (h *AddressHandler) GetAddresses(c *fiber.Ctx) error {
	addresses, err := h.service.GetAllAddresses(internal.DB)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	if addresses == nil {
		addresses = []models.Address{}
	}
	return c.JSON(fiber.Map{"data": addresses})
}


