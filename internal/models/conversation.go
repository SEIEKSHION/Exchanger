package models

import "time"

type ConversionRequest struct {
	From   string  `json:"from" validate:"required,len=3"`
	To     string  `json:"to" validate:"required,len=3"`
	Amount float64 `json:"amount" validate:"required,gt=0"`
}

type ConversionResponse struct {
	Result       float64   `json:"result"`
	FromCurrency string    `json:"from_currency"`
	ToCurrency   string    `json:"to_currency"`
	Amount       float64   `json:"amount"`
	Rate         float64   `json:"rate"`
	Timestamp    time.Time `json:"timestamp"`
}

type ConversionHistory struct {
	ID        uint      `json:"id" db:"id"`
	FromCode  string    `json:"from_code" db:"from_code"`
	ToCode    string    `json:"to_code" db:"to_code"`
	Amount    float64   `json:"amount" db:"amount"`
	Result    float64   `json:"result" db:"result"`
	Rate      float64   `json:"rate" db:"rate"`
	UserID    *uint     `json:"user_id,omitempty" db:"user_id"`
	IP        string    `json:"ip" db:"ip"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
