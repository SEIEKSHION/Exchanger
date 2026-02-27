# API Documentation

## Валюты

### GET /api/currencies

Получить список всех валют.

**Response:**
```json
[
  {
    "code": "USD",
    "name": "US Dollar"
  },
  {
    "code": "EUR",
    "name": "Euro"
  }
]
```

## Конвертация
### POST /api/convert
Конвертировать сумму из одной валюты в другую.

**Request Body:**
```json
{
  "from": "USD",
  "to": "EUR",
  "amount": 100.00
}
```
**Response:**
```json
{
  "result": 92.5,
  "from_currency": "USD",
  "to_currency": "EUR",
  "amount": 100.00,
  "rate": 0.925,
  "timestamp": "2026-02-26T15:30:00Z"
}
```
### GET /api/convert
Конвертировать сумму из одной валюты в другую (query params).
**Query parameters:**
- from (string) - код исходной валюты
- to (string) - код целевой валюты
- amount (number) - сумма для конвертации
**Response:**
```json
{
  "result": 92.5,
  "from_currency": "USD",
  "to_currency": "EUR",
  "amount": 100.00,
  "rate": 0.925,
  "timestamp": "2026-02-26T15:30:00Z"
}
```