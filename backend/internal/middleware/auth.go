package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"pengajuan-cuti/backend/internal/auth"
	"pengajuan-cuti/backend/internal/httpapi"
	"pengajuan-cuti/backend/internal/model"
)

type contextKey struct{}

func AuthRequired(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := strings.Fields(r.Header.Get("Authorization"))
			if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
				writeAuthError(w, http.StatusUnauthorized, "Token tidak ada atau tidak valid")
				return
			}

			principal, err := auth.ParseToken(header[1], []byte(secret))
			if err != nil {
				writeAuthError(w, http.StatusUnauthorized, "Token tidak valid atau kedaluwarsa")
				return
			}
			ctx := context.WithValue(r.Context(), contextKey{}, principal)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RoleRequired(required model.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			principal, ok := PrincipalFromContext(r.Context())
			if !ok {
				writeAuthError(w, http.StatusUnauthorized, "Autentikasi diperlukan")
				return
			}
			if principal.Role != required {
				writeAuthError(w, http.StatusForbidden, "Role tidak memiliki akses")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func PrincipalFromContext(ctx context.Context) (auth.Principal, bool) {
	principal, ok := ctx.Value(contextKey{}).(auth.Principal)
	return principal, ok
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
	if err := httpapi.WriteJSON(w, status, message, nil, nil); err != nil {
		log.Printf("write authentication error response: %v", err)
	}
}
