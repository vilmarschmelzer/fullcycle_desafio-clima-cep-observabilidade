package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"

	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-a/services"
)

type CEPHandler struct {
	climateService *services.ClimateService
}

type CEPRequest struct {
	CEP string `json:"cep"`
}

func NewCEPHandler(climateService *services.ClimateService) *CEPHandler {
	return &CEPHandler{climateService: climateService}
}

// Handle é o handler principal do Serviço A
func (h *CEPHandler) Handle(w http.ResponseWriter, r *http.Request) {
	tracer := otel.Tracer("service-a")
	ctx, span := tracer.Start(r.Context(), "handle-request-service-a")
	defer span.End()

	// Decodifica o payload
	var req CEPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.SetStatus(codes.Error, "payload inválido")
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Valida o CEP: deve ser string com exatamente 8 dígitos
	if !validateCEP(req.CEP) {
		span.SetStatus(codes.Error, "CEP inválido")
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
		return
	}

	// Encaminha para o Serviço B
	climate, statusCode, err := h.climateService.SeachClimate(ctx, req.CEP)
	if err != nil {
		switch statusCode {
		case http.StatusNotFound:
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		case http.StatusUnprocessableEntity:
			http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity)
			return
		}
		span.SetStatus(codes.Error, err.Error())
		http.Error(w, "erro interno", http.StatusInternalServerError)
		return
	}

	// Retorna sucesso
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(climate)
}

// validateCEP verifica se o CEP tem exatamente 8 dígitos
func validateCEP(cep string) bool {
	if len(cep) != 8 {
		return false
	}
	re := regexp.MustCompile(`^[0-9]{8}$`)
	return re.MatchString(cep)
}
