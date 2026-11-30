package main

import (
	"context"
	"errors"
	"goNotes/internal/logger"
	"goNotes/services/api-gateway/internal/clients"
	"goNotes/services/api-gateway/internal/config"
	"goNotes/services/api-gateway/internal/handlers"
	"goNotes/services/api-gateway/internal/middleware"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	log, closeLog := logger.New()
	defer closeLog()

	cfg, err := config.New()
	if err != nil {
		log.Fatal(err)
	}

	authClient, err := clients.NewAuthClient(cfg.AuthAddr)
	if err != nil {
		log.Fatalf("failed to init auth client: %v", err)
	}
	notesClient, err := clients.NewNotesClient(cfg.NotesAddr)
	if err != nil {
		log.Fatalf("failed to init notes client: %v", err)
	}

	authHandler := handlers.NewAuthHandler(authClient, log)
	notesHandler := handlers.NewNotesHandler(notesClient, log)

	r := mux.NewRouter()
	r.Use(middleware.LoggingMiddleware(log))
	r.Use(middleware.RecoveryMiddleware(log))

	r.HandleFunc("/api/v1/register", authHandler.Register).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/login", authHandler.Login).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/refresh", authHandler.Refresh).Methods(http.MethodPost)

	api := r.PathPrefix("/api/v1").Subrouter()
	api.Use(middleware.Auth(cfg.JWTSecret))

	api.HandleFunc("/logout", authHandler.Logout).Methods(http.MethodPost)
	api.HandleFunc("/notes", notesHandler.CreateNote).Methods(http.MethodPost)
	api.HandleFunc("/notes", notesHandler.ListNotes).Methods(http.MethodGet)
	api.HandleFunc("/notes/{id}", notesHandler.GetNote).Methods(http.MethodGet)
	api.HandleFunc("/notes/{id}", notesHandler.UpdateNote).Methods(http.MethodPut)
	api.HandleFunc("/notes/{id}", notesHandler.DeleteNote).Methods(http.MethodDelete)
	api.HandleFunc("/notes/{id}/tags", notesHandler.SetNoteTags).Methods(http.MethodPut)
	api.HandleFunc("/tags", notesHandler.ListTags).Methods(http.MethodGet)

	srv := &http.Server{
		Handler:      r,
		Addr:         ":" + cfg.HTTPPort,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("HTTP server started on :%s", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}
	log.Println("shutdown complete")
}
