package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/models"
)

type WeatherAPIClient struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
}

func NewWeatherAPIClient(apiKey string, timeout time.Duration) *WeatherAPIClient {
	return &WeatherAPIClient{
		httpClient: &http.Client{Timeout: timeout},
		apiKey:     apiKey,
		baseURL:    "https://api.weatherapi.com/v1/current.json",
	}
}

func (c *WeatherAPIClient) GetCurrentWeather(ctx context.Context, location string) (*models.CurrentWeather, error) {
	values := url.Values{}
	values.Set("key", c.apiKey)
	values.Set("q", location)
	values.Set("aqi", "no")

	endpoint := c.baseURL + "?" + values.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisição WeatherAPI: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Não registrar o erro original: ele pode conter a URL com a chave.
		return nil, fmt.Errorf("falha de comunicação com WeatherAPI")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

		var apiError struct {
			Error struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}

		if err := json.Unmarshal(body, &apiError); err == nil && apiError.Error.Message != "" {
			return nil, fmt.Errorf(
				"WeatherAPI HTTP %d, código %d: %s",
				resp.StatusCode,
				apiError.Error.Code,
				apiError.Error.Message,
			)
		}

		return nil, fmt.Errorf("WeatherAPI respondeu com HTTP %d", resp.StatusCode)
	}

	var result struct {
		Current models.CurrentWeather `json:"current"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decodificar resposta WeatherAPI: %w", err)
	}

	return &result.Current, nil
}
