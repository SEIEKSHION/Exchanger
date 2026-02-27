package handlers

import (
	"net/http"
	"strconv"

	"github.com/SEIEKSHION/Exchanger/internal/models"
	"github.com/SEIEKSHION/Exchanger/internal/services"
	"github.com/gin-gonic/gin"
)

type ConversionHandler struct {
	service *services.ConversionService
}

func NewConversionHandler(service *services.ConversionService) *ConversionHandler {
	return &ConversionHandler{service: service}
}

func (h *ConversionHandler) ConvertWithBody(c *gin.Context) {
	var req models.ConversionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
		})
		return
	}

	result, err := h.service.Convert(req.From, req.To, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *ConversionHandler) ConvertWithParams(c *gin.Context) {
	from := c.Query("from")
	to := c.Query("to")

	amountStr := c.Query("amount")
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Amount must be a positive number",
		})
		return
	}

	result, err := h.service.Convert(from, to, amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, result)
}
