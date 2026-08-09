package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

// ErrZipcodeNotFound é retornado quando o CEP não é encontrado
var ErrZipcodeNotFound = errors.New("can not find zipcode")

type ViaCEPService struct {
	client *http.Client
}

// FlexibleBool aceita true, "true", "1" ou 1 no JSON da ViaCEP
type FlexibleBool bool

func (b *FlexibleBool) UnmarshalJSON(data []byte) error {
	switch string(data) {
	case `true`, `"true"`, `"1"`, `1`:
		*b = true
	case `false`, `"false"`, `"0"`, `0`, `null`:
		*b = false
	default:
		// Qualquer outro valor é tratado como false (CEP encontrado)
		*b = false
	}
	return nil
}

type ViaCEPResponse struct {
	Location string       `json:"localidade"`
	Erro     FlexibleBool `json:"erro"`
}

func NewViaCEPService() *ViaCEPService {
	return &ViaCEPService{
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (s *ViaCEPService) SearchCity(ctx context.Context, cep string) (string, error) {
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(ctx, "busca-cep-viacep")
	defer span.End()

	span.SetAttributes(attribute.String("cep", cep))
	span.SetAttributes(attribute.String("api.externa", "viacep"))

	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("viacep retornou status %d", resp.StatusCode)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", err
	}

	var data ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", err
	}

	// ViaCEP retorna 200 com {"erro": true} para CEP inexistente
	if data.Erro || data.Location == "" {
		span.SetStatus(codes.Error, ErrZipcodeNotFound.Error())
		return "", ErrZipcodeNotFound
	}

	span.SetAttributes(attribute.String("city", data.Location))
	span.SetStatus(codes.Ok, "city encontrada")
	return data.Location, nil
}
