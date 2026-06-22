package models

import "time"

// Modelo de transacciones bancarias
type Transaction struct {

	// Requerimientos para el modelo
	ID uint `gorm:"primaryKey" json:"id"`

	AccountID uint `json:"account_id"`

	Amount float64 `json:"amount"`

	Currency string `json:"currency"`

	Type string `json:"type"`

	Description string `json:"description"`

	CreatedAt time.Time `json:"created_at"`
}
