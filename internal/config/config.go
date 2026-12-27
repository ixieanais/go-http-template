// Package config
package config

import (
	"errors"

	"github.com/joho/godotenv"
)

func MustLoad() error {
	if err := godotenv.Load(".env"); err != nil {
		return errors.New(".env file not found")
	}

	return nil
}
