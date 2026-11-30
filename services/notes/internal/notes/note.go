package notes

import (
	"context"
	"fmt"
	"goNotes/services/notes/internal/domain"
	"strings"
)

func (s *Service) CreateNote(ctx context.Context, userID domain.UserID, title, body string) (*domain.Note, error) {
	s.logger.Println("create note user_id:", userID)

	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.ErrInvalidNote
	}

	note, err := s.store.CreateNote(ctx, &domain.Note{
		UserID: userID,
		Title:  title,
		Body:   body,
	})
	if err != nil {
		return nil, err
	}

	if err := s.cache.Set(ctx, note); err != nil {
		s.logger.Printf("cache set after create note %d: %v", note.ID, err)
	}

	return note, nil
}

func (s *Service) GetNote(ctx context.Context, userID domain.UserID, id domain.NoteID) (*domain.Note, error) {
	s.logger.Println("get note id:", id)

	note, err := s.cache.Get(ctx, id)
	if err == nil {
		if note.UserID != userID {
			return nil, domain.ErrNoteNotFound
		}
		return note, nil
	}
	if err != domain.ErrNoteNotFound {
		s.logger.Printf("cache get note %d: %v", id, err)
	}

	note, err = s.store.GetNoteByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if err := s.cache.Set(ctx, note); err != nil {
		s.logger.Printf("cache set after get note %d: %v", note.ID, err)
	}

	return note, nil
}

func (s *Service) UpdateNote(ctx context.Context, userID domain.UserID, id domain.NoteID, title, body string) (*domain.Note, error) {
	s.logger.Println("update note id:", id)

	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.ErrInvalidNote
	}

	old, err := s.store.GetNoteByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	updated, err := s.store.UpdateNote(ctx, userID, id, title, body)
	if err != nil {
		return nil, err
	}

	if err := s.cache.Delete(ctx, old); err != nil {
		s.logger.Printf("cache delete after update note %d: %v", id, err)
	}

	if err := s.cache.Set(ctx, updated); err != nil {
		s.logger.Printf("cache set after update note %d: %v", updated.ID, err)
	}

	return updated, nil
}

func (s *Service) DeleteNote(ctx context.Context, userID domain.UserID, id domain.NoteID) error {
	s.logger.Println("delete note id:", id)

	old, err := s.store.GetNoteByID(ctx, userID, id)
	if err != nil {
		return err
	}

	if err := s.store.DeleteNote(ctx, userID, id); err != nil {
		return err
	}

	if err := s.cache.Delete(ctx, old); err != nil {
		s.logger.Printf("cache delete after delete note %d: %v", id, err)
	}

	return nil
}

func (s *Service) ListNotes(ctx context.Context, userID domain.UserID, tag string, limit, offset int) ([]domain.Note, error) {
	s.logger.Println("list notes user_id:", userID, "tag:", tag)

	tag = strings.ToLower(strings.TrimSpace(tag))
	limit, offset = s.normalizeListParams(limit, offset)

	notes, err := s.store.ListNotes(ctx, userID, tag, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}

	return notes, nil
}
