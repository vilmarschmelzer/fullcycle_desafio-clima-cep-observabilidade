package main

import (
	"log"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-a/config"
	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-a/handlers"
	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-a/services"
	"github.com/vilmarschmelzer/fullcycle_desafio-climate-cep-observabilidade/service-a/telemetry"
)

func main() {
	// Carrega configurações
	cfg := config.Load()

	// Inicializa OpenTelemetry
	tp, err := telemetry.InitOTel("service-a")
	if err != nil {
		log.Fatalf("Erro ao inicializar OpenTelemetry: %v", err)
	}
	defer telemetry.Shutdown(tp)

	// Cria serviços e handlers
	climateService := services.NewClimateService(cfg.ServiceBURL)
	cepHandler := handlers.NewCEPHandler(climateService)

	// Registra a rota com instrumentação automática
	mux := http.NewServeMux()
	mux.Handle("/", otelhttp.NewHandler(
		http.HandlerFunc(cepHandler.Handle),
		"service-a-request",
	))

	log.Printf("Serviço A rodando na porta %s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, mux))
}
