package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr, DatabaseURL, LogLevel string
	WorkerCount                 int
	PollInterval, HTTPTimeout   time.Duration
	MaxBody                     int64
}

func Load() Config {
	return Config{
		Addr:         env("APP_ADDR", ":8080"),
		DatabaseURL:  env("DATABASE_URL", "postgres://hookrelay:hookrelay@localhost:5432/hookrelay?sslmode=disable"),
		LogLevel:     env("LOG_LEVEL", "debug"),
		WorkerCount:  envInt("WORKER_COUNT", 5),
		PollInterval: envDuration("WORKER_POLL_INTERVAL", time.Second),
		HTTPTimeout:  envDuration("HTTP_TIMEOUT", 10*time.Second),
		MaxBody:      int64(envInt("MAX_REQUEST_BODY", 1<<20)),
	}
}
func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func envInt(k string, d int) int {
	v, e := strconv.Atoi(os.Getenv(k))
	if e != nil || v <= 0 {
		return d
	}
	return v
}
func envDuration(k string, d time.Duration) time.Duration {
	v, e := time.ParseDuration(os.Getenv(k))
	if e != nil || v <= 0 {
		return d
	}
	return v
}
