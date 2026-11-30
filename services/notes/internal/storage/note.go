package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"goNotes/services/notes/internal/domain"
	"strings"
)

func (s *Store) CreateNote(ctx context.Context, note *domain.Note) (*domain.Note, error) {
	s.logger.Println("create note user_id:", note.UserID)

	created := &domain.Note{}

	err := s.db.QueryRowContext(
		ctx,
		`
		INSERT INTO notes(user_id, title, body)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			user_id,
			title,
			body,
			created_at,
			updated_at
		`,
		note.UserID,
		note.Title,
		note.Body,
	).Scan(
		&created.ID,
		&created.UserID,
		&created.Title,
		&created.Body,
		&created.CreatedAt,
		&created.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create note: %w", err)
	}

	created.Tags = []domain.Tag{}
	return created, nil
}

func (s *Store) GetNoteByID(ctx context.Context, userID domain.UserID, id domain.NoteID) (*domain.Note, error) {
	s.logger.Println("get note by id:", id)

	note := &domain.Note{}

	err := s.db.QueryRowContext(
		ctx,
		`
		SELECT
			id,
			user_id,
			title,
			body,
			created_at,
			updated_at
		FROM notes
		WHERE id = $1 AND user_id = $2
		`,
		id,
		userID,
	).Scan(
		&note.ID,
		&note.UserID,
		&note.Title,
		&note.Body,
		&note.CreatedAt,
		&note.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNoteNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get note by id: %w", err)
	}

	tags, err := s.listTagsForNote(ctx, id)
	if err != nil {
		return nil, err
	}
	note.Tags = tags

	return note, nil
}

func (s *Store) UpdateNote(ctx context.Context, userID domain.UserID, id domain.NoteID, title, body string) (*domain.Note, error) {
	s.logger.Println("update note id:", id)

	updated := &domain.Note{}

	err := s.db.QueryRowContext(
		ctx,
		`
		UPDATE notes
		SET
			title = $1,
			body = $2,
			updated_at = NOW()
		WHERE id = $3 AND user_id = $4
		RETURNING
			id,
			user_id,
			title,
			body,
			created_at,
			updated_at
		`,
		title,
		body,
		id,
		userID,
	).Scan(
		&updated.ID,
		&updated.UserID,
		&updated.Title,
		&updated.Body,
		&updated.CreatedAt,
		&updated.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNoteNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update note: %w", err)
	}

	tags, err := s.listTagsForNote(ctx, id)
	if err != nil {
		return nil, err
	}
	updated.Tags = tags

	return updated, nil
}

func (s *Store) DeleteNote(ctx context.Context, userID domain.UserID, id domain.NoteID) error {
	s.logger.Println("delete note id:", id)

	result, err := s.db.ExecContext(
		ctx,
		"DELETE FROM notes WHERE id = $1 AND user_id = $2",
		id,
		userID,
	)
	if err != nil {
		return fmt.Errorf("delete note: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete note rows affected: %w", err)
	}
	if affected == 0 {
		return domain.ErrNoteNotFound
	}

	return nil
}

func (s *Store) ListNotes(ctx context.Context, userID domain.UserID, tag string, limit, offset int) ([]domain.Note, error) {
	s.logger.Println("list notes user_id:", userID, "tag:", tag)

	var (
		query string
		args  []interface{}
	)

	if tag != "" {
		query = `
			SELECT
				n.id,
				n.user_id,
				n.title,
				n.body,
				n.created_at,
				n.updated_at
			FROM notes n
			JOIN note_tags nt ON nt.note_id = n.id
			JOIN tags t ON t.id = nt.tag_id
			WHERE n.user_id = $1 AND t.name = $2
			ORDER BY n.created_at DESC
			LIMIT $3 OFFSET $4
		`
		args = []interface{}{userID, tag, limit, offset}
	} else {
		query = `
			SELECT
				id,
				user_id,
				title,
				body,
				created_at,
				updated_at
			FROM notes
			WHERE user_id = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3
		`
		args = []interface{}{userID, limit, offset}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	defer rows.Close()

	notes := make([]domain.Note, 0)
	for rows.Next() {
		note := domain.Note{}
		err := rows.Scan(
			&note.ID,
			&note.UserID,
			&note.Title,
			&note.Body,
			&note.CreatedAt,
			&note.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan note: %w", err)
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate notes: %w", err)
	}

	for i := range notes {
		tags, err := s.listTagsForNote(ctx, notes[i].ID)
		if err != nil {
			return nil, err
		}
		notes[i].Tags = tags
	}

	return notes, nil
}

func (s *Store) listTagsForNote(ctx context.Context, id domain.NoteID) ([]domain.Tag, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`
		SELECT t.id, t.name
		FROM tags t
		JOIN note_tags nt ON nt.tag_id = t.id
		WHERE nt.note_id = $1
		ORDER BY t.name
		`,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("list tags for note: %w", err)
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

func (s *Store) NoteExists(ctx context.Context, userID domain.UserID, id domain.NoteID) (bool, error) {
	var exists bool

	err := s.db.QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM notes WHERE id = $1 AND user_id = $2)",
		id,
		userID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("note exists: %w", err)
	}

	return exists, nil
}

// normalizeTags приводит список тегов к нижнему регистру,
// убирает пустые значения и дубликаты, сохраняя порядок.
func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	result := make([]string, 0, len(tags))

	for _, tag := range tags {
		tag = strings.ToLower(strings.TrimSpace(tag))
		if tag == "" {
			continue
		}
		if _, ok := seen[tag]; ok {
			continue
		}
		seen[tag] = struct{}{}
		result = append(result, tag)
	}

	return result
}
