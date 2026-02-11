package config

import (
	"os"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	// Clear relevant env vars to test defaults
	envVars := []string{
		"SERVER_PORT",
		"POSTGRES_HOST", "POSTGRES_PORT", "POSTGRES_USER",
		"POSTGRES_PASSWORD", "POSTGRES_DB", "POSTGRES_SSLMODE",
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB",
	}
	for _, v := range envVars {
		os.Unsetenv(v)
	}

	cfg := Load()

	// Test server defaults
	if cfg.ServerPort != "8080" {
		t.Errorf("Expected ServerPort '8080', got '%s'", cfg.ServerPort)
	}

	// Test PostgreSQL defaults
	if cfg.Postgres.Host != "localhost" {
		t.Errorf("Expected Postgres.Host 'localhost', got '%s'", cfg.Postgres.Host)
	}
	if cfg.Postgres.Port != "5432" {
		t.Errorf("Expected Postgres.Port '5432', got '%s'", cfg.Postgres.Port)
	}
	if cfg.Postgres.User != "blog_admin" {
		t.Errorf("Expected Postgres.User 'blog_admin', got '%s'", cfg.Postgres.User)
	}
	if cfg.Postgres.Password != "blog_password" {
		t.Errorf("Expected Postgres.Password 'blog_password', got '%s'", cfg.Postgres.Password)
	}
	if cfg.Postgres.DB != "blog" {
		t.Errorf("Expected Postgres.DB 'blog', got '%s'", cfg.Postgres.DB)
	}
	if cfg.Postgres.SSLMode != "disable" {
		t.Errorf("Expected Postgres.SSLMode 'disable', got '%s'", cfg.Postgres.SSLMode)
	}

	// Test Redis defaults
	if cfg.Redis.Host != "localhost" {
		t.Errorf("Expected Redis.Host 'localhost', got '%s'", cfg.Redis.Host)
	}
	if cfg.Redis.Port != "6379" {
		t.Errorf("Expected Redis.Port '6379', got '%s'", cfg.Redis.Port)
	}
	if cfg.Redis.Password != "" {
		t.Errorf("Expected Redis.Password '', got '%s'", cfg.Redis.Password)
	}
	if cfg.Redis.DB != 0 {
		t.Errorf("Expected Redis.DB 0, got %d", cfg.Redis.DB)
	}
}

func TestLoad_WithEnvVars(t *testing.T) {
	// Set custom env vars
	os.Setenv("SERVER_PORT", "9000")
	os.Setenv("POSTGRES_HOST", "db.example.com")
	os.Setenv("REDIS_DB", "5")
	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("POSTGRES_HOST")
		os.Unsetenv("REDIS_DB")
	}()

	cfg := Load()

	if cfg.ServerPort != "9000" {
		t.Errorf("Expected ServerPort '9000', got '%s'", cfg.ServerPort)
	}
	if cfg.Postgres.Host != "db.example.com" {
		t.Errorf("Expected Postgres.Host 'db.example.com', got '%s'", cfg.Postgres.Host)
	}
	if cfg.Redis.DB != 5 {
		t.Errorf("Expected Redis.DB 5, got %d", cfg.Redis.DB)
	}
}

func TestPostgresDSN(t *testing.T) {
	cfg := &Config{
		Postgres: PostgresConfig{
			Host:     "localhost",
			Port:     "5432",
			User:     "testuser",
			Password: "testpass",
			DB:       "testdb",
			SSLMode:  "disable",
		},
	}

	expected := "postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable"
	if dsn := cfg.PostgresDSN(); dsn != expected {
		t.Errorf("Expected DSN '%s', got '%s'", expected, dsn)
	}
}

func TestRedisAddr(t *testing.T) {
	cfg := &Config{
		Redis: RedisConfig{
			Host: "localhost",
			Port: "6379",
		},
	}

	expected := "localhost:6379"
	if addr := cfg.RedisAddr(); addr != expected {
		t.Errorf("Expected address '%s', got '%s'", expected, addr)
	}
}

func TestGetEnvInt_InvalidValue(t *testing.T) {
	os.Setenv("TEST_INT", "not-a-number")
	defer os.Unsetenv("TEST_INT")

	result := getEnvInt("TEST_INT", 42)
	if result != 42 {
		t.Errorf("Expected default 42 for invalid int, got %d", result)
	}
}
