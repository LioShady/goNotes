package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	DBNAME string
	DBPASS string
	DBHOST string
	DBPORT string
	DBUSER string

	RPORT string
	RHOST string
	RPASS string
	RDB   int

	RabbitURL      string
	RabbitExchange string
	RabbitQueue    string
	RabbitDLQ      string
	RabbitDLX      string
	RabbitPrefetch int

	GRPCPort string

	NoteCacheTTL time.Duration
}

func New() (*Config, error) {
	DBNAME, err := getEnvString("DB_NAME")
	if err != nil {
		return nil, err
	}
	DBPASS, err := getEnvString("DB_PASSWORD")
	if err != nil {
		return nil, err
	}
	DBHOST, err := getEnvString("DB_HOST")
	if err != nil {
		return nil, err
	}
	DBPORT, err := getEnvString("DB_PORT")
	if err != nil {
		return nil, err
	}
	DBUSER, err := getEnvString("DB_USER")
	if err != nil {
		return nil, err
	}

	RPORT, err := getEnvString("REDIS_PORT")
	if err != nil {
		return nil, err
	}
	RHOST, err := getEnvString("REDIS_HOST")
	if err != nil {
		return nil, err
	}
	RPASS, err := getEnvString("REDIS_PASSWORD")
	if err != nil {
		return nil, err
	}
	RDB, err := getEnvInt("REDIS_DB")
	if err != nil {
		return nil, err
	}

	RabbitURL, err := getEnvString("RABBIT_URL")
	if err != nil {
		return nil, err
	}
	RabbitExchange, err := getEnvString("RABBIT_EXCHANGE")
	if err != nil {
		return nil, err
	}
	RabbitQueue, err := getEnvString("RABBIT_QUEUE")
	if err != nil {
		return nil, err
	}
	RabbitDLQ, err := getEnvString("RABBIT_DLQ")
	if err != nil {
		return nil, err
	}
	RabbitDLX, err := getEnvString("RABBIT_DLX")
	if err != nil {
		return nil, err
	}
	RabbitPrefetch, err := getEnvInt("RABBIT_PREFETCH")
	if err != nil {
		return nil, err
	}

	GRPCPort, err := getEnvString("GRPC_PORT")
	if err != nil {
		return nil, err
	}

	NoteCacheTTL, err := getEnvDuration("NOTE_CACHE_TTL")
	if err != nil {
		return nil, err
	}

	return &Config{
		DBNAME:         DBNAME,
		DBPASS:         DBPASS,
		DBHOST:         DBHOST,
		DBPORT:         DBPORT,
		DBUSER:         DBUSER,
		RPORT:          RPORT,
		RHOST:          RHOST,
		RPASS:          RPASS,
		RDB:            RDB,
		RabbitURL:      RabbitURL,
		RabbitExchange: RabbitExchange,
		RabbitQueue:    RabbitQueue,
		RabbitDLQ:      RabbitDLQ,
		RabbitDLX:      RabbitDLX,
		RabbitPrefetch: RabbitPrefetch,
		GRPCPort:       GRPCPort,
		NoteCacheTTL:   NoteCacheTTL,
	}, nil
}

func getEnvString(key string) (string, error) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value, nil
	}
	return "", fmt.Errorf("%s is required", key)
}

func getEnvInt(key string) (int, error) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		v, err := strconv.Atoi(value)
		if err != nil {
			return 0, err
		}
		return v, nil
	}
	return 0, fmt.Errorf("%s is required", key)
}

func getEnvDuration(key string) (time.Duration, error) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		v, err := time.ParseDuration(value)
		if err != nil {
			return 0, fmt.Errorf("parse %s: %w", key, err)
		}
		if v <= 0 {
			return 0, fmt.Errorf("%s must be positive", key)
		}
		return v, nil
	}
	return 0, fmt.Errorf("%s is required", key)
}
