package middleware

import (
	"context"
	"database/sql"
	"errors"
	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/jwt"
	"manaduitnya-go/pkg/response"
	"net/http"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type contextKey string

const (
	UserIDKey   contextKey = "user_id"
	UserRoleKey contextKey = "user_role"
)
const RefreshedTokenHeader = "X-Refreshed-Token"

func AuthJWT(db *sqlx.DB, jwtSecret string, expireHours int, idleHours int) func(http.Handler) http.Handler {
	if idleHours <= 0 {
		idleHours = expireHours
	}
	idleDuration := time.Duration(idleHours) * time.Hour
	refreshWindow := idleDuration / 2

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				response.Error(w, http.StatusUnauthorized, apperror.New("header Authorization dengan Bearer token wajib diisi"))
				return
			}

			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			claims, err := jwt.ValidateToken(tokenStr, jwtSecret)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, err)
				return
			}
			if claims == nil {
				response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
				return
			}

			var lastActivity time.Time
			err = db.GetContext(r.Context(), &lastActivity, `SELECT last_activity_at FROM users WHERE id = $1`, claims.UserID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					response.Error(w, http.StatusUnauthorized, apperror.New("sesi tidak valid, silakan login ulang"))
					return
				}
				response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
				return
			}

			if time.Since(lastActivity) > idleDuration {
				response.Error(w, http.StatusUnauthorized, apperror.New("sesi berakhir karena tidak ada aktivitas, silakan login ulang"))
				return
			}

			if _, err := db.ExecContext(r.Context(), `
				UPDATE users SET last_activity_at = NOW()
				WHERE id = $1 AND last_activity_at < NOW() - INTERVAL '1 minute'`, claims.UserID); err != nil {
				response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
				return
			}

			if claims.ExpiresAt != nil && time.Until(claims.ExpiresAt.Time) < refreshWindow {
				if newToken, err := jwt.GenerateToken(claims.UserID, claims.Role, jwtSecret, expireHours); err == nil {
					w.Header().Set(RefreshedTokenHeader, newToken)
					w.Header().Set("Access-Control-Expose-Headers", RefreshedTokenHeader)
				}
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

func AuthAPIKey(db *sqlx.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			apiKey := strings.TrimSpace(r.Header.Get("X-API-Key"))
			if apiKey == "" {
				response.Error(w, http.StatusUnauthorized, apperror.New("header X-API-Key wajib diisi"))
				return
			}

			var user struct {
				ID   string `db:"id"`
				Role string `db:"role"`
			}
			err := db.GetContext(r.Context(), &user, `SELECT id, role FROM users WHERE shortcut_api_key = $1`, apiKey)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					response.Error(w, http.StatusUnauthorized, apperror.New("X-API-Key tidak valid"))
					return
				}
				response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, user.ID)
			ctx = context.WithValue(ctx, UserRoleKey, user.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireUserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	userID := GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token invalid"))
		return "", false
	}

	return userID, true
}
