package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/models"
)

type ViaCEPClient struct {
	httpClient *http.Client
	baseURL    string
}

func NewViaCEPClient(timeout time.Duration) *ViaCEPClient {
	return &ViaCEPClient{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    "https://viacep.com.br/ws",
	}
}

func (c *ViaCEPClient) GetAddress(ctx context.Context, cep string) (*models.Address, error) {
	endpoint := fmt.Sprintf("%s/%s/json/", c.baseURL, url.PathEscape(cep))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisição ViaCEP: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("consultar ViaCEP: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ViaCEP respondeu com status %d", resp.StatusCode)
	}

	var address models.Address
	if err := json.NewDecoder(resp.Body).Decode(&address); err != nil {
		return nil, fmt.Errorf("decodificar resposta ViaCEP: %w", err)
	}
	if address.CEPError == "true" || address.City == "" || address.State == "" {
		return nil, ErrCEPNotFound
	}

	return &address, nil
}
