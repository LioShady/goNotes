package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"goNotes/services/jwt-auth/internal/domain"

	"github.com/jackc/pgx/v5/pgconn"
)

func (s *Store) AddUser(ctx context.Context, login, name, rawPassword string) (*domain.User, error) {
	s.logger.Println("add user login:", login)

	hash, err := s.hasher.Hash(rawPassword)
	if err != nil {
		return nil, err
	}

	user := &domain.User{}

	err = s.db.QueryRowContext(
		ctx,
		`
		INSERT INTO users(login, name, hash_password)
		VALUES ($1, $2, $3)
		RETURNING
			id,
			login,
			name,
			hash_password,
			level,
			rating,
			completed_sales,
			quality_score,
			progress_percent,
			created_at
		`,
		login,
		name,
		hash,
	).Scan(
		&user.ID,
		&user.Login,
		&user.Name,
		&user.HashedPassword,
		&user.Level,
		&user.Rating,
		&user.CompletedSales,
		&user.QualityScore,
		&user.ProgressPercent,
		&user.CreatedAt,
	)

	// pgx v5 оборачивает ошибки PostgreSQL в *pgconn.PgError.
	// Code "23505" — unique_violation.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return nil, domain.ErrUserAlreadyExists
	}
	if err != nil {
		return nil, fmt.Errorf("add user: %w", err)
	}

	return user, nil
}

func (s *Store) DeleteUser(ctx context.Context, login string) error {
	s.logger.Println("delete user login:", login)

	result, err := s.db.ExecContext(ctx, "DELETE FROM users WHERE login = $1", login)
	if err != nil {
		return fmt.Errorf("delete user: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete user rows affected: %w", err)
	}
	if affected == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}

func (s *Store) GetUserByLogin(ctx context.Context, login string) (domain.User, error) {
	s.logger.Println("get user by login:", login)

	user := domain.User{}

	err := s.db.QueryRowContext(
		ctx,
		`
		SELECT
			id,
			login,
			name,
			hash_password,
			level,
			rating,
			completed_sales,
			quality_score,
			progress_percent,
			created_at
		FROM users
		WHERE login = $1
		`,
		login,
	).Scan(
		&user.ID,
		&user.Login,
		&user.Name,
		&user.HashedPassword,
		&user.Level,
		&user.Rating,
		&user.CompletedSales,
		&user.QualityScore,
		&user.ProgressPercent,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by login: %w", err)
	}

	return user, nil
}

func (s *Store) GetUserByID(ctx context.Context, id domain.UserID) (domain.User, error) {
	s.logger.Println("get user by ID:", id)

	user := domain.User{}

	err := s.db.QueryRowContext(
		ctx,
		`
		SELECT
			id,
			login,
			name,
			hash_password,
			level,
			rating,
			completed_sales,
			quality_score,
			progress_percent,
			created_at
		FROM users
		WHERE id = $1
		`,
		id,
	).Scan(
		&user.ID,
		&user.Login,
		&user.Name,
		&user.HashedPassword,
		&user.Level,
		&user.Rating,
		&user.CompletedSales,
		&user.QualityScore,
		&user.ProgressPercent,
		&user.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}
