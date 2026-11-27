package services

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/clients"
	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/models"
)

var cepPattern = regexp.MustCompile(`^\d{8}$`)

type AddressProvider interface {
	GetAddress(ctx context.Context, cep string) (*models.Address, error)
}

type WeatherProvider interface {
	GetCurrentWeather(ctx context.Context, location string) (*models.CurrentWeather, error)
}

type WeatherService struct {
	addressProvider AddressProvider
	weatherProvider WeatherProvider
}

func NewWeatherService(address AddressProvider, weather WeatherProvider) *WeatherService {
	return &WeatherService{
		addressProvider: address,
		weatherProvider: weather,
	}
}

func ValidateCEP(cep string) bool {
	return cepPattern.MatchString(cep)
}

func ConvertTemperature(celsius float64) models.WeatherResponse {
	return models.WeatherResponse{
		TempC: round(celsius),
		TempF: round(celsius*1.8 + 32),
		TempK: round(celsius + 273.15),
	}
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}

func (s *WeatherService) GetWeather(ctx context.Context, cep string) (*models.WeatherResponse, error) {
	cep = strings.TrimSpace(cep)
	if !ValidateCEP(cep) {
		return nil, ErrInvalidCEP
	}

	address, err := s.addressProvider.GetAddress(ctx, cep)
	if err != nil {
		if err == clients.ErrCEPNotFound {
			return nil, ErrCEPNotFound
		}
		return nil, fmt.Errorf("buscar endereço: %w", err)
	}

	location := fmt.Sprintf("%s,%s,Brazil", address.City, address.State)
	current, err := s.weatherProvider.GetCurrentWeather(ctx, location)
	if err != nil {
		return nil, fmt.Errorf("buscar temperatura: %w", err)
	}

	result := ConvertTemperature(current.TemperatureC)
	return &result, nil
}
