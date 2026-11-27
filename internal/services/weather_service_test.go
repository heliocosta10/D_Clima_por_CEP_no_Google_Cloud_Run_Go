package services

import (
	"context"
	"errors"
	"testing"

	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/clients"
	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/models"
)

type fakeAddressProvider struct {
	address *models.Address
	err     error
}

func (f fakeAddressProvider) GetAddress(context.Context, string) (*models.Address, error) {
	return f.address, f.err
}

type fakeWeatherProvider struct {
	weather *models.CurrentWeather
	err     error
}

func (f fakeWeatherProvider) GetCurrentWeather(context.Context, string) (*models.CurrentWeather, error) {
	return f.weather, f.err
}

func TestValidateCEP(t *testing.T) {
	tests := []struct {
		name string
		cep  string
		want bool
	}{
		{"CEP válido", "01001000", true},
		{"CEP curto", "1234567", false},
		{"CEP longo", "123456789", false},
		{"CEP com letras", "01001A00", false},
		{"CEP vazio", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ValidateCEP(tt.cep); got != tt.want {
				t.Fatalf("ValidateCEP(%q) = %v; want %v", tt.cep, got, tt.want)
			}
		})
	}
}

func TestConvertTemperature(t *testing.T) {
	got := ConvertTemperature(28.5)
	if got.TempC != 28.5 || got.TempF != 83.3 || got.TempK != 301.65 {
		t.Fatalf("conversão incorreta: %+v", got)
	}
}

func TestGetWeather(t *testing.T) {
	address := fakeAddressProvider{address: &models.Address{City: "São Paulo", State: "SP"}}
	weather := fakeWeatherProvider{weather: &models.CurrentWeather{TemperatureC: 28.5}}
	service := NewWeatherService(address, weather)

	got, err := service.GetWeather(context.Background(), "01001000")
	if err != nil {
		t.Fatalf("não esperava erro: %v", err)
	}
	if got.TempF != 83.3 || got.TempK != 301.65 {
		t.Fatalf("resposta inesperada: %+v", got)
	}
}

func TestGetWeatherInvalidCEP(t *testing.T) {
	service := NewWeatherService(fakeAddressProvider{}, fakeWeatherProvider{})
	_, err := service.GetWeather(context.Background(), "12A")
	if !errors.Is(err, ErrInvalidCEP) {
		t.Fatalf("esperava ErrInvalidCEP, recebeu %v", err)
	}
}

func TestGetWeatherCEPNotFound(t *testing.T) {
	address := fakeAddressProvider{err: clients.ErrCEPNotFound}
	service := NewWeatherService(address, fakeWeatherProvider{})
	_, err := service.GetWeather(context.Background(), "99999999")
	if !errors.Is(err, ErrCEPNotFound) {
		t.Fatalf("esperava ErrCEPNotFound, recebeu %v", err)
	}
}
