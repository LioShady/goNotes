package notes

import (
	"context"
	"goNotes/services/notes/internal/domain"
)

// HandleUserRegistered идемпотентно создаёт приветственную заметку.
// Возвращает (nil, nil), если заметка уже была создана ранее
// (повторная доставка события) — consumer в этом случае делает Ack.
func (s *Service) HandleUserRegistered(ctx context.Context, event domain.UserRegisteredEvent) (*domain.Note, error) {
	s.logger.Println("handle user.registered user_id:", event.UserID)

	exists, err := s.store.WelcomeNoteExists(ctx, event.UserID)
	if err != nil {
		return nil, err
	}
	if exists {
		s.logger.Println("welcome note already exists for user_id:", event.UserID)
		return nil, nil
	}

	note, err := s.store.CreateWelcomeNote(ctx, event.UserID, domain.WelcomeNoteTitle, domain.WelcomeNoteBody)
	if err != nil {
		return nil, err
	}
	if note == nil {
		// гонка: параллельная доставка создала заметку между проверкой и вставкой
		s.logger.Println("welcome note created concurrently for user_id:", event.UserID)
		return nil, nil
	}

	tags, err := s.store.SetNoteTags(ctx, event.UserID, note.ID, []string{domain.WelcomeTag})
	if err != nil {
		return nil, err
	}
	note.Tags = tags

	if err := s.cache.Set(ctx, note); err != nil {
		s.logger.Printf("cache set after welcome note %d: %v", note.ID, err)
	}

	return note, nil
}
