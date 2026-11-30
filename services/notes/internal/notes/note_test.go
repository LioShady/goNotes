package notes

import (
	"context"
	"goNotes/services/notes/internal/domain"
	"log"
	"testing"
)

func TestNewService(t *testing.T) {
	logger := log.New(nil, "", 0)

	// Nil store/cache
	if _, err := NewService(nil, nil, logger, Config{}); err == nil {
		t.Error("expected error for nil store")
	}

	// Default configs applied
	srv, err := NewService(&mockStore{}, &mockCache{}, logger, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if srv.cfg.DefaultListLimit != 20 || srv.cfg.MaxListLimit != 100 {
		t.Errorf("default limits not applied: %+v", srv.cfg)
	}
}

func TestNormalizeListParams(t *testing.T) {
	srv := &Service{cfg: Config{DefaultListLimit: 10, MaxListLimit: 50}}

	tests := []struct {
		inLimit, inOffset     int
		wantLimit, wantOffset int
	}{
		{0, 0, 10, 0},    // default limit
		{-5, -10, 10, 0}, // negative -> default/0
		{100, 5, 50, 5},  // max limit
		{25, 10, 25, 10}, // normal
	}

	for _, tt := range tests {
		l, o := srv.normalizeListParams(tt.inLimit, tt.inOffset)
		if l != tt.wantLimit || o != tt.wantOffset {
			t.Errorf("in(%d,%d) -> got(%d,%d), want(%d,%d)",
				tt.inLimit, tt.inOffset, l, o, tt.wantLimit, tt.wantOffset)
		}
	}
}

type mockStore struct{}

func (m *mockStore) CreateNote(ctx context.Context, note *domain.Note) (*domain.Note, error) {
	return nil, nil
}
func (m *mockStore) GetNoteByID(ctx context.Context, userID domain.UserID, id domain.NoteID) (*domain.Note, error) {
	return nil, nil
}
func (m *mockStore) UpdateNote(ctx context.Context, userID domain.UserID, id domain.NoteID, title, body string) (*domain.Note, error) {
	return nil, nil
}
func (m *mockStore) DeleteNote(ctx context.Context, userID domain.UserID, id domain.NoteID) error {
	return nil
}
func (m *mockStore) ListNotes(ctx context.Context, userID domain.UserID, tag string, limit, offset int) ([]domain.Note, error) {
	return nil, nil
}
func (m *mockStore) SetNoteTags(ctx context.Context, userID domain.UserID, id domain.NoteID, tags []string) ([]domain.Tag, error) {
	return nil, nil
}
func (m *mockStore) ListTags(ctx context.Context, userID domain.UserID) ([]domain.Tag, error) {
	return nil, nil
}
func (m *mockStore) WelcomeNoteExists(ctx context.Context, userID domain.UserID) (bool, error) {
	return false, nil
}
func (m *mockStore) CreateWelcomeNote(ctx context.Context, userID domain.UserID, title, body string) (*domain.Note, error) {
	return nil, nil
}

type mockCache struct{}

func (m *mockCache) Get(ctx context.Context, id domain.NoteID) (*domain.Note, error) { return nil, nil }
func (m *mockCache) Set(ctx context.Context, note *domain.Note) error                { return nil }
func (m *mockCache) Delete(ctx context.Context, note *domain.Note) error             { return nil }
func (m *mockCache) InvalidateTags(ctx context.Context, id domain.NoteID, oldTags []domain.Tag) error {
	return nil
}
