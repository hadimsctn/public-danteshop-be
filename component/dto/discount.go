package dto

// CartProductInfo represents basic product info in cart DTO
type CartProductInfo struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	CategoryID string  `json:"categoryid"`
}

// CartItemInput represented cart contents in HTTP requests
type CartItemInput struct {
	Product  CartProductInfo `json:"product"`
	Quantity int             `json:"quantity"`
}

type ValidateDiscountRequest struct {
	Code      string          `json:"code"`
	CartTotal float64         `json:"cartTotal"`
	CartItems []CartItemInput `json:"cartItems"`
}

type ValidateDiscountResponse struct {
	Valid           bool        `json:"valid"`
	DiscountAmount  float64     `json:"discountAmount"`
	AppliedDiscount interface{} `json:"appliedDiscount"`
	Message         string      `json:"message,omitempty"`
}


