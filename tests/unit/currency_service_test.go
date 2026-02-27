package unit

import (
	"testing"

	"github.com/SEIEKSHION/Exchanger/internal/repositories"
	"github.com/SEIEKSHION/Exchanger/internal/services"
)

func TestCurrencyService_GetAllCurrencies(t *testing.T) {
	// Создаем mock репозитория
	repo := &repositories.CurrencyRepository{}
	service := services.NewCurrencyService(repo)

	// Выполняем тест
	currencies, err := service.GetAllCurrencies()

	// Проверяем результат
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	// Проверяем, что хотя бы одна валюта возвращена
	if len(currencies) == 0 {
		t.Error("Expected at least one currency")
	}
}

func TestCurrencyService_GetByCode(t *testing.T) {
	// Создаем mock репозитория
	repo := &repositories.CurrencyRepository{}
	service := services.NewCurrencyService(repo)

	// Выполняем тест
	currency, err := service.GetByCode("USD")

	// Проверяем результат
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if currency == nil {
		t.Error("Expected currency to be returned")
	}

	if currency.Code != "USD" {
		t.Errorf("Expected currency code USD, got %s", currency.Code)
	}
}
