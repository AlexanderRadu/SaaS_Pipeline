package authentication

import (
	"SaaS_Pipeline/pkg/auth"
	"context"
	"net/http"
)

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userIDStr := r.Header.Get("X-User-Id")
		if userIDStr == "" {
			http.Error(w, "Unauthorized: missing X-User-Id header", http.StatusUnauthorized)
			return
		}

		ctxWithValue := context.WithValue(r.Context(), auth.UserIDKey, userIDStr)
		next.ServeHTTP(w, r.WithContext(ctxWithValue))
	})
}
