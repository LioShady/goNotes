package notes

import (
	"context"
	"errors"
	"goNotes/services/notes/internal/domain"
	"log"
)

type NoteStore interface {
	CreateNote(ctx context.Context, note *domain.Note) (*domain.Note, error)
	GetNoteByID(ctx context.Context, userID domain.UserID, id domain.NoteID) (*domain.Note, error)
	UpdateNote(ctx context.Context, userID domain.UserID, id domain.NoteID, title, body string) (*domain.Note, error)
	DeleteNote(ctx context.Context, userID domain.UserID, id domain.NoteID) error
	ListNotes(ctx context.Context, userID domain.UserID, tag string, limit, offset int) ([]domain.Note, error)
	SetNoteTags(ctx context.Context, userID domain.UserID, id domain.NoteID, tags []string) ([]domain.Tag, error)
	ListTags(ctx context.Context, userID domain.UserID) ([]domain.Tag, error)
	WelcomeNoteExists(ctx context.Context, userID domain.UserID) (bool, error)
	CreateWelcomeNote(ctx context.Context, userID domain.UserID, title, body string) (*domain.Note, error)
}

type NoteCache interface {
	Get(ctx context.Context, id domain.NoteID) (*domain.Note, error)
	Set(ctx context.Context, note *domain.Note) error
	Delete(ctx context.Context, note *domain.Note) error
	InvalidateTags(ctx context.Context, id domain.NoteID, oldTags []domain.Tag) error
}

type Config struct {
	DefaultListLimit int
	MaxListLimit     int
}

type Service struct {
	store  NoteStore
	cache  NoteCache
	logger *log.Logger
	cfg    Config
}

func NewService(store NoteStore, cache NoteCache, logger *log.Logger, cfg Config) (*Service, error) {
	if store == nil {
		return nil, errors.New("store is nil")
	}
	if cache == nil {
		return nil, errors.New("cache is nil")
	}
	if cfg.DefaultListLimit <= 0 {
		cfg.DefaultListLimit = 20
	}
	if cfg.MaxListLimit <= 0 {
		cfg.MaxListLimit = 100
	}

	return &Service{
		store:  store,
		cache:  cache,
		logger: logger,
		cfg:    cfg,
	}, nil
}

func (s *Service) normalizeListParams(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = s.cfg.DefaultListLimit
	}
	if limit > s.cfg.MaxListLimit {
		limit = s.cfg.MaxListLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
