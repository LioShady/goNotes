package clients

import (
	notesv1 "goNotes/gen/proto/notes/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func NewNotesClient(addr string) (notesv1.NotesServiceClient, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return notesv1.NewNotesServiceClient(conn), nil
}
