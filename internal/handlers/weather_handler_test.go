package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/models"
	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/services"
)

type fakeService struct {
	result *models.WeatherResponse
	err    error
}

func (f fakeService) GetWeather(context.Context, string) (*models.WeatherResponse, error) {
	return f.result, f.err
}

func TestGetWeatherStatusCodes(t *testing.T) {
	tests := []struct {
		name string
		body string
		err  error
		want int
	}{
		{"sucesso", `{"cep":"01001000"}`, nil, http.StatusOK},
		{"formato inválido", `{"cep":"123"}`, services.ErrInvalidCEP, http.StatusUnprocessableEntity},
		{"CEP não encontrado", `{"cep":"99999999"}`, services.ErrCEPNotFound, http.StatusNotFound},
		{"erro externo", `{"cep":"01001000"}`, errors.New("API indisponível"), http.StatusBadGateway},
		{"JSON inválido", `{"cep":`, nil, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewWeatherHandler(fakeService{
				result: &models.WeatherResponse{TempC: 28.5, TempF: 83.3, TempK: 301.65},
				err:    tt.err,
			})
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))
			rec := httptest.NewRecorder()
			handler.GetWeather(rec, req)
			if rec.Code != tt.want {
				t.Fatalf("status = %d; want %d; body=%s", rec.Code, tt.want, rec.Body.String())
			}
		})
	}
}
