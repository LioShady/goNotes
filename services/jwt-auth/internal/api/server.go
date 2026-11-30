package api

import (
	"encoding/json"
	"errors"
	"goNotes/services/jwt-auth/internal/auth"
	"goNotes/services/jwt-auth/internal/domain"
	"log"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	Addr              string
	RefreshCookieName string
	RefreshTTL        time.Duration
	CookieSecure      bool
}

type Server struct {
	auth   *auth.Service
	logger *log.Logger
	cfg    Config
}

func New(authService *auth.Service, logger *log.Logger, cfg Config) *Server {
	if cfg.Addr == "" {
		cfg.Addr = ":8080"
	}
	if cfg.RefreshCookieName == "" {
		cfg.RefreshCookieName = "refresh_token"
	}
	if cfg.RefreshTTL == 0 {
		cfg.RefreshTTL = 30 * 24 * time.Hour
	}

	return &Server{
		auth:   authService,
		logger: logger,
		cfg:    cfg,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", method(http.MethodGet, s.health))
	mux.HandleFunc("/auth/register", method(http.MethodPost, s.register))
	mux.HandleFunc("/auth/login", method(http.MethodPost, s.login))
	mux.HandleFunc("/auth/refresh", method(http.MethodPost, s.refresh))
	mux.HandleFunc("/auth/me", s.authenticate(method(http.MethodGet, s.me)))
	mux.HandleFunc("/auth/logout", method(http.MethodPost, s.logout))

	return mux
}

func (s *Server) ListenAndServe() error {
	server := &http.Server{
		Addr:              s.cfg.Addr,
		Handler:           s.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return server.ListenAndServe()
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request"+err.Error())
		return
	}

	result, err := s.auth.Register(r.Context(), req.Login, req.Name, req.Password)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}

	s.setRefreshCookie(w, result.RefreshToken, result.RefreshExp)
	writeJSON(w, http.StatusCreated, toAuthResponse(result))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}

	result, err := s.auth.Login(r.Context(), req.Login, req.Password)
	if err != nil {
		s.writeServiceError(w, err)
		return
	}

	s.setRefreshCookie(w, result.RefreshToken, result.RefreshExp)
	writeJSON(w, http.StatusOK, toAuthResponse(result))
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(s.cfg.RefreshCookieName)
	if err != nil || cookie.Value == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	result, err := s.auth.Refresh(r.Context(), cookie.Value)
	if err != nil {
		s.clearRefreshCookie(w)
		s.writeServiceError(w, err)
		return
	}

	s.setRefreshCookie(w, result.RefreshToken, result.RefreshExp)
	writeJSON(w, http.StatusOK, toAuthResponse(result))
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	accessToken := bearerToken(r.Header.Get("Authorization"))
	if accessToken == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	s.logger.Println("getting claims")
	claims, ok := getClaims(r)
	if !ok {
		s.writeServiceError(w, errors.New("unable to parse claims"))
	}

	writeJSON(w, http.StatusOK, claims)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(s.cfg.RefreshCookieName)
	if err != nil || cookie.Value == "" {
		s.clearRefreshCookie(w)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if err := s.auth.Logout(r.Context(), cookie.Value); err != nil {
		s.clearRefreshCookie(w)
		s.writeServiceError(w, err)
		return
	}

	s.clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func getClaims(r *http.Request) (domain.AccessClaims, bool) {
	res, ok := r.Context().Value(accessClaimsContextKey).(domain.AccessClaims)
	return res, ok
}

func (s *Server) setRefreshCookie(w http.ResponseWriter, token string, exp time.Time) {
	maxAge := int(time.Until(exp).Seconds())
	if maxAge < 0 {
		maxAge = 0
	}

	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.RefreshCookieName,
		Value:    token,
		Path:     "/auth",
		Expires:  exp,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     s.cfg.RefreshCookieName,
		Value:    "",
		Path:     "/auth",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (s *Server) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		writeError(w, http.StatusUnauthorized, "invalid credentials")
	case errors.Is(err, domain.ErrUnauthorized),
		errors.Is(err, domain.ErrInvalidToken),
		errors.Is(err, domain.ErrMissingToken),
		errors.Is(err, domain.ErrSessionExpired),
		errors.Is(err, domain.ErrSessionRevoked),
		errors.Is(err, domain.ErrTokenReuse):
		writeError(w, http.StatusUnauthorized, "unauthorized")
	case errors.Is(err, domain.ErrUserAlreadyExists):
		writeError(w, http.StatusConflict, "user already exists")
	default:
		if s.logger != nil {
			s.logger.Printf("api error: %v", err)
		}
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

type registerRequest struct {
	Login    string `json:"login"`
	Name     string `json:"name"`
	Password string `json:"password"`
}

type loginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type authResponse struct {
	AccessToken string    `json:"access_token"`
	AccessExp   time.Time `json:"access_exp"`
	RefreshExp  time.Time `json:"refresh_exp"`
}

func toAuthResponse(result auth.LoginResult) authResponse {
	return authResponse{
		AccessToken: result.AccessToken,
		AccessExp:   result.AccessExp,
		RefreshExp:  result.RefreshExp,
	}
}

type errorResponse struct {
	Error string `json:"error"`
}

func readJSON(r *http.Request, dst interface{}) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return ""
	}

	return strings.TrimSpace(strings.TrimPrefix(header, prefix))
}
