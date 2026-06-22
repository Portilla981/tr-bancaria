package repositories

import (
	"tr-bancaria/models"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	DB *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {

	return &TransactionRepository{
		DB: db,
	}

}

func (r *TransactionRepository) Create(transaction *models.Transaction) error {

	result := r.DB.Create(transaction)

	return result.Error

}
