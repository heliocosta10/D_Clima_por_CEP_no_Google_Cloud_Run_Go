package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/clients"
	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/handlers"
	"github.com/heliocosta10/clima-por-cep-cloud-run/internal/services"
)

func main() {
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		log.Fatal("A variável WEATHER_API_KEY não foi definida")
	}

	viaCEP := clients.NewViaCEPClient(5 * time.Second)
	weather := clients.NewWeatherAPIClient(apiKey, 10*time.Second)
	service := services.NewWeatherService(viaCEP, weather)
	handler := handlers.NewWeatherHandler(service)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /", handler.GetWeather)
	mux.HandleFunc("GET /health", handler.Health)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("Servidor iniciado na porta %s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
