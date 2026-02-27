package unit

import (
	"testing"

	"github.com/SEIEKSHION/Exchanger/internal/models"
	"github.com/SEIEKSHION/Exchanger/internal/repositories"
	"github.com/SEIEKSHION/Exchanger/internal/services"
)

func TestConversionService_Convert(t *testing.T) {
	// Создаем mock репозитория
	repo := &repositories.RateRepository{}
	apiConfig := models.ExternalAPIConfig{
		BaseURL: "https://api.exchangerate.host/",
		Key:     "test-key",
	}
	service := services.NewConversionService(repo, apiConfig)

	// Выполняем тест
	result, err := service.Convert("USD", "EUR", 100.0)

	// Проверяем результат
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if result == nil {
		t.Error("Expected result to be returned")
	}

	if result.Result <= 0 {
		t.Errorf("Expected positive result, got %f", result.Result)
	}

	if result.FromCurrency != "USD" {
		t.Errorf("Expected from currency USD, got %s", result.FromCurrency)
	}

	if result.ToCurrency != "EUR" {
		t.Errorf("Expected to currency EUR, got %s", result.ToCurrency)
	}
}
