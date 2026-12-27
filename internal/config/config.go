// Package config
package config

import (
	"errors"

	"github.com/joho/godotenv"
)

type Config struct {
	DSN string
}

func MustLoad() error {
	if err := godotenv.Load(".env"); err != nil {
		return errors.New(".env file not found")
	}

	return nil
}
