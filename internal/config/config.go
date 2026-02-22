package config

import (
	"os"
	"strconv"
	"time"
)

// LockingStrategy defines which concurrency control to use
type LockingStrategy string

const (
	LockingPessimistic LockingStrategy = "pessimistic"
	LockingOptimistic  LockingStrategy = "optimistic"
)

// Config holds all application configuration
type Config struct {
	// Server
	ServerPort         string
	ServerReadTimeout  time.Duration
	ServerWriteTimeout time.Duration

	// Database
	DatabaseURL    string
	DBMaxOpenConns int
	DBMaxIdleConns int
	DBConnMaxLife  time.Duration

	// Concurrency Control (DDIA Ch. 7)
	LockingStrategy LockingStrategy
	AppEnvMode      string // "pessimistic" or "optimistic"

	// Metrics
	MetricsEnabled bool
}

// Load reads configuration from environment variables with sensible defaults
func Load() *Config {
	return &Config{
		// Server
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		ServerReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", 15*time.Second),
		ServerWriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", 15*time.Second),

		// Database
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://swifttick:swifttick_secret@localhost:5433/swifttick?sslmode=disable"),
		DBMaxOpenConns: getIntEnv("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns: getIntEnv("DB_MAX_IDLE_CONNS", 5),
		DBConnMaxLife:  getDurationEnv("DB_CONN_MAX_LIFE", 5*time.Minute),

		// Concurrency Control - Toggle between strategies for comparison
		LockingStrategy: LockingStrategy(getEnv("LOCKING_STRATEGY", string(LockingOptimistic))),
		AppEnvMode:      getEnv("APP_ENV_MODE", "optimistic"),

		// Metrics
		MetricsEnabled: getBoolEnv("METRICS_ENABLED", true),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value, exists := os.LookupEnv(key); exists {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value, exists := os.LookupEnv(key); exists {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return defaultValue
}
