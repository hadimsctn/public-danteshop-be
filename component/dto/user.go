package dto

import "time"

// UserDTO
type UserDTO struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Phone     string    `json:"phone"`
	AddressID *string   `json:"addressId"`
	Street    string    `json:"street"`
	CreatedAt time.Time `json:"createdAt"`
}


