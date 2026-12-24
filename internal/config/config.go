package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost            string
	DBPort            int
	DBUser            string
	DBPassword        string
	DBName            string
	HTTPPort          int
	NextTakingsPeriod time.Duration
}

func Load() (*Config, error) {

	err := godotenv.Load()

	if err != nil {
		return nil, err
	}

	if err := validateRequiredEnv("DB_HOST", "DB_USER", "DB_PORT", "DB_PASSWORD", "DB_NAME", "HTTP_PORT", "NEXT_TAKINGS_PERIOD"); err != nil {
		return nil, err
	}

	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPortStr := os.Getenv("DB_PORT")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	httpPortStr := os.Getenv("HTTP_PORT")
	nextTakingsPeriodStr := os.Getenv("NEXT_TAKINGS_PERIOD")

	dbPort, err := parsePort(dbPortStr)
	if err != nil {
		return nil, err
	}

	httpPort, err := parsePort(httpPortStr)
	if err != nil {
		return nil, err
	}

	nextTakingsPeriod, err := time.ParseDuration(nextTakingsPeriodStr)
	if err != nil {
		return nil, err
	}
	if nextTakingsPeriod <= 0 {
		return nil, fmt.Errorf("%s must be more 0", nextTakingsPeriod)
	}

	config := Config{
		DBHost:            dbHost,
		DBPort:            dbPort,
		DBUser:            dbUser,
		DBPassword:        dbPassword,
		DBName:            dbName,
		HTTPPort:          httpPort,
		NextTakingsPeriod: nextTakingsPeriod,
	}

	return &config, nil

}

func validateRequiredEnv(namesEnvValue ...string) error {
	for _, name := range namesEnvValue {
		value := os.Getenv(name)
		if value == "" {
			return fmt.Errorf("%s is required", name)
		}
	}

	return nil
}

func parsePort(portStr string) (int, error) {
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return 0, err
	}

	if port <= 0 || port > 65535 {
		return 0, fmt.Errorf("%d must be between 1 and 65535", port)
	}

	return port, nil
}
