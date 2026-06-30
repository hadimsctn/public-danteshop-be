package internal

import (
	"fmt"
	"log"

	"danteshop-be/component/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// DB is the global database connection pool
var DB *gorm.DB

// InitDB connects to PostgreSQL and runs auto-migrations for all schemas
func InitDB(host, port, user, password, dbname, sslmode string) (*gorm.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	config := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	database, err := gorm.Open(postgres.Open(dsn), config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("Database connection established successfully.")

	// Auto Migrate the schemas
	log.Println("Running database migrations...")
	err = database.AutoMigrate(
		&models.Role{},
		&models.Category{},
		&models.Product{},
		&models.Address{},
		&models.User{},
		&models.Discount{},
		&models.Order{},
		&models.Transaction{},
		&models.Warehouse{},
		&models.WarehouseStock{},
	)
	if err != nil {
		return nil, fmt.Errorf("database auto-migration failed: %w", err)
	}
	log.Println("Database migrations completed successfully.")

	// Seed roles if they don't exist
	roles := []models.Role{
		{ID: "admin", Name: "Admin", Permissions: `{"all": true}`},
		{ID: "site-admin", Name: "Site Admin", Permissions: `{"all": true}`},
		{ID: "user", Name: "User", Permissions: `{"all": false}`},
	}
	for _, r := range roles {
		var count int64
		if err := database.Model(&models.Role{}).Where("id = ?", r.ID).Count(&count).Error; err == nil && count == 0 {
			if err := database.Create(&r).Error; err != nil {
				log.Printf("Warning: failed to seed role %s: %v", r.ID, err)
			} else {
				log.Printf("Seeded role: %s", r.ID)
			}
		}
	}

	DB = database
	return database, nil
}


