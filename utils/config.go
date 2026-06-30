package utils

import (
	"os"
)

type Config struct {
	Port               string
	DBHost             string
	DBPort             string
	DBUser             string
	DBPassword         string
	DBName             string
	DBSSLMode          string
	ShopID             string
	ApiKey             string
	PancakePOSApiUrl   string
	PancakeWarehouseID string
}

var AppConfig Config

func LoadConfig() {
	AppConfig = Config{
		Port:               getEnv("PORT", "8080"),
		DBHost:             getEnv("DB_HOST", "localhost"),
		DBPort:             getEnv("DB_PORT", "5432"),
		DBUser:             getEnv("DB_USER", "postgres"),
		DBPassword:         getEnv("DB_PASSWORD", "postgres"),
		DBName:             getEnv("DB_NAME", "danteshop"),
		DBSSLMode:          getEnv("DB_SSLMODE", "disable"),
		ShopID:             getEnv("SHOP_ID", ""),
		ApiKey:             getEnv("API_KEY", ""),
		PancakePOSApiUrl:   getEnv("PANCAKE_POS_API_URL", "https://pos.pages.fm/api/v1"),
		PancakeWarehouseID: getEnv("PANCAKE_POS_WAREHOUSE_ID", "e076ec9a-9a3f-4233-aef6-bdfffbb6b1b1"),
	}
}

func getEnv(key, defaultValue string) string {
	if val, exists := os.LookupEnv(key); exists {
		return val
	}
	return defaultValue
}


