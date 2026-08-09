package config

import "os"

type Config struct {
	Port        string
	ServiceBURL string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		ServiceBURL: getEnv("SERVICO_B_URL", "http://localhost:8081"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
