package models

import "time"

type ExchangeRate struct {
	ID        uint      `json:"id" db:"id"`
	FromCode  string    `json:"from_code" db:"from_code" validate:"required,len=3"`
	ToCode    string    `json:"to_code" db:"to_code" validate:"required,len=3"`
	Rate      float64   `json:"rate" db:"rate" validate:"required,gt=0"`
	Source    string    `json:"source" db:"source" validate:"required,max=100"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type HistoricalRate struct {
	Timestamp time.Time `json:"timestamp"`
	Rate      float64   `json:"rate"`
}
