package auth

import (
	"context"
	"errors"
	"goNotes/services/jwt-auth/internal/broker"
	"goNotes/services/jwt-auth/internal/domain"
	"goNotes/services/jwt-auth/internal/hasher"
	"goNotes/services/jwt-auth/internal/storage"
	"time"
)

type RefreshStore interface {
	CreateSession(ctx context.Context, session *domain.AuthSession, refreshDigest string) error

	GetByRefreshDigest(ctx context.Context, refreshDigest string) (domain.AuthSession, error)

	RotateRefresh(
		ctx context.Context,
		oldDigest string,
		newDigest string,
		now time.Time,
		refreshExp time.Time,
	) (domain.AuthSession, domain.RotateResult, error)

	RevokeRefresh(ctx context.Context, refreshDigest string) error
}

type Service struct {
	store        *storage.Store
	refreshStore RefreshStore
	jwt          *JWTManager
	hasher       hasher.Hasher
	publisher    *broker.Publisher

	accessTTL     time.Duration
	refreshTTL    time.Duration
	refreshPepper []byte
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
	AccessExp    time.Time
	RefreshExp   time.Time
}

type Config struct {
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
	RefreshPepper []byte
}

func NewService(
	store *storage.Store,
	refreshStore RefreshStore,
	jwt *JWTManager,
	publisher *broker.Publisher,
	cfg Config,
) (*Service, error) {
	if cfg.AccessTTL == 0 {
		cfg.AccessTTL = 15 * time.Minute
	}
	if cfg.RefreshTTL == 0 {
		cfg.RefreshTTL = 30 * 24 * time.Hour
	}
	if len(cfg.RefreshPepper) == 0 {
		return nil, errors.New("no pepper provided")
	}

	return &Service{
		store:         store,
		refreshStore:  refreshStore,
		jwt:           jwt,
		publisher:     publisher,
		accessTTL:     cfg.AccessTTL,
		refreshTTL:    cfg.RefreshTTL,
		refreshPepper: cfg.RefreshPepper,
	}, nil
}

func (s *Service) Register(ctx context.Context, login, name, password string) (LoginResult, error) {
	user, err := s.store.AddUser(ctx, login, name, password)
	if err != nil {
		return LoginResult{}, err
	}

	// Отправка сообщения о регистрации в брокер
	if s.publisher != nil {
		go func(uID int64, uLogin string) {
			pubCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			if err := s.publisher.PublishUserRegistered(pubCtx, uID, uLogin); err != nil {
			}
		}(int64(user.ID), user.Login)
	}

	return s.generateLoginResult(ctx, user)
}

func (s *Service) Login(ctx context.Context, login, password string) (LoginResult, error) {
	user, err := s.store.GetUserByLogin(ctx, login)
	if err != nil {
		return LoginResult{}, domain.ErrInvalidCredentials
	}

	if !s.hasher.Verify(user.HashedPassword, password) {
		return LoginResult{}, domain.ErrInvalidCredentials
	}

	return s.generateLoginResult(ctx, &user)
}

func (s *Service) Authenticate(ctx context.Context, accessToken string) (domain.AccessClaims, error) {
	if accessToken == "" {
		return domain.AccessClaims{}, domain.ErrMissingToken
	}

	claims, err := s.jwt.ParseAndValidate(accessToken)
	if err != nil {
		return domain.AccessClaims{}, err
	}

	return claims, nil
}

func (s *Service) Refresh(ctx context.Context, oldRefreshToken string) (LoginResult, error) {
	if oldRefreshToken == "" {
		return LoginResult{}, domain.ErrMissingToken
	}

	oldRefreshHash := hasher.HMACSHA256Base64URL(oldRefreshToken, s.refreshPepper)

	refreshToken, err := hasher.GenerateOpaqueToken(32)
	if err != nil {
		return LoginResult{}, err
	}

	refreshHash := hasher.HMACSHA256Base64URL(refreshToken, s.refreshPepper)

	now := time.Now().UTC()
	refreshExp := now.Add(s.refreshTTL)

	session, result, err := s.refreshStore.RotateRefresh(
		ctx,
		oldRefreshHash,
		refreshHash,
		now,
		refreshExp,
	)
	if err != nil {
		return LoginResult{}, err
	}

	if result != domain.RotateOK {
		return LoginResult{}, rotateError(result)
	}

	accessToken, accessExp, err := s.jwt.Issue(domain.AccessClaims{
		UserID:    session.UserID,
		SessionID: session.ID,
		Login:     session.UserLogin,
		IssuedAt:  now,
		NotBefore: now,
		ExpiresAt: now.Add(s.accessTTL),
	})
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		AccessExp:    accessExp,
		RefreshExp:   refreshExp,
	}, nil
}

func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	refreshDigest := hasher.HMACSHA256Base64URL(refreshToken, s.refreshPepper)

	if err := s.refreshStore.RevokeRefresh(ctx, refreshDigest); err != nil {
		return err
	}

	return nil
}

func (s *Service) generateLoginResult(ctx context.Context, user *domain.User) (LoginResult, error) {
	sessionID, err := hasher.GenerateOpaqueToken(32)
	if err != nil {
		return LoginResult{}, err
	}

	now := time.Now().UTC()
	refreshExp := now.Add(s.refreshTTL)

	session := &domain.AuthSession{
		ID:        domain.SessionID(sessionID),
		UserID:    domain.UserID(user.ID),
		UserLogin: user.Login,
		Status:    domain.SessionActive,
		CreatedAt: now,
		ExpiresAt: refreshExp,
	}

	refreshToken, err := hasher.GenerateOpaqueToken(32)
	if err != nil {
		return LoginResult{}, err
	}
	refreshHash := hasher.HMACSHA256Base64URL(refreshToken, s.refreshPepper)

	if err := s.refreshStore.CreateSession(ctx, session, refreshHash); err != nil {
		return LoginResult{}, err
	}

	accessToken, accessExp, err := s.jwt.Issue(domain.AccessClaims{
		UserID:    domain.UserID(user.ID),
		SessionID: domain.SessionID(sessionID),
		Login:     user.Login,
		IssuedAt:  now,
		NotBefore: now,
		ExpiresAt: now.Add(s.accessTTL),
	})
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		AccessExp:    accessExp,
		RefreshExp:   refreshExp,
	}, nil
}

func rotateError(result domain.RotateResult) error {
	switch result {
	case domain.RotateNotFound:
		return domain.ErrInvalidToken
	case domain.RotateExpired:
		return domain.ErrSessionExpired
	case domain.RotateReused:
		return domain.ErrTokenReuse
	case domain.RotateInvalid:
		return domain.ErrInvalidToken
	case domain.RotateRevoked:
		return domain.ErrSessionRevoked
	default:
		return domain.ErrUnauthorized
	}
}
