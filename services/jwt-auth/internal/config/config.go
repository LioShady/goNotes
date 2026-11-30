package config

import (
	"encoding/base64"
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	// PostgreSQL
	DBNAME string
	DBPASS string
	DBHOST string
	DBPORT string
	DBUSER string

	// Redis
	RPORT string
	RHOST string
	RPASS string
	RDB   int

	// JWT
	JWTSECRET    []byte
	PEPPERSECRET []byte

	// RabbitMQ
	RabbitURL      string
	RabbitExchange string

	// gRPC
	GRPCPort string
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

	JWTSECRET, err := getEnvBase64("JWT_SECRET_B64")
	if err != nil {
		return nil, err
	}
	PEPPERSECRET, err := getEnvBase64("PEPPER_SECRET_B64")
	if err != nil {
		return nil, err
	}

	// RabbitMQ
	RabbitURL, err := getEnvString("RABBIT_URL")
	if err != nil {
		return nil, err
	}
	RabbitExchange, err := getEnvString("RABBIT_EXCHANGE")
	if err != nil {
		return nil, err
	}

	// gRPC
	GRPCPort, err := getEnvString("GRPC_PORT")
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
		JWTSECRET:      JWTSECRET,
		PEPPERSECRET:   PEPPERSECRET,
		RabbitURL:      RabbitURL,
		RabbitExchange: RabbitExchange,
		GRPCPort:       GRPCPort,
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

func getEnvBase64(key string) ([]byte, error) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		secret, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", key, err)
		}

		if len(secret) < 32 {
			return nil, fmt.Errorf("%s must be at least 32 bytes", key)
		}
		return secret, nil
	}
	return nil, fmt.Errorf("%s is required", key)
}
