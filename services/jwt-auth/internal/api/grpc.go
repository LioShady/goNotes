package api

import (
	"context"
	"errors"
	"goNotes/gen/proto/auth/v1"
	"goNotes/services/jwt-auth/internal/auth"
	"goNotes/services/jwt-auth/internal/domain"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// GRPCServer реализует сгенерированный интерфейс authv1.AuthServiceServer
type GRPCServer struct {
	authv1.UnimplementedAuthServiceServer
	auth   *auth.Service
	logger *log.Logger
}

func NewGRPCServer(authService *auth.Service, logger *log.Logger) *GRPCServer {
	return &GRPCServer{
		auth:   authService,
		logger: logger,
	}
}

func (s *GRPCServer) Register(ctx context.Context, req *authv1.RegisterRequest) (*authv1.AuthResponse, error) {
	result, err := s.auth.Register(ctx, req.Login, req.Name, req.Password)
	if err != nil {
		return nil, s.mapError(err)
	}
	return toGRPCAuthResponse(result), nil
}

func (s *GRPCServer) Login(ctx context.Context, req *authv1.LoginRequest) (*authv1.AuthResponse, error) {
	result, err := s.auth.Login(ctx, req.Login, req.Password)
	if err != nil {
		return nil, s.mapError(err)
	}
	return toGRPCAuthResponse(result), nil
}

func (s *GRPCServer) Refresh(ctx context.Context, req *authv1.RefreshRequest) (*authv1.AuthResponse, error) {
	if req.RefreshToken == "" {
		return nil, status.Error(codes.Unauthenticated, "missing refresh token")
	}

	result, err := s.auth.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, s.mapError(err)
	}
	return toGRPCAuthResponse(result), nil
}

func (s *GRPCServer) Logout(ctx context.Context, req *authv1.LogoutRequest) (*authv1.LogoutResponse, error) {
	if req.RefreshToken != "" {
		if err := s.auth.Logout(ctx, req.RefreshToken); err != nil {
			return nil, s.mapError(err)
		}
	}
	return &authv1.LogoutResponse{}, nil
}

func (s *GRPCServer) Me(ctx context.Context, req *authv1.MeRequest) (*authv1.MeResponse, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	tokens := md.Get("x-authorization")
	if len(tokens) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing token")
	}

	accessToken := tokens[0]
	if len(accessToken) > 7 && accessToken[:7] == "Bearer " {
		accessToken = accessToken[7:]
	}

	claims, err := s.auth.Authenticate(ctx, accessToken)
	if err != nil {
		return nil, s.mapError(err)
	}

	return &authv1.MeResponse{
		UserId: int64(claims.UserID),
		Roles:  claims.Roles,
	}, nil
}

// --- Вспомогательные функции ---

func toGRPCAuthResponse(result auth.LoginResult) *authv1.AuthResponse {
	return &authv1.AuthResponse{
		AccessToken:    result.AccessToken,
		RefreshToken:   result.RefreshToken,
		AccessExpUnix:  result.AccessExp.Unix(),
		RefreshExpUnix: result.RefreshExp.Unix(),
	}
}

// mapError переводит доменные ошибки в gRPC статусы, чтобы Gateway мог их правильно обработать
func (s *GRPCServer) mapError(err error) error {
	switch {
	case err == nil:
		return nil
	case isErr(err, domain.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, "invalid credentials")
	case isErr(err, domain.ErrUnauthorized),
		isErr(err, domain.ErrInvalidToken),
		isErr(err, domain.ErrMissingToken),
		isErr(err, domain.ErrSessionExpired),
		isErr(err, domain.ErrSessionRevoked),
		isErr(err, domain.ErrTokenReuse):
		return status.Error(codes.Unauthenticated, "unauthorized")
	case isErr(err, domain.ErrUserAlreadyExists):
		return status.Error(codes.AlreadyExists, "user already exists")
	default:
		if s.logger != nil {
			s.logger.Printf("gRPC internal error: %v", err)
		}
		return status.Error(codes.Internal, "internal server error")
	}
}

func isErr(err error, target error) bool {
	return errors.Is(err, target)
}

// LoggingInterceptor Интерсептор для логирования запросов
func LoggingInterceptor(logger *log.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		logger.Printf("gRPC method: %s, duration: %v, err: %v", info.FullMethod, time.Since(start), err)
		return resp, err
	}
}
