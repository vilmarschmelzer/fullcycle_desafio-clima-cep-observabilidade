package main

import (
	"log"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-b/config"
	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-b/handlers"
	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-b/services"
	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-b/telemetry"
)

func main() {
	// Carrega configurações
	cfg := config.Load()

	// Inicializa OpenTelemetry
	tp, err := telemetry.InitOTel("service-b")
	if err != nil {
		log.Fatalf("Erro ao inicializar OpenTelemetry: %v", err)
	}
	defer telemetry.Shutdown(tp)

	// Cria serviços e handlers
	viaCEPService := services.NewViaCEPService()
	weatherService := services.NewWeatherService(cfg.WeatherAPIKey)
	climateHandler := handlers.NewClimateHandler(viaCEPService, weatherService)

	// Registra a rota com instrumentação automática
	mux := http.NewServeMux()
	mux.Handle("/climate", otelhttp.NewHandler(
		http.HandlerFunc(climateHandler.Handle),
		"service-b-request",
	))

	log.Printf("Serviço B rodando na porta %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
