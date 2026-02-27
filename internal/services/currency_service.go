package services

import (
	"github.com/SEIEKSHION/Exchanger/internal/models"
	"github.com/SEIEKSHION/Exchanger/internal/repositories"
)

type CurrencyService struct {
	repo *repositories.CurrencyRepository
}

func NewCurrencyService(repo *repositories.CurrencyRepository) *CurrencyService {
	return &CurrencyService{repo: repo}
}

func (s *CurrencyService) GetAllCurrencies() ([]models.Currency, error) {
	return s.repo.GetAll()
}

func (s *CurrencyService) GetByCode(code string) (*models.Currency, error) {
	return s.repo.GetByCode(code)
}
