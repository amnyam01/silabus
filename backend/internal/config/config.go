package config

import (
	"errors"
	"net"
	"os"
	"strconv"
)

type Config struct {
	ListenAddress string
	DatabaseURL   string
	Keycloak      *Keycloak
}

func Load() (Config, error) {
	portValue := os.Getenv("SERVER_PORT")
	port, err := strconv.ParseUint(portValue, 10, 16)
	if err != nil || port == 0 {
		return Config{}, errors.New("SERVER_PORT must be a valid TCP port")
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	keycloak, err := loadKeycloak()
	if err != nil {
		return Config{}, err
	}

	return Config{
		ListenAddress: net.JoinHostPort("", strconv.FormatUint(port, 10)),
		DatabaseURL:   databaseURL,
		Keycloak:      keycloak,
	}, nil
}
