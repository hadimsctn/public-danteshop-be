package models

import "time"

// User represents customer account information
type User struct {
	ID        string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	Email     string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Name      string    `gorm:"type:varchar(255)" json:"name"`
	Phone     string    `gorm:"type:varchar(50)" json:"phone"`
	AddressID *string   `gorm:"type:varchar(50);column:address_id" json:"address"`
	Address   *Address  `gorm:"foreignKey:AddressID" json:"addressDetails,omitempty"`
	RoleID    *string   `gorm:"type:varchar(50);column:role_id" json:"roleId"`
	Role      *Role     `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Street    string    `gorm:"type:varchar(255)" json:"street"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"createdAt"`
	UpdatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updatedAt"`
}


