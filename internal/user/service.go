package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"manaduitnya-go/pkg/apperror"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
)

const (
	minPasswordLength = 8
	minUsernameLength = 3
	minNameLength     = 2
)

var (
	ErrUserNotFound                 = errors.New("user tidak ditemukan")
	ErrInvalidCredentials           = errors.New("username/email atau password salah")
	ErrEmailTaken                   = errors.New("email sudah terdaftar")
	ErrUsernameTaken                = errors.New("username sudah digunakan")
	ErrPasswordMismatch             = errors.New("password lama tidak sesuai")
	ErrEmailNotVerified             = errors.New("email belum dikonfirmasi, cek kotak masuk email Anda")
	ErrEmailAlreadyVerified         = errors.New("email sudah dikonfirmasi")
	ErrVerificationCodeInvalid      = errors.New("kode konfirmasi tidak valid atau sudah kedaluwarsa")
	ErrVerificationAttemptsExceeded = errors.New("terlalu banyak percobaan kode konfirmasi, silakan minta kode baru")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type ServiceConfig struct {
	JWTSecret      string
	JWTExpireHours int
	VerifyTTL      time.Duration
}

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GetProfile(ctx context.Context, userID string) (*User, error) {
	var u User
	err := s.db.GetContext(ctx, &u, `
		SELECT id, name, email, username, password, shortcut_api_key, email_verified_at, created_at, updated_at
		FROM users
		WHERE id = $1`, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrUserNotFound)
		}
		return nil, apperror.Wrap(err)
	}

	return &u, nil
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, req UserUpdateRequest) (*User, error) {
	name := strings.ToUpper(strings.TrimSpace(req.Name))
	username := strings.ToLower(strings.TrimSpace(req.Username))

	if name == "" && username == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "tidak ada data yang diubah"})
	}
	if name != "" && len(name) < minNameLength {
		return nil, apperror.Wrap(&ValidationError{Message: fmt.Sprintf("nama minimal %d karakter", minNameLength)})
	}
	if username != "" && len(username) < minUsernameLength {
		return nil, apperror.Wrap(&ValidationError{Message: fmt.Sprintf("username minimal %d karakter", minUsernameLength)})
	}

	var u User
	err := s.db.QueryRowxContext(ctx, `
		UPDATE users SET
			name = COALESCE(NULLIF($1, ''), name),
			username = COALESCE(NULLIF($2, ''), username),
			updated_at = NOW()
		WHERE id = $3
		RETURNING id, name, email, username, password, shortcut_api_key, email_verified_at, created_at, updated_at`,
		name, username, userID,
	).StructScan(&u)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrUserNotFound)
		}
		return nil, s.translateUniqueError(err)
	}

	return &u, nil
}

func (s *Service) ChangePassword(ctx context.Context, userID string, req UserChangePasswordRequest) error {
	if req.OldPassword == "" || req.NewPassword == "" {
		return apperror.Wrap(&ValidationError{Message: "password lama dan password baru wajib diisi"})
	}
	if len(req.NewPassword) < minPasswordLength {
		return apperror.Wrap(&ValidationError{Message: fmt.Sprintf("password baru minimal %d karakter", minPasswordLength)})
	}

	var currentHash string
	err := s.db.GetContext(ctx, &currentHash, `SELECT password FROM users WHERE id = $1`, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.Wrap(ErrUserNotFound)
		}
		return apperror.Wrap(err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(req.OldPassword)); err != nil {
		return apperror.Wrap(ErrPasswordMismatch)
	}

	newHash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return apperror.Wrap(err)
	}

	res, err := s.db.ExecContext(ctx, `UPDATE users SET password = $1, updated_at = NOW() WHERE id = $2`, string(newHash), userID)
	if err != nil {
		return apperror.Wrap(err)
	}
	if affected, err := res.RowsAffected(); err != nil || affected == 0 {
		return apperror.Wrap(ErrUserNotFound)
	}

	return nil
}

func (s *Service) translateUniqueError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch {
		case strings.Contains(pgErr.ConstraintName, "email"):
			return apperror.Wrap(ErrEmailTaken)
		case strings.Contains(pgErr.ConstraintName, "username"):
			return apperror.Wrap(ErrUsernameTaken)
		}
	}
	return apperror.Wrap(err)
}
