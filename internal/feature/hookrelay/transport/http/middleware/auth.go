package middleware

import (
	"context"
	"net/http"
	"strings"

	"hookrelay/internal/feature/hookrelay/transport/http/response"
)

type Authenticator interface {
	Authenticate(context.Context, string) (int64, error)
}

type contextKey string

const userIDKey contextKey = "hookrelay_user_id"

func RequireAuth(authenticator Authenticator, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := strings.TrimSpace(r.Header.Get("Authorization"))
		if !strings.HasPrefix(header, "Bearer ") {
			response.Error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}

		token := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		if token == "" {
			response.Error(w, http.StatusUnauthorized, "missing bearer token")
			return
		}

		userID, err := authenticator.Authenticate(r.Context(), token)
		if err != nil {
			response.Error(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey, userID)))
	})
}

func UserID(ctx context.Context) int64 {
	userID, _ := ctx.Value(userIDKey).(int64)
	return userID
}
