package models

import "time"

// Modelo para la creación y vista de cuentas bancarias
type Account struct {
	ID uint `gorm:"primaryKey"`

	Name string

	CreatedAt time.Time
}
