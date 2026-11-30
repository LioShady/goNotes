package api

import (
	"context"
	"fmt"
	"goNotes/services/notes/internal/domain"
	"strconv"

	"google.golang.org/grpc/metadata"
)

const (
	MetadataUserID = "x-user-id"
)

// userIDFromContext извлекает user_id из входящих gRPC-metadata.
func userIDFromContext(ctx context.Context) (domain.UserID, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, fmt.Errorf("missing grpc metadata")
	}

	values := md.Get(MetadataUserID)
	if len(values) == 0 || values[0] == "" {
		return 0, fmt.Errorf("missing %s in grpc metadata", MetadataUserID)
	}

	id, err := strconv.ParseInt(values[0], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", MetadataUserID, err)
	}
	if id <= 0 {
		return 0, fmt.Errorf("invalid %s: %d", MetadataUserID, id)
	}

	return domain.UserID(id), nil
}
