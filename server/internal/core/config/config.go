package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Server ServerConfig
	DB     DBConfig
	OAuth  OAuthConfig
	Logger LoggerConfig
}

type ServerConfig struct {
	Port            string
	ShutdownTimeout time.Duration
}

type DBConfig struct {
	DSN             string
	OpTimeout       time.Duration
	MaxConnLifetime time.Duration
	MaxConns        int
	MinConns        int
}

type OAuthConfig struct {
	FrontendURL string
	Google      GoogleOAuthConfig
}

type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
}

type LoggerConfig struct {
	Level      string
	FilePath   string
	MaxSizeMB  int
	MaxBackups int
	MaxAgeDays int
	Compress   bool
}

func NewConfig() (*Config, error) {
	dsn := strings.TrimSpace(os.Getenv("DB_DSN"))
	if dsn == "" {
		return nil, fmt.Errorf("DB_DSN environment variable is required")
	}

	frontendURL := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
	if frontendURL == "" {
		return nil, fmt.Errorf("FRONTEND_URL environment variable is required")
	}

	opTimeout, err := envDurationOrDefault("DB_OP_TIMEOUT", 5*time.Second)
	if err != nil {
		return nil, err
	}
	if opTimeout <= 0 {
		return nil, fmt.Errorf("DB_OP_TIMEOUT must be greater than 0")
	}

	maxConnLifetime, err := envDurationOrDefault("DB_MAX_CONN_LIFETIME", 3*time.Minute)
	if err != nil {
		return nil, err
	}
	if maxConnLifetime <= 0 {
		return nil, fmt.Errorf("DB_MAX_CONN_LIFETIME must be greater than 0")
	}

	maxConns, err := envIntOrDefault("DB_MAX_CONNS", 10)
	if err != nil {
		return nil, err
	}
	if maxConns <= 0 {
		return nil, fmt.Errorf("DB_MAX_CONNS must be greater than 0")
	}

	minConns, err := envIntOrDefault("DB_MIN_CONNS", 2)
	if err != nil {
		return nil, err
	}
	if minConns < 0 {
		return nil, fmt.Errorf("DB_MIN_CONNS must be non-negative")
	}
	if minConns > maxConns {
		return nil, fmt.Errorf("DB_MIN_CONNS (%d) cannot exceed DB_MAX_CONNS (%d)", minConns, maxConns)
	}

	return &Config{
		Server: ServerConfig{
			Port:            envOrDefault("SERVER_PORT", "5301"),
			ShutdownTimeout: 10 * time.Second,
		},
		DB: DBConfig{
			DSN:             dsn,
			OpTimeout:       opTimeout,
			MaxConnLifetime: maxConnLifetime,
			MaxConns:        maxConns,
			MinConns:        minConns,
		},
		OAuth: OAuthConfig{
			FrontendURL: frontendURL,
			Google: GoogleOAuthConfig{
				ClientID:     os.Getenv("GOOGLE_OAUTH_CLIENT_ID"),
				ClientSecret: os.Getenv("GOOGLE_OAUTH_CLIENT_SECRET"),
			},
		},
		Logger: LoggerConfig{
			Level:      envOrDefault("LOG_LEVEL", "info"),
			FilePath:   envOrDefault("LOG_FILE", "/var/log/nodero/server.log"),
			MaxSizeMB:  100,
			MaxBackups: 7,
			MaxAgeDays: 7,
			Compress:   true,
		},
	}, nil
}

func NewConfigMust() *Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(fmt.Errorf("load config: %w", err))
	}

	return cfg
}

func envOrDefault(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envIntOrDefault(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return v, nil
}

func envDurationOrDefault(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}

	v, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	return v, nil
}
