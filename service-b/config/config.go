package config

import "os"

type Config struct {
	Port          string
	WeatherAPIKey string
}

func Load() *Config {
	return &Config{
		Port:          getEnv("PORT", "8081"),
		WeatherAPIKey: getEnv("WEATHER_API_KEY", ""),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
