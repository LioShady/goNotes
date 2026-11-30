package api

import (
	"context"
	"testing"

	"google.golang.org/grpc/metadata"
)

func TestUserIDFromContext(t *testing.T) {
	tests := []struct {
		name    string
		ctx     context.Context
		wantID  int64
		wantErr bool
	}{
		{
			name:   "Valid user_id",
			ctx:    metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataUserID, "42")),
			wantID: 42,
		},
		{
			name:    "Missing metadata",
			ctx:     context.Background(),
			wantErr: true,
		},
		{
			name:    "Empty metadata value",
			ctx:     metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataUserID, "")),
			wantErr: true,
		},
		{
			name:    "Invalid format (not a number)",
			ctx:     metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataUserID, "abc")),
			wantErr: true,
		},
		{
			name:    "Negative ID",
			ctx:     metadata.NewIncomingContext(context.Background(), metadata.Pairs(MetadataUserID, "-5")),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := userIDFromContext(tt.ctx)
			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && int64(got) != tt.wantID {
				t.Errorf("got %d, want %d", got, tt.wantID)
			}
		})
	}
}
