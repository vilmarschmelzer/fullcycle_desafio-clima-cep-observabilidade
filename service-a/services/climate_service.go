package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
)

type ClimateService struct {
	serviceBURL string
	client      *http.Client
}

type ClimateResponse struct {
	City  string  `json:"city"`
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func NewClimateService(url string) *ClimateService {
	return &ClimateService{
		serviceBURL: url,
		client:      &http.Client{},
	}
}

// SeachClimate encaminha o CEP para o Serviço B propagando o trace context
func (s *ClimateService) SeachClimate(ctx context.Context, cep string) (*ClimateResponse, int, error) {
	tracer := otel.Tracer("service-a")
	ctx, span := tracer.Start(ctx, "consulta-climate-service-b")
	defer span.End()

	// Monta o payload
	payload := map[string]string{"cep": cep}
	body, _ := json.Marshal(payload)

	// Cria a requisição
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		s.serviceBURL+"/climate", bytes.NewBuffer(body))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")

	// Propaga o contexto do trace via headers
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	// Executa a requisição
	resp, err := s.client.Do(req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, 0, err
	}
	defer resp.Body.Close()

	// Lê a resposta
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, 0, err
	}

	// Verifica status code
	if resp.StatusCode != http.StatusOK {
		span.SetStatus(codes.Error, fmt.Sprintf("Serviço B retornou: %d", resp.StatusCode))
		return nil, resp.StatusCode, fmt.Errorf("serviço B retornou status %d: %s", resp.StatusCode, string(respBody))
	}

	// Decodifica a resposta
	var climate ClimateResponse
	if err := json.Unmarshal(respBody, &climate); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, 0, err
	}

	span.SetStatus(codes.Ok, "consulta bem-sucedida")
	return &climate, http.StatusOK, nil
}
