package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/SEIEKSHION/Exchanger/internal/models"
	"github.com/SEIEKSHION/Exchanger/internal/repositories"
)

type ConversionService struct {
	rateRepo  *repositories.RateRepository
	apiConfig models.ExternalAPIConfig
}

func NewConversionService(rateRepo *repositories.RateRepository, apiConfig models.ExternalAPIConfig) *ConversionService {
	return &ConversionService{
		rateRepo:  rateRepo,
		apiConfig: apiConfig,
	}
}

func (s *ConversionService) Convert(from, to string, amount float64) (*models.ConversionResponse, error) {
	// Получение курса обмена
	rate, err := s.rateRepo.GetRate(from, to)
	if err != nil {
		// Если курс не найден в кэше, получаем его из внешнего API
		rate, err = s.getRateFromExternalAPI(from, to)
		if err != nil {
			return nil, fmt.Errorf("failed to get exchange rate: %w", err)
		}

		// Сохраняем курс в репозиторий
		exchangeRate := models.ExchangeRate{
			FromCode:  from,
			ToCode:    to,
			Rate:      rate,
			Source:    "external_api",
			Timestamp: time.Now(),
		}
		err = s.rateRepo.SaveRate(exchangeRate)
		if err != nil {
			return nil, fmt.Errorf("failed to save exchange rate: %w", err)
		}
	}

	result := amount * rate

	response := &models.ConversionResponse{
		Result:       result,
		FromCurrency: from,
		ToCurrency:   to,
		Amount:       amount,
		Rate:         rate,
		Timestamp:    time.Now(),
	}

	return response, nil
}

func (s *ConversionService) getRateFromExternalAPI(from, to string) (float64, error) {
	// Здесь должна быть реализация вызова внешнего API
	// для получения курса валют

	// Временная реализация для демонстрации
	// В реальном приложении здесь будет HTTP-запрос к внешнему API
	if from == "USD" && to == "EUR" {
		return 0.92, nil
	} else if from == "EUR" && to == "USD" {
		return 1.09, nil
	} else if from == to {
		return 1.0, nil
	}

	return 0, errors.New("rate not available for these currencies")
}
