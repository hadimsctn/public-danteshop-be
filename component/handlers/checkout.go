package handlers

import (
	"danteshop-be/component/dto"
	"danteshop-be/component/services"
	"danteshop-be/internal"

	"github.com/gofiber/fiber/v2"
)

type CheckoutHandler struct {
	orderService services.OrderService
}

func NewCheckoutHandler(orderService services.OrderService) *CheckoutHandler {
	return &CheckoutHandler{orderService: orderService}
}

// ValidateCheckout checks inventory and promo code eligibility
func (h *CheckoutHandler) ValidateCheckout(c *fiber.Ctx) error {
	req := new(dto.ValidateCheckoutRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(dto.ValidateCheckoutResponse{
			Valid:   false,
			Message: "Invalid request payload",
		})
	}

	res, err := h.orderService.ValidateCheckout(internal.DB, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(dto.ValidateCheckoutResponse{
			Valid:   false,
			Message: "Internal server error: " + err.Error(),
		})
	}

	return c.JSON(res)
}

// CreateOrder registers a new order
func (h *CheckoutHandler) CreateOrder(c *fiber.Ctx) error {
	req := new(dto.OrderInput)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	if req.ID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Order ID is required"})
	}

	order, err := h.orderService.CreateOrder(internal.DB, req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Order logged successfully",
		"orderId": order.ID,
	})
}


