package server

import (
	"danteshop-be/internal"
	"danteshop-be/middleware"

	"github.com/gofiber/fiber/v2"
)

func (s *apiServer) initApiRoutes(app *fiber.App) {
	// API Endpoint Routing
	api := app.Group("/api")

	// Public / Client APIs
	// Product Management (Read-only for public)
	api.Get("/products", s.productHandler.GetProducts)
	api.Get("/products/:id", s.productHandler.GetProductByID)

	// Category Management (Read-only for public)
	api.Get("/categories", s.categoryHandler.GetCategories)

	// Address Retrieval (Public)
	api.Get("/addresses", s.addressHandler.GetAddresses)

	// Checkout Validation and Order Registration (Public)
	api.Post("/checkout/validate", s.checkoutHandler.ValidateCheckout)
	api.Post("/checkout/order", s.checkoutHandler.CreateOrder)

	// Discount Validation (Public)
	api.Post("/discounts/validate", s.discountHandler.ValidateDiscount)

	// Payment Webhooks & Status Check
	api.Post("/webhook/sepay", s.webhookHandler.SePayWebhook)
	api.Get("/webhook/status/:orderId", s.webhookHandler.CheckPaymentStatus)

	// Protected APIs (Require Firebase Authentication)
	authApi := api.Group("", middleware.AuthMiddleware(internal.DB))

	// User Management (Require Auth & check UID)
	authApi.Get("/users/:id", middleware.RequireSelfOrAdmin(), s.userHandler.GetUserByID)
	authApi.Post("/users", middleware.RequireSelfBodyOrAdmin(), s.userHandler.SaveUser)
	authApi.Put("/users/:id", middleware.RequireSelfOrAdmin(), s.userHandler.UpdateUser)

	// Admin-Only APIs (Require Auth & Role: admin/site-admin)
	adminApi := authApi.Group("", middleware.RequireRole("admin", "site-admin"))

	// Product Management (Write ops)
	adminApi.Post("/products", s.productHandler.CreateProduct)
	adminApi.Put("/products/:id", s.productHandler.UpdateProduct)
	adminApi.Delete("/products/:id", s.productHandler.DeleteProduct)

	// Category Management (Write ops)
	adminApi.Post("/categories", s.categoryHandler.CreateCategory)

	// Discount & Coupon Management (Write/Read all ops)
	adminApi.Get("/discounts", s.discountHandler.GetDiscounts)
	adminApi.Post("/discounts", s.discountHandler.CreateDiscount)
	adminApi.Put("/discounts/:id", s.discountHandler.UpdateDiscount)
	adminApi.Delete("/discounts/:id", s.discountHandler.DeleteDiscount)
}


