package middleware

import (
	"context"
	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/jwt"
	"manaduitnya-go/pkg/response"
	"net/http"
	"strings"
)

type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	UserRoleKey contextKey = "user_role"
)

func AuthJWT(JWTSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, apperror.New("header Authorization dengan Bearer token wajib diisi"))
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwt.ValidateToken(tokenStr, JWTSecret)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, err)
				return
			}
			if claims == nil {
				response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserId(ctx context.Context) string {
	if val, ok := ctx.Value(UserIDKey).(string); ok {
		return val
	}
	return ""
}

func GetUserRole(ctx context.Context) string {
	if val, ok := ctx.Value(UserRoleKey).(string); ok {
		return strings.ToUpper(val)
	}
	return ""
}

// RequireRole membatasi akses endpoint berdasarkan peran (OWNER, ADMIN, CASHIER, WAREHOUSE).
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[strings.ToUpper(strings.TrimSpace(role))] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := allowed[GetUserRole(r.Context())]; !ok {
				response.Error(w, http.StatusForbidden, apperror.New("Anda tidak memiliki hak akses untuk aksi ini"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
