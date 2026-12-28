package config

import (
	"fmt"
	"os"
	"strconv"
)

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

func envIntOrDefault(key string, fallback int) (result int, err error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	result, err = strconv.Atoi(value)
	if err != nil {
		err = fmt.Errorf("parse %s: %w", key, err)
	}

	return
}
