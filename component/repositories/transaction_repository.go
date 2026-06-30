package repositories

import (
	"danteshop-be/component/models"
	"gorm.io/gorm"
)

type TransactionRepository interface {
	Create(db *gorm.DB, txn *models.Transaction) error
}

type transactionRepository struct{}

func NewTransactionRepository() TransactionRepository {
	return &transactionRepository{}
}

func (r *transactionRepository) Create(db *gorm.DB, txn *models.Transaction) error {
	return db.Create(txn).Error
}


