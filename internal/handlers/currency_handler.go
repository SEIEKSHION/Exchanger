package handlers

import (
	"net/http"

	"github.com/SEIEKSHION/Exchanger/internal/services"
	"github.com/gin-gonic/gin"
)

type CurrencyHandler struct {
	service *services.CurrencyService
}

func NewCurrencyHandler(service *services.CurrencyService) *CurrencyHandler {
	return &CurrencyHandler{service: service}
}

func (h *CurrencyHandler) GetAllCurrencies(c *gin.Context) {
	currencies, err := h.service.GetAllCurrencies()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch currencies",
		})
		return
	}

	c.JSON(http.StatusOK, currencies)
}
