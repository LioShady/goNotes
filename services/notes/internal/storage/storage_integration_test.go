//go:build integration

package storage_test

import (
	"testing"

	"goNotes/services/notes/internal/domain"
	"goNotes/services/notes/internal/storage"
	"goNotes/tests/testutil"
)

func TestStorage_OwnershipAndCascade(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.ResetTables(t, inf.NotesDBURL, "note_tags", "tags", "notes")

	store, err := storage.New(inf.NotesDBURL, testutil.NotesMigrations(t), testutil.NewLogger(t))
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	t.Cleanup(store.Close)

	ctx := t.Context()
	owner := domain.UserID(1)
	stranger := domain.UserID(2)

	note, err := store.CreateNote(ctx, &domain.Note{UserID: owner, Title: "t", Body: "b"})
	if err != nil {
		t.Fatalf("CreateNote: %v", err)
	}

	if _, err := store.GetNoteByID(ctx, stranger, note.ID); err != domain.ErrNoteNotFound {
		t.Fatalf("expected ErrNoteNotFound for stranger, got %v", err)
	}

	if _, err := store.SetNoteTags(ctx, owner, note.ID, []string{"go", "Go", " redis "}); err != nil {
		t.Fatalf("SetNoteTags: %v", err)
	}
	tags, err := store.ListTags(ctx, owner)
	if err != nil || len(tags) != 2 {
		t.Fatalf("ListTags: got %d tags, err=%v", len(tags), err)
	}

	if err := store.DeleteNote(ctx, owner, note.ID); err != nil {
		t.Fatalf("DeleteNote: %v", err)
	}

	tagsAfter, _ := store.ListTags(ctx, owner)
	if len(tagsAfter) != 0 {
		t.Fatalf("expected 0 tags after cascade delete, got %d", len(tagsAfter))
	}
}

func TestStorage_WelcomeNoteIdempotent(t *testing.T) {
	inf := testutil.LoadInfra(t)
	inf.ResetTables(t, inf.NotesDBURL, "note_tags", "tags", "notes")

	store, err := storage.New(inf.NotesDBURL, testutil.NotesMigrations(t), testutil.NewLogger(t))
	if err != nil {
		t.Fatalf("storage.New: %v", err)
	}
	t.Cleanup(store.Close)

	ctx := t.Context()
	uid := domain.UserID(42)

	first, err := store.CreateWelcomeNote(ctx, uid, "welcome", "body")
	if err != nil || first == nil {
		t.Fatalf("first CreateWelcomeNote: %v, note=%v", err, first)
	}

	second, err := store.CreateWelcomeNote(ctx, uid, "welcome", "body")
	if err != nil {
		t.Fatalf("second CreateWelcomeNote: %v", err)
	}
	if second != nil {
		t.Fatalf("expected nil for duplicate, got %+v", second)
	}
}
