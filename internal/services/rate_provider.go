package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/SEIEKSHION/Exchanger/internal/models"
)

type RateProvider interface {
	GetRate(from, to string) (float64, error)
	GetSupportedCurrencies() ([]string, error)
}

type ExternalRateProvider struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

func NewExternalRateProvider(baseURL, apiKey string) *ExternalRateProvider {
	return &ExternalRateProvider{
		baseURL: baseURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (p *ExternalRateProvider) GetRate(from, to string) (float64, error) {
	url := fmt.Sprintf("%s/latest?base=%s&symbols=%s&access_key=%s",
		p.baseURL, from, to, p.apiKey)

	resp, err := p.client.Get(url)
	if err != nil {
		return 0, fmt.Errorf("failed to call external API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("external API returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Success bool               `json:"success"`
		Rates   map[string]float64 `json:"rates"`
		Error   struct {
			Code int    `json:"code"`
			Type string `json:"type"`
			Info string `json:"info"`
		} `json:"error,omitempty"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return 0, fmt.Errorf("failed to parse response: %w", err)
	}

	if !result.Success {
		return 0, fmt.Errorf("API error: %s", result.Error.Info)
	}

	rate, exists := result.Rates[to]
	if !exists {
		return 0, fmt.Errorf("rate not found for %s to %s", from, to)
	}

	return rate, nil
}

func (p *ExternalRateProvider) GetSupportedCurrencies() ([]string, error) {
	url := fmt.Sprintf("%s/currencies?access_key=%s", p.baseURL, p.apiKey)

	resp, err := p.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to call external API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external API returned status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	var result struct {
		Success    bool              `json:"success"`
		Currencies map[string]string `json:"currencies"`
		Error      struct {
			Code int    `json:"code"`
			Type string `json:"type"`
			Info string `json:"info"`
		} `json:"error,omitempty"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("API error: %s", result.Error.Info)
	}

	currencies := make([]string, 0, len(result.Currencies))
	for code := range result.Currencies {
		currencies = append(currencies, code)
	}

	return currencies, nil
}
