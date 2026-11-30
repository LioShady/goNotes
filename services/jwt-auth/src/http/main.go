package main

// http сервер для отладки

import (
	"context"
	"errors"
	"fmt"
	"goNotes/services/jwt-auth/internal/api"
	"goNotes/services/jwt-auth/internal/auth"
	"goNotes/services/jwt-auth/internal/broker"
	"goNotes/services/jwt-auth/internal/config"
	"goNotes/services/jwt-auth/internal/hasher"
	"goNotes/services/jwt-auth/internal/inmem"
	"goNotes/services/jwt-auth/internal/storage"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to open log file: %v\n", err)
		os.Exit(1)
	}
	defer file.Close()

	logger := log.New(file, "APP: ", log.Ldate|log.Ltime|log.Lshortfile)

	cfg, err := config.New()
	if err != nil {
		logger.Fatal(err)
	}

	h := hasher.New(8)

	dbURL := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		cfg.DBUSER,
		cfg.DBPASS,
		cfg.DBHOST,
		cfg.DBPORT,
		cfg.DBNAME,
	)

	db, err := storage.New(dbURL, h, logger)
	if err != nil {
		logger.Fatal(err)
	}
	defer db.Close()

	redisAddr := fmt.Sprintf("%s:%s", cfg.RHOST, cfg.RPORT)

	cache := inmem.New(redisAddr, cfg.RPASS, cfg.RDB, logger)
	if err := cache.Check(context.Background()); err != nil {
		logger.Fatal(err)
	}
	defer cache.Close()

	refreshStore := inmem.NewAuthSessionStore(cache, "auth")

	accessTTL := 15 * time.Minute
	refreshTTL := 30 * 24 * time.Hour

	jwtManager := auth.NewJWTManager(cfg.JWTSECRET, accessTTL)

	publisher, err := broker.NewPublisher(cfg.RabbitURL, cfg.RabbitExchange, logger)
	if err != nil {
		logger.Fatalf("failed to init rabbitmq publisher: %v", err)
	}
	defer publisher.Close()

	authService, err := auth.NewService(
		db,
		refreshStore,
		jwtManager,
		publisher,
		auth.Config{AccessTTL: accessTTL, RefreshTTL: refreshTTL, RefreshPepper: cfg.PEPPERSECRET},
	)
	if err != nil {
		logger.Fatal(err)         
	}

	httpAddr := ":8080"
	if port := os.Getenv("HTTP_PORT"); port != "" {
		httpAddr = ":" + port
	}

	server := api.New(authService, logger, api.Config{
		Addr:              httpAddr,
		RefreshCookieName: "refresh_token",
		RefreshTTL:        refreshTTL,
		CookieSecure:      false,
	})

	logger.Printf("server started on %s", httpAddr)

	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal(err)
	}
}
