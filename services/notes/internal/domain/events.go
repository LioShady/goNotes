package domain

import "time"

// UserRegisteredEvent — событие user.registered из auth-svc.
// Используется consumer'ом для создания приветственной заметки.
type UserRegisteredEvent struct {
	UserID       UserID    `json:"user_id"`
	Login        string    `json:"login"`
	RegisteredAt time.Time `json:"registered_at"`
}

const (
	WelcomeNoteTitle = "Добро пожаловать!"
	WelcomeNoteBody  = "Это ваша первая заметка. Создавайте, редактируйте и удаляйте заметки, назначайте теги и фильтруйте список по ним."
	WelcomeTag       = "welcome"
)