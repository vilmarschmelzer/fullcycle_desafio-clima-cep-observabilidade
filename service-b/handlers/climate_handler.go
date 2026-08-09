package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"

	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-b/services"
)

type ClimateHandler struct {
	viaCEP  *services.ViaCEPService
	weather *services.WeatherService
}

type CEPRequest struct {
	CEP string `json:"cep"`
}

type ClimateResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func NewClimateHandler(viaCEP *services.ViaCEPService, weather *services.WeatherService) *ClimateHandler {
	return &ClimateHandler{
		viaCEP:  viaCEP,
		weather: weather,
	}
}

// Handle processa a requisição de climate
func (h *ClimateHandler) Handle(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(r.Context(), "handle-request-service-b")
	defer span.End()

	// Decodifica o payload
	var req CEPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.SetStatus(codes.Error, "payload inválido")
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Valida o CEP
	if len(req.CEP) != 8 {
		span.SetStatus(codes.Error, "CEP inválido")
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Busca a cidade via ViaCEP
	city, err := h.viaCEP.SearchCity(ctx, req.CEP)
	if err != nil {
		if errors.Is(err, services.ErrZipcodeNotFound) {
			span.SetStatus(codes.Error, "CEP não encontrado")
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		}
		span.SetStatus(codes.Error, err.Error())
		http.Error(w, "erro ao search city", http.StatusInternalServerError)
		return
	}

	// Busca a temperatura via WeatherAPI
	tempC, err := h.weather.SearchTemperature(ctx, city)
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
		http.Error(w, "erro ao search temperature", http.StatusInternalServerError)
		return
	}

	// Converte as temperaturas
	tempC, tempF, tempK := services.ConvertTemperatures(tempC)

	// Monta a resposta
	response := ClimateResponse{
		City:  city,
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	}

	span.SetStatus(codes.Ok, "requisição processada com sucesso")

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
