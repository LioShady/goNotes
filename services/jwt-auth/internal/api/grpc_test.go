package api

import (
	"goNotes/services/jwt-auth/internal/domain"
	"io"
	"log"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGRPCServer_mapError(t *testing.T) {
	srv := &GRPCServer{logger: log.New(io.Discard, "", 0)}

	tests := []struct {
		err      error
		wantCode codes.Code
	}{
		{domain.ErrInvalidCredentials, codes.Unauthenticated},
		{domain.ErrUnauthorized, codes.Unauthenticated},
		{domain.ErrMissingToken, codes.Unauthenticated},
		{domain.ErrSessionExpired, codes.Unauthenticated},
		{domain.ErrSessionRevoked, codes.Unauthenticated},
		{domain.ErrTokenReuse, codes.Unauthenticated},
		{domain.ErrUserAlreadyExists, codes.AlreadyExists},
		{domain.ErrUserNotFound, codes.Internal}, // default case
		{nil, codes.OK},
	}

	for _, tt := range tests {
		err := srv.mapError(tt.err)
		st, _ := status.FromError(err)
		if st.Code() != tt.wantCode {
			t.Errorf("mapError(%v) = %v, want %v", tt.err, st.Code(), tt.wantCode)
		}
	}
}
