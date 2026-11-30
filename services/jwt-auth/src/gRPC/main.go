package main

import (
	"context"
	"fmt"
	authv1 "goNotes/gen/proto/auth/v1"
	"goNotes/internal/logger"
	"goNotes/services/jwt-auth/internal/api"
	"goNotes/services/jwt-auth/internal/auth"
	"goNotes/services/jwt-auth/internal/broker"
	"goNotes/services/jwt-auth/internal/config"
	"goNotes/services/jwt-auth/internal/hasher"
	"goNotes/services/jwt-auth/internal/inmem"
	"goNotes/services/jwt-auth/internal/storage"
	"net"
	"time"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	_ = godotenv.Load()

	log, closeLog := logger.New()
	defer closeLog()

	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	h := hasher.New(8)
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", cfg.DBUSER, cfg.DBPASS, cfg.DBHOST, cfg.DBPORT, cfg.DBNAME)
	db, err := storage.New(dbURL, "/internal/storage/migrations", h, log)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	redisAddr := fmt.Sprintf("%s:%s", cfg.RHOST, cfg.RPORT)
	cache := inmem.New(redisAddr, cfg.RPASS, cfg.RDB, log)
	if err := cache.Check(context.Background()); err != nil {
		log.Fatal(err)
	}
	defer cache.Close()

	publisher, err := broker.NewPublisher(cfg.RabbitURL, cfg.RabbitExchange, log)
	if err != nil {
		log.Fatalf("failed to init rabbitmq publisher: %v", err)
	}
	defer publisher.Close()

	refreshStore := inmem.NewAuthSessionStore(cache, "auth")
	accessTTL := 15 * time.Minute
	refreshTTL := 30 * 24 * time.Hour
	jwtManager := auth.NewJWTManager(cfg.JWTSECRET, accessTTL)

	authService, err := auth.NewService(
		db, refreshStore, jwtManager, publisher,
		auth.Config{
			AccessTTL:     accessTTL,
			RefreshTTL:    refreshTTL,
			RefreshPepper: cfg.PEPPERSECRET,
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	grpcPort := cfg.GRPCPort

	lis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", grpcPort, err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(api.LoggingInterceptor(log)),
	)

	authv1.RegisterAuthServiceServer(grpcServer, api.NewGRPCServer(authService, log))

	log.Printf("gRPC server started on :%s", grpcPort)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("gRPC server failed: %v", err)
	}
}
