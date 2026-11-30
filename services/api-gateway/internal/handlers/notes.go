package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	notesv1 "goNotes/gen/proto/notes/v1"
	"goNotes/services/api-gateway/internal/middleware"

	"github.com/gorilla/mux"
)

const (
	// Таймауты для gRPC-вызовов
	grpcDefaultTimeout = 3 * time.Second
	grpcLongTimeout    = 10 * time.Second
)

type NotesHandler struct {
	client notesv1.NotesServiceClient
	logger *log.Logger
}

func NewNotesHandler(client notesv1.NotesServiceClient, logger *log.Logger) *NotesHandler {
	return &NotesHandler{
		client: client,
		logger: logger,
	}
}

// CreateNote POST /api/v1/notes
func (h *NotesHandler) CreateNote(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	h.logger.Printf("create note user_id: %s", userID)

	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Printf("create note invalid body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ctx, cancel := middleware.WithTimeout(r.Context(), grpcDefaultTimeout)
	defer cancel()
	ctx = middleware.WithUserID(ctx, userID)

	resp, err := h.client.CreateNote(ctx, &notesv1.CreateNoteRequest{
		Title: req.Title,
		Body:  req.Body,
	})
	if err != nil {
		h.logger.Printf("create note grpc error: %v", err)
		handleGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, resp.Note)
}

// GetNote GET /api/v1/notes/{id}
func (h *NotesHandler) GetNote(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Printf("get note invalid id: %s", idStr)
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	h.logger.Printf("get note id: %d, user_id: %s", id, userID)

	ctx, cancel := middleware.WithTimeout(r.Context(), grpcDefaultTimeout)
	defer cancel()
	ctx = middleware.WithUserID(ctx, userID)

	resp, err := h.client.GetNote(ctx, &notesv1.GetNoteRequest{Id: id})
	if err != nil {
		h.logger.Printf("get note grpc error id: %d, err: %v", id, err)
		handleGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp.Note)
}

// ListNotes GET /api/v1/notes?tag=...&limit=...&offset=...
func (h *NotesHandler) ListNotes(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	tag := r.URL.Query().Get("tag")
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	h.logger.Printf("list notes user_id: %s, tag: %s, limit: %d, offset: %d", userID, tag, limit, offset)

	ctx, cancel := middleware.WithTimeout(r.Context(), grpcLongTimeout)
	defer cancel()
	ctx = middleware.WithUserID(ctx, userID)

	resp, err := h.client.ListNotes(ctx, &notesv1.ListNotesRequest{
		Tag:    tag,
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		h.logger.Printf("list notes grpc error: %v", err)
		handleGRPCError(w, err)
		return
	}

	if resp.Notes == nil {
		resp.Notes = []*notesv1.Note{}
	}
	writeJSON(w, http.StatusOK, resp.Notes)
}

// UpdateNote PUT /api/v1/notes/{id}
func (h *NotesHandler) UpdateNote(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Printf("update note invalid id: %s", idStr)
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Printf("update note invalid body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	h.logger.Printf("update note id: %d, user_id: %s", id, userID)

	ctx, cancel := middleware.WithTimeout(r.Context(), grpcDefaultTimeout)
	defer cancel()
	ctx = middleware.WithUserID(ctx, userID)

	resp, err := h.client.UpdateNote(ctx, &notesv1.UpdateNoteRequest{
		Id:    id,
		Title: req.Title,
		Body:  req.Body,
	})
	if err != nil {
		h.logger.Printf("update note grpc error id: %d, err: %v", id, err)
		handleGRPCError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp.Note)
}

// DeleteNote DELETE /api/v1/notes/{id}
func (h *NotesHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Printf("delete note invalid id: %s", idStr)
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	h.logger.Printf("delete note id: %d, user_id: %s", id, userID)

	ctx, cancel := middleware.WithTimeout(r.Context(), grpcDefaultTimeout)
	defer cancel()
	ctx = middleware.WithUserID(ctx, userID)

	_, err = h.client.DeleteNote(ctx, &notesv1.DeleteNoteRequest{Id: id})
	if err != nil {
		h.logger.Printf("delete note grpc error id: %d, err: %v", id, err)
		handleGRPCError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// SetNoteTags PUT /api/v1/notes/{id}/tags
func (h *NotesHandler) SetNoteTags(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	vars := mux.Vars(r)
	idStr := vars["id"]
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		h.logger.Printf("set note tags invalid id: %s", idStr)
		http.Error(w, "Invalid note ID", http.StatusBadRequest)
		return
	}

	var req struct {
		Tags []string `json:"tags"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Printf("set note tags invalid body: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	h.logger.Printf("set note tags id: %d, user_id: %s", id, userID)

	ctx, cancel := middleware.WithTimeout(r.Context(), grpcDefaultTimeout)
	defer cancel()
	ctx = middleware.WithUserID(ctx, userID)

	resp, err := h.client.SetNoteTags(ctx, &notesv1.SetNoteTagsRequest{
		NoteId: id,
		Tags:   req.Tags,
	})
	if err != nil {
		h.logger.Printf("set note tags grpc error id: %d, err: %v", id, err)
		handleGRPCError(w, err)
		return
	}

	if resp.Tags == nil {
		resp.Tags = []*notesv1.Tag{}
	}
	writeJSON(w, http.StatusOK, resp.Tags)
}

// ListTags GET /api/v1/tags
func (h *NotesHandler) ListTags(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	h.logger.Printf("list tags user_id: %s", userID)

	ctx, cancel := middleware.WithTimeout(r.Context(), grpcDefaultTimeout)
	defer cancel()
	ctx = middleware.WithUserID(ctx, userID)

	resp, err := h.client.ListTags(ctx, &notesv1.ListTagsRequest{})
	if err != nil {
		h.logger.Printf("list tags grpc error: %v", err)
		handleGRPCError(w, err)
		return
	}

	if resp.Tags == nil {
		resp.Tags = []*notesv1.Tag{}
	}
	writeJSON(w, http.StatusOK, resp.Tags)
}
