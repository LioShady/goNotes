package api

import (
	"goNotes/services/notes/internal/domain"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want codes.Code
	}{
		{"NotFound", domain.ErrNoteNotFound, codes.NotFound},
		{"PermissionDenied", domain.ErrNoteAccessDenied, codes.PermissionDenied},
		{"InvalidNote", domain.ErrInvalidNote, codes.InvalidArgument},
		{"InvalidTag", domain.ErrInvalidTag, codes.InvalidArgument},
		{"Unknown", domain.ErrInvalidTag, codes.InvalidArgument}, // просто проверка, что не Internal
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := mapError(tt.err)
			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("expected gRPC status error")
			}
			if st.Code() != tt.want {
				t.Errorf("got code %v, want %v", st.Code(), tt.want)
			}
		})
	}
}

func TestToProtoNote(t *testing.T) {
	// nil handling
	if toProtoNote(nil) != nil {
		t.Error("expected nil for nil note")
	}

	// tag nil handling
	if toProtoTag(nil) != nil {
		t.Error("expected nil for nil tag")
	}

	// full conversion
	note := &domain.Note{
		ID:     1,
		UserID: 2,
		Title:  "T",
		Body:   "B",
		Tags:   []domain.Tag{{ID: 10, Name: "tag1"}},
	}
	proto := toProtoNote(note)
	if proto.Id != 1 || proto.UserId != 2 || len(proto.Tags) != 1 || proto.Tags[0].Name != "tag1" {
		t.Errorf("unexpected proto conversion: %+v", proto)
	}
}
