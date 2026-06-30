package dto

// SePayWebhookPayload DTO
type SePayWebhookPayload struct {
	Gateway         string  `json:"gateway"`
	TransactionDate string  `json:"transactionDate"`
	TransferAmount  float64 `json:"transferAmount"`
	Content         string  `json:"content"`
	ReferenceCode   string  `json:"referenceCode"`
	Code            string  `json:"code"`
	ID              int64   `json:"id"`
	TransferType    string  `json:"transferType"`
	Accumulated     float64 `json:"accumulated"`
	AccountNumber   string  `json:"accountNumber"`
}


