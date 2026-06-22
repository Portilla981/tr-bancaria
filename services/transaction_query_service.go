package services

import (
	"tr-bancaria/repositories"
)

type TransactionResponse struct {
	ID uint `json:"id"`

	AccountID uint `json:"account_id"`

	Amount float64 `json:"amount"`

	Currency string `json:"currency"`

	Type string `json:"type"`

	Description string `json:"description"`

	RunningBalance float64 `json:"running_balance"`
}

type TransactionQueryService struct {
	Repository *repositories.TransactionQueryRepository
}

func NewTransactionQueryService(
	repository *repositories.TransactionQueryRepository,
) *TransactionQueryService {

	return &TransactionQueryService{
		Repository: repository,
	}

}

func (s *TransactionQueryService) GetTransactions(
	from string,
	to string,
) ([]TransactionResponse, error) {

	transactions, err := s.Repository.FindByDateRange(
		from,
		to,
	)

	if err != nil {

		return nil, err

	}

	balance := 0.0

	var response []TransactionResponse

	for _, t := range transactions {

		switch t.Type {
		case "deposit":

			balance += t.Amount

		case "withdrawal":

			balance -= t.Amount

		}

		response = append(response, TransactionResponse{

			ID: t.ID,

			AccountID: t.AccountID,

			Amount: t.Amount,

			Currency: t.Currency,

			Type: t.Type,

			Description: t.Description,

			RunningBalance: balance,
		})

	}

	// Funcion de invertir la respuesta para utilizar le running balance adecuado
	for i, j := 0, len(response)-1; i < j; i, j = i+1, j-1 {

		response[i], response[j] = response[j], response[i]

	}

	return response, nil

}
