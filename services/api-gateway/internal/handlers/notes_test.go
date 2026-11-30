package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	notesv1 "goNotes/gen/proto/notes/v1"
	"goNotes/services/api-gateway/internal/middleware"

	"github.com/gorilla/mux"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type mockNotesClient struct {
	createFn func(ctx context.Context, in *notesv1.CreateNoteRequest, opts ...grpc.CallOption) (*notesv1.CreateNoteResponse, error)
	getFn    func(ctx context.Context, in *notesv1.GetNoteRequest, opts ...grpc.CallOption) (*notesv1.GetNoteResponse, error)
	listFn   func(ctx context.Context, in *notesv1.ListNotesRequest, opts ...grpc.CallOption) (*notesv1.ListNotesResponse, error)
	deleteFn func(ctx context.Context, in *notesv1.DeleteNoteRequest, opts ...grpc.CallOption) (*emptypb.Empty, error)
	tagsFn   func(ctx context.Context, in *notesv1.ListTagsRequest, opts ...grpc.CallOption) (*notesv1.ListTagsResponse, error)
}

func (m *mockNotesClient) CreateNote(ctx context.Context, in *notesv1.CreateNoteRequest, o ...grpc.CallOption) (*notesv1.CreateNoteResponse, error) {
	return m.createFn(ctx, in, o...)
}
func (m *mockNotesClient) GetNote(ctx context.Context, in *notesv1.GetNoteRequest, o ...grpc.CallOption) (*notesv1.GetNoteResponse, error) {
	return m.getFn(ctx, in, o...)
}
func (m *mockNotesClient) ListNotes(ctx context.Context, in *notesv1.ListNotesRequest, o ...grpc.CallOption) (*notesv1.ListNotesResponse, error) {
	return m.listFn(ctx, in, o...)
}
func (m *mockNotesClient) DeleteNote(ctx context.Context, in *notesv1.DeleteNoteRequest, o ...grpc.CallOption) (*emptypb.Empty, error) {
	return m.deleteFn(ctx, in, o...)
}
func (m *mockNotesClient) ListTags(ctx context.Context, in *notesv1.ListTagsRequest, o ...grpc.CallOption) (*notesv1.ListTagsResponse, error) {
	return m.tagsFn(ctx, in, o...)
}

// Заглушки с неиспользуемыми параметрами (_) для избежания предупреждений линтера
func (m *mockNotesClient) UpdateNote(_ context.Context, _ *notesv1.UpdateNoteRequest, _ ...grpc.CallOption) (*notesv1.UpdateNoteResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not used")
}
func (m *mockNotesClient) SetNoteTags(_ context.Context, _ *notesv1.SetNoteTagsRequest, _ ...grpc.CallOption) (*notesv1.SetNoteTagsResponse, error) {
	return nil, status.Error(codes.Unimplemented, "not used")
}

// helper: request с userID в контексте
func reqWithUser(method, target, body, userID string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	ctx := context.WithValue(req.Context(), middleware.UserIDKey, userID)
	return req.WithContext(ctx)
}

func TestCreateNote_Success(t *testing.T) {
	client := &mockNotesClient{
		createFn: func(ctx context.Context, in *notesv1.CreateNoteRequest, _ ...grpc.CallOption) (*notesv1.CreateNoteResponse, error) {
			if in.Title != "T" || in.Body != "B" {
				t.Errorf("unexpected req: %+v", in)
			}
			return &notesv1.CreateNoteResponse{Note: &notesv1.Note{Id: 1, Title: "T"}}, nil
		},
	}
	h := NewNotesHandler(client, discardLogger())
	req := reqWithUser(http.MethodPost, "/api/v1/notes", `{"title":"T","body":"B"}`, "u1")
	rec := httptest.NewRecorder()
	h.CreateNote(rec, req)
	if rec.Code != http.StatusCreated {
		t.Errorf("code = %d, want 201", rec.Code)
	}
}

func TestCreateNote_BadBody(t *testing.T) {
	h := NewNotesHandler(&mockNotesClient{}, discardLogger())
	req := reqWithUser(http.MethodPost, "/", "bad", "u1")
	rec := httptest.NewRecorder()
	h.CreateNote(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", rec.Code)
	}
}

func TestGetNote_InvalidID(t *testing.T) {
	h := NewNotesHandler(&mockNotesClient{}, discardLogger())
	req := reqWithUser(http.MethodGet, "/api/v1/notes/abc", "", "u1")
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()
	h.GetNote(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", rec.Code)
	}
}

func TestGetNote_NotFound(t *testing.T) {
	client := &mockNotesClient{
		getFn: func(ctx context.Context, in *notesv1.GetNoteRequest, _ ...grpc.CallOption) (*notesv1.GetNoteResponse, error) {
			return nil, status.Error(codes.NotFound, "no note")
		},
	}
	h := NewNotesHandler(client, discardLogger())
	req := reqWithUser(http.MethodGet, "/api/v1/notes/1", "", "u1")
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()
	h.GetNote(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("code = %d, want 404", rec.Code)
	}
}

func TestDeleteNote_Success(t *testing.T) {
	client := &mockNotesClient{
		deleteFn: func(ctx context.Context, in *notesv1.DeleteNoteRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
			if in.Id != 5 {
				t.Errorf("id = %d, want 5", in.Id)
			}
			return &emptypb.Empty{}, nil
		},
	}
	h := NewNotesHandler(client, discardLogger())
	req := reqWithUser(http.MethodDelete, "/api/v1/notes/5", "", "u1")
	req = mux.SetURLVars(req, map[string]string{"id": "5"})
	rec := httptest.NewRecorder()
	h.DeleteNote(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("code = %d, want 204", rec.Code)
	}
}

func TestListTags_Success(t *testing.T) {
	client := &mockNotesClient{
		tagsFn: func(ctx context.Context, in *notesv1.ListTagsRequest, _ ...grpc.CallOption) (*notesv1.ListTagsResponse, error) {
			return &notesv1.ListTagsResponse{Tags: []*notesv1.Tag{{Name: "go"}, {Name: "test"}}}, nil
		},
	}
	h := NewNotesHandler(client, discardLogger())
	req := reqWithUser(http.MethodGet, "/api/v1/tags", "", "u1")
	rec := httptest.NewRecorder()
	h.ListTags(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("code = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"go"`) {
		t.Errorf("body = %q", rec.Body.String())
	}
}

func TestListNotes_PassQuery(t *testing.T) {
	client := &mockNotesClient{
		listFn: func(ctx context.Context, in *notesv1.ListNotesRequest, _ ...grpc.CallOption) (*notesv1.ListNotesResponse, error) {
			if in.Tag != "work" || in.Limit != 10 || in.Offset != 20 {
				t.Errorf("unexpected: %+v", in)
			}
			return &notesv1.ListNotesResponse{}, nil
		},
	}
	h := NewNotesHandler(client, discardLogger())
	req := reqWithUser(http.MethodGet, "/api/v1/notes?tag=work&limit=10&offset=20", "", "u1")
	rec := httptest.NewRecorder()
	h.ListNotes(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("code = %d, want 200", rec.Code)
	}
}
