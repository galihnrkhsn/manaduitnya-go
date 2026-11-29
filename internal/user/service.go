package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/jwt"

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
	ErrUserNotFound       = errors.New("user tidak ditemukan")
	ErrInvalidCredentials = errors.New("username/email atau password salah")
	ErrEmailTaken         = errors.New("email sudah terdaftar")
	ErrUsernameTaken      = errors.New("username sudah digunakan")
	ErrPasswordMismatch   = errors.New("password lama tidak sesuai")
)

// ValidationError menandai kesalahan input sehingga handler dapat
// memetakannya ke HTTP 400 tanpa mencocokkan pesan error.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

type Service struct {
	db             *sqlx.DB
	jwtSecret      string
	jwtExpireHours int
}

func NewService(db *sqlx.DB, jwtSecret string, jwtExpireHours int) *Service {
	return &Service{
		db:             db,
		jwtSecret:      jwtSecret,
		jwtExpireHours: jwtExpireHours,
	}
}

// Register membuat user baru, menyimpan password dalam bentuk bcrypt,
// lalu langsung menerbitkan access token (auto-login).
func (s *Service) Register(ctx context.Context, req UserRegisterRequest) (*AuthResponse, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.ToLower(strings.TrimSpace(req.Username))

	if err := validateRegister(name, email, username, req.Password); err != nil {
		return nil, err
	}

	if err := s.ensureUnique(ctx, email, username); err != nil {
		return nil, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	shortcutKey, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	var u User
	err = s.db.QueryRowxContext(ctx, `
		INSERT INTO users (name, email, username, password, shortcut_api_key)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, email, username, password, shortcut_api_key, created_at, updated_at`,
		name, email, username, string(hash), shortcutKey,
	).StructScan(&u)
	if err != nil {
		return nil, s.translateUniqueError(err)
	}

	token, err := s.issueToken(u)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: u}, nil
}

// Login menerima username atau email pada field yang sama.
func (s *Service) Login(ctx context.Context, req UserLoginRequest) (*AuthResponse, error) {
	identifier := strings.ToLower(strings.TrimSpace(req.Username))
	if identifier == "" || req.Password == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "username/email dan password wajib diisi"})
	}

	var u User
	err := s.db.GetContext(ctx, &u, `
		SELECT id, name, email, username, password, shortcut_api_key, created_at, updated_at
		FROM users
		WHERE lower(username) = $1 OR lower(email) = $1
		LIMIT 1`, identifier)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrInvalidCredentials)
		}
		return nil, apperror.Wrap(err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(req.Password)); err != nil {
		return nil, apperror.Wrap(ErrInvalidCredentials)
	}

	token, err := s.issueToken(u)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{Token: token, User: u}, nil
}

