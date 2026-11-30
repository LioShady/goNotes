package domain

import "errors"

var (
	ErrNoteNotFound     = errors.New("note not found")
	ErrNoteAccessDenied = errors.New("note access denied")
	ErrInvalidNote      = errors.New("invalid note")
	ErrInvalidTag       = errors.New("invalid tag")
)
