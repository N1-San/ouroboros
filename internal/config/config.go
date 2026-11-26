package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr        string
	LogLevel        slog.Level
	ShutdownTimeout time.Duration
	Database        DatabaseSettings
}

type DatabaseConfig struct {
	Host     string
	Port     int
	Name     string
	User     string
	Password string
}

type DatabaseSettings struct {
	NodeA DatabaseConfig
	NodeB DatabaseConfig

	ConnectTimeout  time.Duration
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func Load() (Config, error) {
	port, err := strconv.Atoi(env("PORT", "8080"))
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT must be a valid port between 1 and 65535")
	}

	logLevel, err := parseLogLevel(env("LOG_LEVEL", "info"))
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := time.ParseDuration(env("SHUTDOWN_TIMEOUT", "10s"))
	if err != nil || shutdownTimeout <= 0 {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT must be a positive duration")
	}

	database, err := loadDatabaseSettings()
	if err != nil {
		return Config{}, fmt.Errorf("load database configuration: %w", err)
	}

	return Config{
		HTTPAddr:        fmt.Sprintf(":%d", port),
		LogLevel:        logLevel,
		ShutdownTimeout: shutdownTimeout,
		Database:        database,
	}, nil
}

func env(key, fallback string) string {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}

	return strings.TrimSpace(value)
}

func parseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(value) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf(
			"invalid LOG_LEVEL %q: expected debug, info, warn, or error",
			value,
		)
	}
}

func loadDatabaseSettings() (DatabaseSettings, error) {
	nodeA, err := loadDatabaseConfig("DB_A", "ouroboros_a", 3307)
	if err != nil {
		return DatabaseSettings{}, fmt.Errorf("node A: %w", err)
	}

	nodeB, err := loadDatabaseConfig("DB_B", "ouroboros_b", 3308)
	if err != nil {
		return DatabaseSettings{}, fmt.Errorf("node B: %w", err)
	}

	connectTimeout, err := time.ParseDuration(env("DB_CONNECT_TIMEOUT", "5s"))
	if err != nil || connectTimeout <= 0 {
		return DatabaseSettings{}, fmt.Errorf("DB_CONNECT_TIMEOUT must be a positive duration")
	}

	maxOpen, err := strconv.Atoi(env("DB_MAX_OPEN_CONNS", "5"))
	if err != nil || maxOpen < 1 {
		return DatabaseSettings{}, fmt.Errorf("DB_MAX_OPEN_CONNS must be a positive integer")
	}

	maxIdle, err := strconv.Atoi(env("DB_MAX_IDLE_CONNS", "2"))
	if err != nil || maxIdle < 0 || maxIdle > maxOpen {
		return DatabaseSettings{}, fmt.Errorf("DB_MAX_IDLE_CONNS must be between 0 and DB_MAX_OPEN_CONNS")
	}

	maxLifetime, err := time.ParseDuration(env("DB_CONN_MAX_LIFETIME", "5m"))
	if err != nil || maxLifetime <= 0 {
		return DatabaseSettings{}, fmt.Errorf("DB_CONN_MAX_LIFETIME must be a positive duration")
	}

	return DatabaseSettings{
		NodeA:           nodeA,
		NodeB:           nodeB,
		ConnectTimeout:  connectTimeout,
		MaxOpenConns:    maxOpen,
		MaxIdleConns:    maxIdle,
		ConnMaxLifetime: maxLifetime,
	}, nil
}

func loadDatabaseConfig(prefix, defaultName string, defaultPort int) (DatabaseConfig, error) {
	port, err := strconv.Atoi(env(prefix+"_PORT", strconv.Itoa(defaultPort)))
	if err != nil || port < 1 || port > 65535 {
		return DatabaseConfig{}, fmt.Errorf("%s_PORT must be between 1 and 65535", prefix)
	}

	host := env(prefix+"_HOST", "127.0.0.1")
	name := env(prefix+"_NAME", defaultName)
	user := env(prefix+"_USER", "")
	password := env(prefix+"_PASSWORD", "")

	if user == "" {
		return DatabaseConfig{}, fmt.Errorf("%s_USER is required", prefix)
	}

	if password == "" {
		return DatabaseConfig{}, fmt.Errorf("%s_PASSWORD is required", prefix)
	}

	return DatabaseConfig{
		Host:     host,
		Port:     port,
		Name:     name,
		User:     user,
		Password: password,
	}, nil
}
