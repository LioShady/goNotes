package api

import (
	"context"
	"net/http"
	"slices"
)

type contextKey string

const accessClaimsContextKey contextKey = "access_claims"

func method(expected string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != expected {
			w.Header().Set("Allow", expected)
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		next(w, r)
	}
}

func (s *Server) authenticate(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.logger.Printf("auth user: %s %s", r.Method, r.URL.Path)

		accessToken := bearerToken(r.Header.Get("Authorization"))

		claims, err := s.auth.Authenticate(r.Context(), accessToken)
		ctx := context.WithValue(r.Context(), accessClaimsContextKey, claims)
		if err != nil {
			s.writeServiceError(w, err)
			return
		}
		s.logger.Printf("auth success %s %s", r.Method, r.URL.Path)

		next(w, r.WithContext(ctx))
	}
}

func (s *Server) authenticateWithRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		accessToken := bearerToken(r.Header.Get("Authorization"))
		if accessToken == "" {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		claims, err := s.auth.Authenticate(r.Context(), accessToken)
		if err != nil {
			s.writeServiceError(w, err)
			return
		}
		roles := claims.Roles

		if slices.Contains(roles, role) {
			next(w, r)
		} else {
			writeError(w, http.StatusForbidden, "forbidden")
		}
	}
}
