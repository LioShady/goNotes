package main

import (
	"context"
	"fmt"
	notesv1 "goNotes/gen/proto/notes/v1"
	"goNotes/internal/logger"
	"goNotes/services/notes/internal/api"
	"goNotes/services/notes/internal/broker"
	"goNotes/services/notes/internal/config"
	"goNotes/services/notes/internal/inmem"
	"goNotes/services/notes/internal/notes"
	"goNotes/services/notes/internal/storage"
	"net"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	_ = godotenv.Load()

	log, closeLog := logger.New()
	defer closeLog()

	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", cfg.DBUSER, cfg.DBPASS, cfg.DBHOST, cfg.DBPORT, cfg.DBNAME)
	db, err := storage.New(dbURL, "/internal/storage/migrations", log)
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

	noteCache := inmem.NewNoteCache(cache, "notes", cfg.NoteCacheTTL)

	notesService, err := notes.NewService(
		db, noteCache, log,
		notes.Config{DefaultListLimit: 20, MaxListLimit: 100},
	)
	if err != nil {
		log.Fatal(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	rabbitConsumer, err := broker.New(
		cfg.RabbitURL, cfg.RabbitExchange, cfg.RabbitQueue,
		cfg.RabbitDLX, cfg.RabbitDLQ, cfg.RabbitPrefetch,
		notesService, log,
	)
	if err != nil {
		log.Fatalf("failed to init rabbitmq consumer: %v", err)
	}
	defer rabbitConsumer.Close()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				if err := rabbitConsumer.Run(ctx); err != nil {
					log.Printf("rabbitmq consumer stopped with error: %v, retrying in 5s...", err)
					time.Sleep(5 * time.Second)
					rabbitConsumer.Close()
					newConsumer, err := broker.New(cfg.RabbitURL, cfg.RabbitExchange, cfg.RabbitQueue,
						cfg.RabbitDLX, cfg.RabbitDLQ, cfg.RabbitPrefetch,
						notesService, log)
					if err != nil {
						log.Printf("failed to reconnect to rabbitmq: %v", err)
						continue
					}
					rabbitConsumer = newConsumer
				} else {
					return
				}
			}
		}
	}()

	lis, err := net.Listen("tcp", ":"+cfg.GRPCPort)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", cfg.GRPCPort, err)
	}

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(api.LoggingInterceptor(log)),
	)
	reflection.Register(grpcServer)
	notesv1.RegisterNotesServiceServer(grpcServer, api.NewGRPCServer(notesService, log))

	go func() {
		log.Printf("gRPC server started on :%s", cfg.GRPCPort)
		if err := grpcServer.Serve(lis); err != nil {
			log.Fatalf("gRPC server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")
	time.Sleep(2 * time.Second)
	grpcServer.GracefulStop()
	log.Println("shutdown complete")
}
