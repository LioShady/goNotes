package storage

import (
	"database/sql"
	"errors"
	"fmt"
	"goNotes/services/jwt-auth/internal/hasher"
	"log"

	"github.com/golang-migrate/migrate/v4"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type Store struct {
	db     *sql.DB
	logger *log.Logger
	hasher *hasher.Hasher
}

func New(dbURL string, hasher *hasher.Hasher, logger *log.Logger) (*Store, error) {
	db, err := openDB(dbURL)
	if err != nil {
		return nil, err
	}
	logger.Println("connected to database")

	s := &Store{db: db, logger: logger, hasher: hasher}
	err = s.prepareDB(dbURL)
	if err != nil {
		_ = s.db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() {
	err := s.db.Close()
	if err != nil {
		s.logger.Printf("failed to close database connection: %v", err)
	} else {
		s.logger.Println("closed database connection")
	}
}

func openDB(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return nil, fmt.Errorf("error opening db connection: %w", err)
	}
	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("error pinging db: %w", err)
	}
	return db, nil
}

func (s *Store) prepareDB(dbURL string) error {
	m, err := migrate.New("file:/internal/storage/migrations", dbURL)
	if err != nil {
		return fmt.Errorf("error preparing migrations: %w", err)
	}
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("error preparing migrations: %w", err)
	}
	return nil
}
