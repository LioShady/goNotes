package api

import (
	"context"
	"errors"
	"goNotes/gen/proto/notes/v1"
	"goNotes/services/notes/internal/domain"
	"goNotes/services/notes/internal/notes"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type GRPCServer struct {
	notesv1.UnimplementedNotesServiceServer
	service *notes.Service
	logger  *log.Logger
}

func NewGRPCServer(service *notes.Service, logger *log.Logger) *GRPCServer {
	return &GRPCServer{
		service: service,
		logger:  logger,
	}
}

func (s *GRPCServer) CreateNote(ctx context.Context, req *notesv1.CreateNoteRequest) (*notesv1.CreateNoteResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	note, err := s.service.CreateNote(ctx, userID, req.GetTitle(), req.GetBody())
	if err != nil {
		return nil, mapError(err)
	}

	return &notesv1.CreateNoteResponse{Note: toProtoNote(note)}, nil
}

func (s *GRPCServer) GetNote(ctx context.Context, req *notesv1.GetNoteRequest) (*notesv1.GetNoteResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	note, err := s.service.GetNote(ctx, userID, domain.NoteID(req.GetId()))
	if err != nil {
		return nil, mapError(err)
	}

	return &notesv1.GetNoteResponse{Note: toProtoNote(note)}, nil
}

func (s *GRPCServer) UpdateNote(ctx context.Context, req *notesv1.UpdateNoteRequest) (*notesv1.UpdateNoteResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	note, err := s.service.UpdateNote(ctx, userID, domain.NoteID(req.GetId()), req.GetTitle(), req.GetBody())
	if err != nil {
		return nil, mapError(err)
	}

	return &notesv1.UpdateNoteResponse{Note: toProtoNote(note)}, nil
}

func (s *GRPCServer) DeleteNote(ctx context.Context, req *notesv1.DeleteNoteRequest) (*emptypb.Empty, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	if err := s.service.DeleteNote(ctx, userID, domain.NoteID(req.GetId())); err != nil {
		return nil, mapError(err)
	}

	return &emptypb.Empty{}, nil
}

func (s *GRPCServer) ListNotes(ctx context.Context, req *notesv1.ListNotesRequest) (*notesv1.ListNotesResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	notesList, err := s.service.ListNotes(
		ctx,
		userID,
		req.GetTag(),
		int(req.GetLimit()),
		int(req.GetOffset()),
	)
	if err != nil {
		return nil, mapError(err)
	}

	resp := &notesv1.ListNotesResponse{
		Notes: make([]*notesv1.Note, 0, len(notesList)),
	}
	for i := range notesList {
		resp.Notes = append(resp.Notes, toProtoNote(&notesList[i]))
	}

	return resp, nil
}

func (s *GRPCServer) SetNoteTags(ctx context.Context, req *notesv1.SetNoteTagsRequest) (*notesv1.SetNoteTagsResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	tags, err := s.service.SetNoteTags(ctx, userID, domain.NoteID(req.GetNoteId()), req.GetTags())
	if err != nil {
		return nil, mapError(err)
	}

	resp := &notesv1.SetNoteTagsResponse{
		Tags: make([]*notesv1.Tag, 0, len(tags)),
	}
	for i := range tags {
		resp.Tags = append(resp.Tags, toProtoTag(&tags[i]))
	}

	return resp, nil
}

func (s *GRPCServer) ListTags(ctx context.Context, req *notesv1.ListTagsRequest) (*notesv1.ListTagsResponse, error) {
	userID, err := userIDFromContext(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, err.Error())
	}

	tags, err := s.service.ListTags(ctx, userID)
	if err != nil {
		return nil, mapError(err)
	}

	resp := &notesv1.ListTagsResponse{
		Tags: make([]*notesv1.Tag, 0, len(tags)),
	}
	for i := range tags {
		resp.Tags = append(resp.Tags, toProtoTag(&tags[i]))
	}

	return resp, nil
}

// --- маппинг доменных ошибок в gRPC-коды ---

func mapError(err error) error {
	switch {
	case errors.Is(err, domain.ErrNoteNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, domain.ErrNoteAccessDenied):
		return status.Error(codes.PermissionDenied, err.Error())
	case errors.Is(err, domain.ErrInvalidNote), errors.Is(err, domain.ErrInvalidTag):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

// --- маппинг domain -> proto ---

func toProtoNote(note *domain.Note) *notesv1.Note {
	if note == nil {
		return nil
	}

	tags := make([]*notesv1.Tag, 0, len(note.Tags))
	for i := range note.Tags {
		tags = append(tags, toProtoTag(&note.Tags[i]))
	}

	return &notesv1.Note{
		Id:        int64(note.ID),
		UserId:    int64(note.UserID),
		Title:     note.Title,
		Body:      note.Body,
		IsWelcome: note.IsWelcome,
		Tags:      tags,
		CreatedAt: timestamppb.New(note.CreatedAt),
		UpdatedAt: timestamppb.New(note.UpdatedAt),
	}
}

func toProtoTag(tag *domain.Tag) *notesv1.Tag {
	if tag == nil {
		return nil
	}
	return &notesv1.Tag{
		Id:   int64(tag.ID),
		Name: tag.Name,
	}
}
