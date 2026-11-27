package models

type WeatherResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

type WeatherRequest struct {
	CEP string `json:"cep"`
}

type ErrorResponse struct {
	Message string `json:"message"`
}

type Address struct {
	City     string `json:"localidade"`
	State    string `json:"uf"`
	CEPError string `json:"erro"`
}

type CurrentWeather struct {
	TemperatureC float64 `json:"temp_c"`
}
