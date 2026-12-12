// utils/auth.go
package utils

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"anshumanbiswas.com/blog/models"
)

type sessionKey struct {
	service      *models.SessionService
	email, token string
}

// WithSessionLookup shares verification between the page and analytics for this request only.
func WithSessionLookup(r *http.Request, service *models.SessionService) *http.Request {
	email, err := ReadCookie(r, CookieUserEmail)
	if err != nil {
		return r
	}
	token, _ := ReadCookie(r, CookieSession)
	lookup := sync.OnceValues(func() (*models.User, error) { return service.User(token, email) })
	return r.WithContext(context.WithValue(r.Context(), sessionKey{service, email, token}, lookup))
}

func IsUserLoggedIn(r *http.Request, sessionService *models.SessionService) (*models.User, error) {
	token, _ := ReadCookie(r, CookieSession)
	email, err := ReadCookie(r, CookieUserEmail)

	if err != nil {
		return nil, err
	}
	if lookup, ok := r.Context().Value(sessionKey{sessionService, email, token}).(func() (*models.User, error)); ok {
		user, err := lookup()
		if err != nil {
			return nil, err
		}
		copyUser := *user
		return &copyUser, nil
	}
	return sessionService.User(token, email)
}

// GetClientIP extracts the real client IP from the request, checking
// X-Forwarded-For and X-Real-IP headers before falling back to RemoteAddr.
func GetClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if idx := strings.Index(xff, ","); idx != -1 {
			return strings.TrimSpace(xff[:idx])
		}
		return strings.TrimSpace(xff)
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	// Strip port from RemoteAddr if present
	addr := r.RemoteAddr
	if idx := strings.LastIndex(addr, ":"); idx != -1 {
		return addr[:idx]
	}
	return addr
}
