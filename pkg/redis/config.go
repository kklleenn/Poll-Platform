package redis

import (
	"os"
	"strconv"
	"time"
)

func LoadConfig() *Config {
	return &Config{
		Host:                    getEnv("REDIS_HOST", "localhost"),
		Port:                    getEnvInt("REDIS_PORT", 6379),
		Password:                getEnv("REDIS_PASSWORD", ""),
		DB:                      getEnvInt("REDIS_DB", 0),
		PoolSize:                getEnvInt("REDIS_POOL_SIZE", 20),
		MinIdleConns:            getEnvInt("REDIS_MIN_IDLE_CONNS", 5),
		ReadTimeout:             getEnvDuration("REDIS_READ_TIMEOUT", 500*time.Millisecond),
		WriteTimeout:            getEnvDuration("REDIS_WRITE_TIMEOUT", 500*time.Millisecond),
		CircuitBreakerThreshold: getEnvInt("CIRCUIT_BREAKER_THRESHOLD", 5),
		CircuitBreakerTimeout:   getEnvDuration("CIRCUIT_BREAKER_TIMEOUT", 30*time.Second),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
