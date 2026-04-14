package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds all application configuration.
type Config struct {
	// YashanDB connection
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBDatabase string

	// Connection pool
	MaxOpenConns int
	MaxIdleConns int

	// Server
	ServerPort int
}

// DSN returns the ODBC connection string for YashanDB.
// Format: DRIVER={YashanDB};SERVER=host;PORT=port;UID=user;PWD=password
func (c Config) DSN() string {
	return fmt.Sprintf("DRIVER={YashanDB};SERVER=%s;PORT=%d;UID=%s;PWD=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword)
}

// Load reads configuration from environment variables, falling back to defaults.
// Callers should load .env before this if desired.
func Load() Config {
	return Config{
		DBHost:       getEnv("YASDB_HOST", "127.0.0.1"),
		DBPort:       getEnvInt("YASDB_PORT", 1688),
		DBUser:       getEnv("YASDB_USER", "sys"),
		DBPassword:   getEnv("YASDB_PASSWORD", ""),
		DBDatabase:   getEnv("YASDB_DATABASE", "yashandb"),
		MaxOpenConns: getEnvInt("YASDB_MAX_OPEN_CONNS", 50),
		MaxIdleConns: getEnvInt("YASDB_MAX_IDLE_CONNS", 10),
		ServerPort:   getEnvInt("SERVER_PORT", 8080),
	}
}

// Validate checks that required config values are present.
func (c Config) Validate() error {
	var errs []string
	if c.DBHost == "" {
		errs = append(errs, "YASDB_HOST is required")
	}
	if c.DBPort <= 0 || c.DBPort > 65535 {
		errs = append(errs, "YASDB_PORT must be between 1 and 65535")
	}
	if c.DBUser == "" {
		errs = append(errs, "YASDB_USER is required")
	}
	if c.DBPassword == "" {
		errs = append(errs, "YASDB_PASSWORD is required")
	}
	if len(errs) > 0 {
		return fmt.Errorf("config validation failed: %s", strings.Join(errs, "; "))
	}
	return nil
}

// LoadEnvFile reads a .env file and sets environment variables.
// Lines starting with # are comments. Empty lines are skipped.
func LoadEnvFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading .env file: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])
		// Only set if not already defined in environment
		if os.Getenv(key) == "" {
			os.Setenv(key, val)
		}
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
