package repositories

import (
	"tr-bancaria/models"

	"gorm.io/gorm"
)

type TransactionQueryRepository struct {
	DB *gorm.DB
}

func NewTransactionQueryRepository(db *gorm.DB) *TransactionQueryRepository {

	return &TransactionQueryRepository{
		DB: db,
	}

}

func (r *TransactionQueryRepository) FindByDateRange(
	from string,
	to string,
) ([]models.Transaction, error) {

	var transactions []models.Transaction

	err := r.DB.
		Where(
			"created_at BETWEEN ? AND ?",
			from,
			to,
		).
		Order(
			"created_at asc",
		).
		Find(&transactions).Error

	return transactions, err

}
