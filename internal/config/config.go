package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	NewRelic NewRelicConfig
	Database DatabaseConfig
	Scheduler SchedulerConfig
	API      APIConfig
}

type NewRelicConfig struct {
	APIKey    string
	AccountID string
	BaseURL   string
}

type DatabaseConfig struct {
	APIEndpoint string
	APIKey      string
	Timeout     time.Duration
}

type SchedulerConfig struct {
	Interval time.Duration
	CronExpr string
}

type APIConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

func Load() (*Config, error) {
	config := &Config{
		NewRelic: NewRelicConfig{
			APIKey:    getEnv("NEWRELIC_API_KEY", ""),
			AccountID: getEnv("NEWRELIC_ACCOUNT_ID", ""),
			BaseURL:   getEnv("NEWRELIC_BASE_URL", "https://api.newrelic.com"),
		},
		Database: DatabaseConfig{
			APIEndpoint: getEnv("DATABASE_API_ENDPOINT", ""),
			APIKey:      getEnv("DATABASE_API_KEY", ""),
			Timeout:     getDurationEnv("DATABASE_TIMEOUT", 30*time.Second),
		},
		Scheduler: SchedulerConfig{
			Interval: getDurationEnv("SCHEDULER_INTERVAL", 5*time.Minute),
			CronExpr: getEnv("SCHEDULER_CRON", "*/5 * * * *"), // Cada 5 minutos
		},
		API: APIConfig{
			Port:         getEnv("PORT", "8080"),
			ReadTimeout:  getDurationEnv("READ_TIMEOUT", 10*time.Second),
			WriteTimeout: getDurationEnv("WRITE_TIMEOUT", 10*time.Second),
		},
	}

	return config, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}