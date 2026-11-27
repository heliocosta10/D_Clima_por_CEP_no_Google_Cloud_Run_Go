package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/models"
	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/services"
)

type WeatherService interface {
	GetWeather(ctx context.Context, cep string) (*models.WeatherResponse, error)
}

type WeatherHandler struct {
	service WeatherService
}

func NewWeatherHandler(service WeatherService) *WeatherHandler {
	return &WeatherHandler{service: service}
}

func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	var request models.WeatherRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, models.ErrorResponse{Message: "invalid zipcode"})
		return
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusUnprocessableEntity, models.ErrorResponse{Message: "invalid zipcode"})
		return
	}

	result, err := h.service.GetWeather(r.Context(), request.CEP)
	switch {
	case errors.Is(err, services.ErrInvalidCEP):
		writeJSON(w, http.StatusUnprocessableEntity, models.ErrorResponse{Message: "invalid zipcode"})
	case errors.Is(err, services.ErrCEPNotFound):
		writeJSON(w, http.StatusNotFound, models.ErrorResponse{Message: "can not find zipcode"})
	case err != nil:
		log.Printf("Erro ao consultar clima: %v", err)
		writeJSON(w, http.StatusBadGateway, models.ErrorResponse{Message: "weather service unavailable"})
	default:
		writeJSON(w, http.StatusOK, result)
	}
}

func (h *WeatherHandler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
