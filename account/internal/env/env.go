package env

import (
	"os"
	"strconv"
	"time"
)

func GetString(key string, fallback string) string {
	s := os.Getenv(key)
	if s == "" {
		return fallback
	}
	return s
}

func GetInt(key string, fallback int) int {
	s := os.Getenv(key)
	if s == "" {
		return fallback
	}

	i, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return i
}

func GetDuration(key string, fallback time.Duration) time.Duration {
	s := os.Getenv(key)
	if s == "" {
		return fallback
	}

	dur, err := time.ParseDuration(s)
	if err != nil {
		return fallback
	}
	return dur
}
