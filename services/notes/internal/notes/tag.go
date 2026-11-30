package notes

import (
	"context"
	"goNotes/services/notes/internal/domain"
)

func (s *Service) SetNoteTags(ctx context.Context, userID domain.UserID, id domain.NoteID, tags []string) ([]domain.Tag, error) {
	s.logger.Println("set note tags id:", id)

	old, err := s.store.GetNoteByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	updatedTags, err := s.store.SetNoteTags(ctx, userID, id, tags)
	if err != nil {
		return nil, err
	}

	if err := s.cache.InvalidateTags(ctx, id, old.Tags); err != nil {
		s.logger.Printf("cache invalidate tags for note %d: %v", id, err)
	}

	updated := *old
	updated.Tags = updatedTags

	if err := s.cache.Set(ctx, &updated); err != nil {
		s.logger.Printf("cache set after set tags note %d: %v", id, err)
	}

	return updatedTags, nil
}

func (s *Service) ListTags(ctx context.Context, userID domain.UserID) ([]domain.Tag, error) {
	s.logger.Println("list tags user_id:", userID)

	tags, err := s.store.ListTags(ctx, userID)
	if err != nil {
		return nil, err
	}

	return tags, nil
}
