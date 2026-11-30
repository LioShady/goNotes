package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	authv1 "goNotes/gen/proto/auth/v1"
	"goNotes/services/api-gateway/internal/middleware"
)

type AuthHandler struct {
	client authv1.AuthServiceClient
	logger *log.Logger
}

func NewAuthHandler(client authv1.AuthServiceClient, logger *log.Logger) *AuthHandler {
	return &AuthHandler{client: client, logger: logger}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Login    string `json:"login"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := middleware.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.client.Register(ctx, &authv1.RegisterRequest{
		Login:    req.Login,
		Name:     req.Name,
		Password: req.Password,
	})
	if err != nil {
		h.logger.Printf("register grpc error: %v", err)
		handleGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Login    string `json:"login"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := middleware.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.client.Login(ctx, &authv1.LoginRequest{
		Login:    req.Login,
		Password: req.Password,
	})
	if err != nil {
		h.logger.Printf("login grpc error: %v", err)
		handleGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := middleware.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	resp, err := h.client.Refresh(ctx, &authv1.RefreshRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		h.logger.Printf("refresh grpc error: %v", err)
		handleGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := middleware.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, err := h.client.Logout(ctx, &authv1.LogoutRequest{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		h.logger.Printf("logout grpc error: %v", err)
		handleGRPCError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