func (s *Service) GetProfile(ctx context.Context, userID string) (*User, error) {
	var u User
	err := s.db.GetContext(ctx, &u, `
		SELECT id, name, email, username, password, shortcut_api_key, created_at, updated_at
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

// UpdateProfile hanya mengubah field yang dikirim (string tidak kosong).
func (s *Service) UpdateProfile(ctx context.Context, userID string, req UserUpdateRequest) (*User, error) {
	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.ToLower(strings.TrimSpace(req.Username))

	if name == "" && email == "" && username == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "tidak ada data yang diubah"})
	}
	if name != "" && len(name) < minNameLength {
		return nil, apperror.Wrap(&ValidationError{Message: fmt.Sprintf("nama minimal %d karakter", minNameLength)})
	}
	if email != "" && !isValidEmail(email) {
		return nil, apperror.Wrap(&ValidationError{Message: "format email tidak valid"})
	}
	if username != "" && len(username) < minUsernameLength {
		return nil, apperror.Wrap(&ValidationError{Message: fmt.Sprintf("username minimal %d karakter", minUsernameLength)})
	}

	if err := s.ensureUniqueExcept(ctx, userID, email, username); err != nil {
		return nil, err
	}

	var u User
	err := s.db.QueryRowxContext(ctx, `
		UPDATE users SET
			name = COALESCE(NULLIF($1, ''), name),
			email = COALESCE(NULLIF($2, ''), email),
			username = COALESCE(NULLIF($3, ''), username),
			updated_at = NOW()
		WHERE id = $4
		RETURNING id, name, email, username, password, shortcut_api_key, created_at, updated_at`,
		name, email, username, userID,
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

// RegenerateShortcutKey membuat ulang API key yang dipakai iOS Shortcuts,
// sehingga key lama otomatis tidak berlaku. Panjang key 64 karakter
// (kolom shortcut_api_key varchar(64)).
func (s *Service) RegenerateShortcutKey(ctx context.Context, userID string) (*ShortcutKeyResponse, error) {
	newKey, err := jwt.GenerateRefreshToken()
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	var shortcutKey string
	err = s.db.GetContext(ctx, &shortcutKey, `
		UPDATE users SET shortcut_api_key = $1, updated_at = NOW()
		WHERE id = $2
		RETURNING shortcut_api_key`, newKey, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrUserNotFound)
		}
		return nil, apperror.Wrap(err)
	}

	return &ShortcutKeyResponse{ShortcutApiKey: shortcutKey}, nil
}

func (s *Service) issueToken(u User) (string, error) {
	token, err := jwt.GenerateToken(u.ID, RoleUser, s.jwtSecret, s.jwtExpireHours)
	if err != nil {
		return "", apperror.Wrap(err)
	}
	return token, nil
}

func (s *Service) ensureUnique(ctx context.Context, email, username string) error {
	var emailExists bool
	if err := s.db.GetContext(ctx, &emailExists, `SELECT EXISTS(SELECT 1 FROM users WHERE lower(email) = $1)`, email); err != nil {
		return apperror.Wrap(err)
	}
	if emailExists {
		return apperror.Wrap(ErrEmailTaken)
	}

	var usernameExists bool
	if err := s.db.GetContext(ctx, &usernameExists, `SELECT EXISTS(SELECT 1 FROM users WHERE lower(username) = $1)`, username); err != nil {
		return apperror.Wrap(err)
	}
	if usernameExists {
		return apperror.Wrap(ErrUsernameTaken)
	}

	return nil
}

func (s *Service) ensureUniqueExcept(ctx context.Context, userID, email, username string) error {
	if email != "" {
		var exists bool
		if err := s.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM users WHERE lower(email) = $1 AND id <> $2)`, email, userID); err != nil {
			return apperror.Wrap(err)
		}
		if exists {
			return apperror.Wrap(ErrEmailTaken)
		}
	}

	if username != "" {
		var exists bool
		if err := s.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM users WHERE lower(username) = $1 AND id <> $2)`, username, userID); err != nil {
			return apperror.Wrap(err)
		}
		if exists {
			return apperror.Wrap(ErrUsernameTaken)
		}
	}

	return nil
}

// translateUniqueError menangani balapan (race) saat dua request mendaftar
// bersamaan: constraint unik PostgreSQL diterjemahkan ke error domain.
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

func validateRegister(name, email, username, password string) error {
	if name == "" {
		return apperror.Wrap(&ValidationError{Message: "nama wajib diisi"})
	}
	if len(name) < minNameLength {
		return apperror.Wrap(&ValidationError{Message: fmt.Sprintf("nama minimal %d karakter", minNameLength)})
	}
	if email == "" {
		return apperror.Wrap(&ValidationError{Message: "email wajib diisi"})
	}
	if !isValidEmail(email) {
		return apperror.Wrap(&ValidationError{Message: "format email tidak valid"})
	}
	if username == "" {
		return apperror.Wrap(&ValidationError{Message: "username wajib diisi"})
	}
	if len(username) < minUsernameLength {
		return apperror.Wrap(&ValidationError{Message: fmt.Sprintf("username minimal %d karakter", minUsernameLength)})
	}
	if len(password) < minPasswordLength {
		return apperror.Wrap(&ValidationError{Message: fmt.Sprintf("password minimal %d karakter", minPasswordLength)})
	}
	return nil
}

func isValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}


