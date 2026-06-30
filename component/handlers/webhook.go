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

type WebhookHandler struct {
	webhookService services.WebhookService
	orderService   services.OrderService
}

func NewWebhookHandler(webhookService services.WebhookService, orderService services.OrderService) *WebhookHandler {
	return &WebhookHandler{
		webhookService: webhookService,
		orderService:   orderService,
	}
}

// SePayWebhook handles bank transfer transaction webhooks
func (h *WebhookHandler) SePayWebhook(c *fiber.Ctx) error {
	payload := new(dto.SePayWebhookPayload)
	if err := c.BodyParser(payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"success": false, "error": "Invalid request body"})
	}

	err := h.webhookService.ProcessSePayPayment(internal.DB, payload)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"success": false, "error": "Order not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"success": false, "error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Payment processed and inventory updated successfully",
	})
}

// CheckPaymentStatus endpoint for client order status polling
func (h *WebhookHandler) CheckPaymentStatus(c *fiber.Ctx) error {
	orderID := c.Params("orderId")
	if orderID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Order ID parameter is required"})
	}

	order, err := h.orderService.GetOrder(internal.DB, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return c.JSON(fiber.Map{"status": "PENDING"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	status := "PENDING"
	if order.Status == models.OrderStatusPaid {
		status = "PAID"
	}

	return c.JSON(fiber.Map{"status": status})
}


