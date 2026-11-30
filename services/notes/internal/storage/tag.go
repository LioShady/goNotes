package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"goNotes/services/notes/internal/domain"
)

func (s *Store) SetNoteTags(ctx context.Context, userID domain.UserID, id domain.NoteID, tags []string) ([]domain.Tag, error) {
	s.logger.Println("set note tags id:", id)

	tags = normalizeTags(tags)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("begin set note tags: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var exists bool
	err = tx.QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM notes WHERE id = $1 AND user_id = $2)",
		id,
		userID,
	).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("check note exists: %w", err)
	}
	if !exists {
		return nil, domain.ErrNoteNotFound
	}

	if _, err := tx.ExecContext(ctx, "DELETE FROM note_tags WHERE note_id = $1", id); err != nil {
		return nil, fmt.Errorf("clear note tags: %w", err)
	}

	result := make([]domain.Tag, 0, len(tags))
	for _, name := range tags {
		tag := domain.Tag{}
		err := tx.QueryRowContext(
			ctx,
			`
			INSERT INTO tags(name)
			VALUES ($1)
			ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
			RETURNING id, name
			`,
			name,
		).Scan(&tag.ID, &tag.Name)
		if err != nil {
			return nil, fmt.Errorf("upsert tag: %w", err)
		}

		_, err = tx.ExecContext(
			ctx,
			"INSERT INTO note_tags(note_id, tag_id) VALUES ($1, $2)",
			id,
			tag.ID,
		)
		if err != nil {
			return nil, fmt.Errorf("insert note tag: %w", err)
		}

		result = append(result, tag)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit set note tags: %w", err)
	}

	return result, nil
}

func (s *Store) ListTags(ctx context.Context, userID domain.UserID) ([]domain.Tag, error) {
	s.logger.Println("list tags user_id:", userID)

	rows, err := s.db.QueryContext(
		ctx,
		`
		SELECT DISTINCT t.id, t.name
		FROM tags t
		JOIN note_tags nt ON nt.tag_id = t.id
		JOIN notes n ON n.id = nt.note_id
		WHERE n.user_id = $1
		ORDER BY t.name
		`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()

	tags := make([]domain.Tag, 0)
	for rows.Next() {
		tag := domain.Tag{}
		if err := rows.Scan(&tag.ID, &tag.Name); err != nil {
			return nil, fmt.Errorf("scan tag: %w", err)
		}
		tags = append(tags, tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate tags: %w", err)
	}

	return tags, nil
}

func (s *Store) WelcomeNoteExists(ctx context.Context, userID domain.UserID) (bool, error) {
	var exists bool

	err := s.db.QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM notes WHERE user_id = $1 AND is_welcome = TRUE)",
		userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("welcome note exists: %w", err)
	}

	return exists, nil
}

func (s *Store) CreateWelcomeNote(ctx context.Context, userID domain.UserID, title, body string) (*domain.Note, error) {
	s.logger.Println("create welcome note user_id:", userID)

	note := &domain.Note{}

	err := s.db.QueryRowContext(
		ctx,
		`
		INSERT INTO notes(user_id, title, body, is_welcome)
		VALUES ($1, $2, $3, TRUE)
		ON CONFLICT (user_id) WHERE is_welcome = TRUE DO NOTHING
		RETURNING
			id,
			user_id,
			title,
			body,
			created_at,
			updated_at
		`,
		userID,
		title,
		body,
	).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Body,
		&note.CreatedAt,
		&note.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		// уже создана ранее (повторная доставка события)
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create welcome note: %w", err)
	}

	note.Tags = []domain.Tag{}
	return note, nil
}
