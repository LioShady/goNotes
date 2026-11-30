package domain

import "time"

type NoteID int64

type TagID int64

type UserID int64

type Note struct {
	ID        NoteID
	UserID    UserID
	Title     string
	Body      string
	IsWelcome bool
	Tags      []Tag
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Tag struct {
	ID   TagID
	Name string
}
