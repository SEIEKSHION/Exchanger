package models

import "time"

type Currency struct {
	ID        uint      `json:"id" db:"id"`
	Code      string    `json:"code" db:"code" validate:"required,len=3"`
	Name      string    `json:"name" db:"name" validate:"required,max=100"`
	Symbol    string    `json:"symbol" db:"symbol" validate:"max=5"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
