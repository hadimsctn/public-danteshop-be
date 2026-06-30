package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	"danteshop-be/component/dto"
	"danteshop-be/component/models"
	"danteshop-be/component/repositories"
	"danteshop-be/utils"

	"gorm.io/gorm"
)

type WebhookService interface {
	ProcessSePayPayment(db *gorm.DB, payload *dto.SePayWebhookPayload) error
	SyncInventoryToPOS(posID string, productName string, targetQty int)
}

type webhookService struct {
	orderRepo       repositories.OrderRepository
	productRepo     repositories.ProductRepository
	transactionRepo repositories.TransactionRepository
}

func NewWebhookService(
	orderRepo repositories.OrderRepository,
	productRepo repositories.ProductRepository,
	transactionRepo repositories.TransactionRepository,
) WebhookService {
	return &webhookService{
		orderRepo:       orderRepo,
		productRepo:     productRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *webhookService) ProcessSePayPayment(db *gorm.DB, payload *dto.SePayWebhookPayload) error {
	memo := payload.Content
	if memo == "" {
		memo = payload.Code
	}

	// Clean code match (regex checks are fine)
	// Extract ORD code
	var orderID string
	idx := strings.Index(strings.ToUpper(memo), "ORD-")
	if idx != -1 {
		part := memo[idx+4:]
		// find boundary
		endIdx := 0
		for endIdx < len(part) {
			char := part[endIdx]
			if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' {
				endIdx++
			} else {
				break
			}
		}
		orderID = part[:endIdx]
	}

	if orderID == "" {
		return errors.New("webhook transaction content does not contain a valid ORD code")
	}

	// Fetch order
	order, err := s.orderRepo.GetByID(db, orderID)
	if err != nil {
		return err
	}

	// Already paid? (Handle English "paid" and backward compatible Vietnamese status)
	if order.Status == models.OrderStatusPaid || order.Status == "đã thanh toán" {
		log.Printf("Order %s was already marked as paid.", orderID)
		return nil
	}

	// Transaction block for database integrity
	return db.Transaction(func(tx *gorm.DB) error {
		// Update status
		order.Status = models.OrderStatusPaid
		if err := s.orderRepo.Update(tx, order); err != nil {
			return err
		}

		// Deduct stock levels using utility helper
		quantities := utils.ParseProductQuantities(order.ProductID)
		for _, item := range quantities {
			if product, err := s.productRepo.GetByID(tx, item.ProductID); err == nil {
				newQty := product.Quantity - item.Quantity
				if newQty < 0 {
					newQty = 0
				}
				updates := map[string]interface{}{"quantity": newQty}
				if err := s.productRepo.Update(tx, product, updates); err == nil {
					// Async sync to Pancake POS
					if product.PosID != "" {
						go s.SyncInventoryToPOS(product.PosID, product.Name, newQty)
					}
				}
			}
		}

		// Create Transaction log
		value := payload.TransferAmount
		if strings.ToLower(payload.TransferType) == string(models.TransferTypeOut) {
			value = -value
		}

		txnTime := utils.ParseTime(payload.TransactionDate)

		txn := models.Transaction{
			ID:          strconv.FormatInt(payload.ID, 10),
			Time:        txnTime,
			Account:     payload.AccountNumber,
			Value:       value,
			Balance:     payload.Accumulated,
			Description: payload.Content,
		}

		return s.transactionRepo.Create(tx, &txn)
	})
}

func (s *webhookService) SyncInventoryToPOS(posID string, productName string, targetQty int) {
	shopID := utils.AppConfig.ShopID
	apiKey := utils.AppConfig.ApiKey

	if shopID == "" || apiKey == "" {
		log.Println("⚠️ Missing SHOP_ID or API_KEY in configuration. Skipping POS sync.")
		return
	}

	log.Printf("🔄 Syncing POS quantity for product %q (POS ID: %s) -> %d", productName, posID, targetQty)

	url := fmt.Sprintf("%s/shops/%s/variations/%s/update_quantity?api_key=%s", 
		utils.AppConfig.PancakePOSApiUrl, shopID, posID, apiKey)

	payload := map[string]interface{}{
		"variations_warehouses": []map[string]interface{}{
			{
				"warehouse_id":    utils.AppConfig.PancakeWarehouseID,
				"remain_quantity": targetQty,
			},
		},
	}

	bodyBytes, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		log.Printf("❌ Failed to contact Pancake POS API: %v", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		log.Printf("✅ Pancake POS quantity synced successfully for %q.", productName)
	} else {
		log.Printf("❌ Pancake POS sync returned HTTP status %d.", resp.StatusCode)
	}
}


