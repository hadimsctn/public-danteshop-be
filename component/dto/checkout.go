package dto

// ValidateCheckoutRequest DTO
type ValidateCheckoutRequest struct {
	CartItems  []CartItemInput `json:"cartItems"`
	CouponCode string          `json:"couponCode"`
	CartTotal  float64         `json:"cartTotal"`
}

// ValidateCheckoutResponse DTO
type ValidateCheckoutResponse struct {
	Valid           bool        `json:"valid"`
	DiscountAmount  float64     `json:"discountAmount"`
	AppliedDiscount interface{} `json:"appliedDiscount"`
	Message         string      `json:"message,omitempty"`
}

// OrderInput DTO
type OrderInput struct {
	ID              string  `json:"id"`
	Time            string  `json:"time"`
	UserID          string  `json:"userId"`
	ProductID       string  `json:"productId"` // Comma-separated list of items e.g., "id1(qty1),id2(qty2)"
	Total           float64 `json:"total"`
	Status          string  `json:"status"`
	TrackingCode    string  `json:"trackingCode"`
	ShippingMethod  string  `json:"shippingMethod"`
	ShippingAddress string  `json:"shippingAddress"`
}


