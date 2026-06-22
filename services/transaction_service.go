package services

import (
	"errors"

	"tr-bancaria/models"
	"tr-bancaria/repositories"
)

type TransactionService struct {
	Repository *repositories.TransactionRepository
}

func NewTransactionService(
	repository *repositories.TransactionRepository,
) *TransactionService {

	return &TransactionService{
		Repository: repository,
	}

}

func (s *TransactionService) CreateTransaction(
	transaction *models.Transaction,
) error {

	if transaction.Amount <= 0 {

		return errors.New("el monto debe ser mayor a cero")

	}

	if transaction.Type != "deposit" && transaction.Type != "withdrawal" {

		return errors.New("tipo de transaccion invalido")

	}

	if transaction.Currency != "COP" && transaction.Currency != "USD" && transaction.Currency != "EUR" {

		return errors.New("moneda no soportada")

	}

	return s.Repository.Create(transaction)

}
