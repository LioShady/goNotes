package handlers

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authv1 "goNotes/gen/proto/auth/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type mockAuthClient struct {
	registerFn func(ctx context.Context, in *authv1.RegisterRequest, opts ...grpc.CallOption) (*authv1.AuthResponse, error)
	loginFn    func(ctx context.Context, in *authv1.LoginRequest, opts ...grpc.CallOption) (*authv1.AuthResponse, error)
	refreshFn  func(ctx context.Context, in *authv1.RefreshRequest, opts ...grpc.CallOption) (*authv1.AuthResponse, error)
	logoutFn   func(ctx context.Context, in *authv1.LogoutRequest, opts ...grpc.CallOption) (*authv1.LogoutResponse, error)
	meFn       func(ctx context.Context, in *authv1.MeRequest, opts ...grpc.CallOption) (*authv1.MeResponse, error)
}

func (m *mockAuthClient) Register(ctx context.Context, in *authv1.RegisterRequest, opts ...grpc.CallOption) (*authv1.AuthResponse, error) {
	return m.registerFn(ctx, in, opts...)
}
func (m *mockAuthClient) Login(ctx context.Context, in *authv1.LoginRequest, opts ...grpc.CallOption) (*authv1.AuthResponse, error) {
	return m.loginFn(ctx, in, opts...)
}
func (m *mockAuthClient) Refresh(ctx context.Context, in *authv1.RefreshRequest, opts ...grpc.CallOption) (*authv1.AuthResponse, error) {
	return m.refreshFn(ctx, in, opts...)
}
func (m *mockAuthClient) Logout(ctx context.Context, in *authv1.LogoutRequest, opts ...grpc.CallOption) (*authv1.LogoutResponse, error) {
	return m.logoutFn(ctx, in, opts...)
}
func (m *mockAuthClient) Me(ctx context.Context, in *authv1.MeRequest, opts ...grpc.CallOption) (*authv1.MeResponse, error) {
	if m.meFn != nil {
		return m.meFn(ctx, in, opts...)
	}
	return &authv1.MeResponse{}, nil
}

func discardLogger() *log.Logger { return log.New(io.Discard, "", 0) }

func TestRegister_Success(t *testing.T) {
	client := &mockAuthClient{
		registerFn: func(ctx context.Context, in *authv1.RegisterRequest, _ ...grpc.CallOption) (*authv1.AuthResponse, error) {
			if in.Login != "alice" || in.Password != "secret" {
				t.Errorf("unexpected request: %+v", in)
			}
			return &authv1.AuthResponse{}, nil
		},
	}
	h := NewAuthHandler(client, discardLogger())

	body := strings.NewReader(`{"login":"alice","name":"Alice","password":"secret"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/register", body)
	rec := httptest.NewRecorder()
	h.Register(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("code = %d, want 201", rec.Code)
	}
}

func TestRegister_BadBody(t *testing.T) {
	h := NewAuthHandler(&mockAuthClient{}, discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("not json"))
	rec := httptest.NewRecorder()
	h.Register(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", rec.Code)
	}
}

func TestRegister_GRPCError(t *testing.T) {
	client := &mockAuthClient{
		registerFn: func(ctx context.Context, in *authv1.RegisterRequest, _ ...grpc.CallOption) (*authv1.AuthResponse, error) {
			return nil, status.Error(codes.InvalidArgument, "bad login")
		},
	}
	h := NewAuthHandler(client, discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"login":"x"}`))
	rec := httptest.NewRecorder()
	h.Register(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("code = %d, want 400", rec.Code)
	}
}

func TestLogin_Success(t *testing.T) {
	client := &mockAuthClient{
		loginFn: func(ctx context.Context, in *authv1.LoginRequest, _ ...grpc.CallOption) (*authv1.AuthResponse, error) {
			return &authv1.AuthResponse{}, nil
		},
	}
	h := NewAuthHandler(client, discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"login":"a","password":"b"}`))
	rec := httptest.NewRecorder()
	h.Login(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("code = %d, want 200", rec.Code)
	}
}

func TestRefresh_Success(t *testing.T) {
	client := &mockAuthClient{
		refreshFn: func(ctx context.Context, in *authv1.RefreshRequest, _ ...grpc.CallOption) (*authv1.AuthResponse, error) {
			if in.RefreshToken != "rt" {
				t.Errorf("expected rt, got %s", in.RefreshToken)
			}
			return &authv1.AuthResponse{}, nil
		},
	}
	h := NewAuthHandler(client, discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"refresh_token":"rt"}`))
	rec := httptest.NewRecorder()
	h.Refresh(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("code = %d, want 200", rec.Code)
	}
}

func TestLogout_Success(t *testing.T) {
	client := &mockAuthClient{
		logoutFn: func(ctx context.Context, in *authv1.LogoutRequest, _ ...grpc.CallOption) (*authv1.LogoutResponse, error) {
			return &authv1.LogoutResponse{}, nil
		},
	}
	h := NewAuthHandler(client, discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"refresh_token":"rt"}`))
	rec := httptest.NewRecorder()
	h.Logout(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Errorf("code = %d, want 204", rec.Code)
	}
}

func TestLogout_GRPCError(t *testing.T) {
	client := &mockAuthClient{
		logoutFn: func(ctx context.Context, in *authv1.LogoutRequest, _ ...grpc.CallOption) (*authv1.LogoutResponse, error) {
			return nil, errors.New("boom")
		},
	}
	h := NewAuthHandler(client, discardLogger())
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"refresh_token":"rt"}`))
	rec := httptest.NewRecorder()
	h.Logout(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("code = %d, want 500", rec.Code)
	}
}
