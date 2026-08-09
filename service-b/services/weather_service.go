package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
)

type WeatherService struct {
	client *http.Client
	apiKey string
}

type WeatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

func NewWeatherService(apiKey string) *WeatherService {
	return &WeatherService{
		client: &http.Client{Timeout: 10 * time.Second},
		apiKey: apiKey,
	}
}

// SearchTemperature consulta a WeatherAPI para obter a temperature em Celsius
func (s *WeatherService) SearchTemperature(ctx context.Context, city string) (float64, error) {
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(ctx, "busca-temperature-weatherapi")
	defer span.End()

	// Adiciona atributos ao span
	span.SetAttributes(attribute.String("city", city))
	span.SetAttributes(attribute.String("api.externa", "weatherapi"))

	url := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%s&q=%s&aqi=no",
		s.apiKey, city)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return 0, err
	}

	resp, err := s.client.Do(req)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err := fmt.Errorf("weatherapi retornou status %d", resp.StatusCode)
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return 0, err
	}

	var data WeatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return 0, err
	}

	span.SetAttributes(attribute.Float64("temperature_c", data.Current.TempC))
	span.SetStatus(codes.Ok, "temperature obtida")
	return data.Current.TempC, nil
}

// ConvertTemperatures converte Celsius para Fahrenheit e Kelvin
func ConvertTemperatures(tempC float64) (float64, float64, float64) {
	tempF := tempC*1.8 + 32
	tempK := tempC + 273
	return tempC, tempF, tempK
}
