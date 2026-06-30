package server

import (
	"log"
	"os"

	"danteshop-be/component/handlers"
	"danteshop-be/component/repositories"
	"danteshop-be/component/services"
	"danteshop-be/internal"
	"danteshop-be/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

type apiServer struct {
	productHandler  *handlers.ProductHandler
	categoryHandler *handlers.CategoryHandler
	discountHandler *handlers.DiscountHandler
	checkoutHandler *handlers.CheckoutHandler
	webhookHandler  *handlers.WebhookHandler
	userHandler     *handlers.UserHandler
	addressHandler  *handlers.AddressHandler
}

func Initialize() *apiServer {
	// Load environment variables based on APP_ENV (e.g. uat, prod)
	appEnv := os.Getenv("APP_ENV")
	if appEnv != "" {
		envFile := ".env." + appEnv
		if err := godotenv.Load(envFile); err == nil {
			log.Printf("ℹ️ Loaded configuration from environment file: %s", envFile)
		} else {
			log.Printf("⚠️ Warning: APP_ENV is set to %s, but %s was not found. Falling back to standard .env.", appEnv, envFile)
			_ = godotenv.Load() // fallback
		}
	} else {
		if err := godotenv.Load(); err != nil {
			log.Println("Warning: .env file not found, reading directly from system environment.")
		}
	}

	// Initialize App Configuration
	utils.LoadConfig()

	// Initialize Database connection and auto-migrations
	_, err := internal.InitDB(
		utils.AppConfig.DBHost,
		utils.AppConfig.DBPort,
		utils.AppConfig.DBUser,
		utils.AppConfig.DBPassword,
		utils.AppConfig.DBName,
		utils.AppConfig.DBSSLMode,
	)
	if err != nil {
		log.Fatalf("Critical error initializing database: %v", err)
	}

	// 1. Repositories
	productRepo := repositories.NewProductRepository()
	categoryRepo := repositories.NewCategoryRepository()
	discountRepo := repositories.NewDiscountRepository()
	orderRepo := repositories.NewOrderRepository()
	transactionRepo := repositories.NewTransactionRepository()
	userRepo := repositories.NewUserRepository()
	addressRepo := repositories.NewAddressRepository()

	// 2. Services
	productService := services.NewProductService(productRepo)
	categoryService := services.NewCategoryService(categoryRepo)
	discountService := services.NewDiscountService(discountRepo)
	orderService := services.NewOrderService(orderRepo, productRepo, discountRepo)
	webhookService := services.NewWebhookService(orderRepo, productRepo, transactionRepo)
	userService := services.NewUserService(userRepo)
	addressService := services.NewAddressService(addressRepo)

	// 3. Handlers
	productHandler := handlers.NewProductHandler(productService)
	categoryHandler := handlers.NewCategoryHandler(categoryService)
	discountHandler := handlers.NewDiscountHandler(discountService)
	checkoutHandler := handlers.NewCheckoutHandler(orderService)
	webhookHandler := handlers.NewWebhookHandler(webhookService, orderService)
	userHandler := handlers.NewUserHandler(userService)
	addressHandler := handlers.NewAddressHandler(addressService)

	return &apiServer{
		productHandler:  productHandler,
		categoryHandler: categoryHandler,
		discountHandler: discountHandler,
		checkoutHandler: checkoutHandler,
		webhookHandler:  webhookHandler,
		userHandler:     userHandler,
		addressHandler:  addressHandler,
	}
}

func (s *apiServer) Start() {
	// Initialize Fiber Web Application
	app := fiber.New(fiber.Config{
		AppName: "Danteshop API Gateway",
	})

	// Add Standard Middlewares
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*", // Adjust for production environments
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, DELETE, OPTIONS",
	}))

	// API Endpoint Routing
	s.initApiRoutes(app)

	// Fallback Route
	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error": "Endpoint not found",
		})
	})

	// Start Listening Server
	port := utils.AppConfig.Port

	log.Printf("🚀 Starting Danteshop backend server on port %s...", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Error starting web server: %v", err)
	}
}


