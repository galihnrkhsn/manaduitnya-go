package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"strings"
	"time"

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
	db             *sqlx.DB
	jwtSecret      string
	jwtExpireHours int
	verifyTTL      time.Duration
	mailer         Mailer
}

func NewService(db *sqlx.DB, cfg ServiceConfig, mailer Mailer) *Service {
	verifyTTL := cfg.VerifyTTL
	if verifyTTL <= 0 {
		verifyTTL = 15 * time.Minute
	}

	return &Service{
		db:             db,
		jwtSecret:      cfg.JWTSecret,
		jwtExpireHours: cfg.JWTExpireHours,
		verifyTTL:      verifyTTL,
		mailer:         mailer,
	}
}

func (s *Service) Register(ctx context.Context, req UserRegisterRequest) (*RegisterResponse, error) {
	name := strings.ToUpper(strings.TrimSpace(req.Name))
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

	verifyCode, err := generateVerificationCode()
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	verifyHash, err := bcrypt.GenerateFromPassword([]byte(verifyCode), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	verifyExpiresAt := time.Now().Add(s.verifyTTL)

	var u User
	err = s.db.QueryRowxContext(ctx, `
		INSERT INTO users (name, email, username, password, shortcut_api_key,
			email_verification_token, email_verification_expires_at, email_verification_attempts, last_activity_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 0, NOW())
		RETURNING id, name, email, username, password, shortcut_api_key, email_verified_at, created_at, updated_at`,
		name, email, username, string(hash), shortcutKey, string(verifyHash), verifyExpiresAt,
	).StructScan(&u)
	if err != nil {
		return nil, s.translateUniqueError(err)
	}

	verificationSent := true
	if err := s.sendVerificationEmail(ctx, u, verifyCode, verifyExpiresAt); err != nil {
		verificationSent = false
		log.Printf("gagal mengirim email konfirmasi ke %s: %v", u.Email, err)
	}

	return &RegisterResponse{Email: u.Email, VerificationSent: verificationSent}, nil
}

func (s *Service) Login(ctx context.Context, req UserLoginRequest) (*AuthResponse, error) {
	identifier := strings.ToLower(strings.TrimSpace(req.Username))
	if identifier == "" || req.Password == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "username/email dan password wajib diisi"})
	}

	var u User
	err := s.db.GetContext(ctx, &u, `
		SELECT id, name, email, username, password, shortcut_api_key, email_verified_at, created_at, updated_at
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

	if u.EmailVerifiedAt == nil {
		return nil, apperror.Wrap(ErrEmailNotVerified)
	}

	if _, err := s.db.ExecContext(ctx, `UPDATE users SET last_activity_at = NOW() WHERE id = $1`, u.ID); err != nil {
		return nil, apperror.Wrap(err)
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

	if err := s.ensureUniqueExcept(ctx, userID, username); err != nil {
		return nil, err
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

func (s *Service) VerifyEmail(ctx context.Context, req VerifyEmailRequest) (*User, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	code := strings.TrimSpace(req.Code)

	if email == "" || !isValidEmail(email) {
		return nil, apperror.Wrap(&ValidationError{Message: "format email tidak valid"})
	}
	if code == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "kode konfirmasi wajib diisi"})
	}
	if !isVerificationCodeFormat(code) {
		return nil, apperror.Wrap(ErrVerificationCodeInvalid)
	}

	var (
		userID     string
		verifiedAt *time.Time
		codeHash   *string
		codeExpiry *time.Time
		attempts   int
	)
	err := s.db.QueryRowxContext(ctx, `
		SELECT id, email_verified_at, email_verification_token,
			email_verification_expires_at, email_verification_attempts
		FROM users
		WHERE lower(email) = $1
		LIMIT 1`, email,
	).Scan(&userID, &verifiedAt, &codeHash, &codeExpiry, &attempts)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrVerificationCodeInvalid)
		}
		return nil, apperror.Wrap(err)
	}

	if verifiedAt != nil {
		return nil, apperror.Wrap(ErrEmailAlreadyVerified)
	}
	if codeHash == nil || *codeHash == "" || codeExpiry == nil || !codeExpiry.After(time.Now()) {
		return nil, apperror.Wrap(ErrVerificationCodeInvalid)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*codeHash), []byte(code)); err != nil {
		return nil, s.recordFailedVerificationAttempt(ctx, userID, attempts)
	}

	var u User
	err = s.db.QueryRowxContext(ctx, `
		UPDATE users SET
			email_verified_at = NOW(),
			email_verification_token = NULL,
			email_verification_expires_at = NULL,
			email_verification_attempts = 0,
			updated_at = NOW()
		WHERE id = $1
			AND email_verified_at IS NULL
		RETURNING id, name, email, username, password, shortcut_api_key, email_verified_at, created_at, updated_at`,
		userID,
	).StructScan(&u)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrEmailAlreadyVerified)
		}
		return nil, apperror.Wrap(err)
	}

	return &u, nil
}

func (s *Service) recordFailedVerificationAttempt(ctx context.Context, userID string, attempts int) error {
	attempts++

	if attempts >= verificationMaxAttempts {
		if _, err := s.db.ExecContext(ctx, `
			UPDATE users SET
				email_verification_token = NULL,
				email_verification_expires_at = NULL,
				email_verification_attempts = 0,
				updated_at = NOW()
			WHERE id = $1`, userID); err != nil {
			return apperror.Wrap(err)
		}
		return apperror.Wrap(ErrVerificationAttemptsExceeded)
	}

	if _, err := s.db.ExecContext(ctx, `
		UPDATE users SET email_verification_attempts = $1, updated_at = NOW()
		WHERE id = $2`, attempts, userID); err != nil {
		return apperror.Wrap(err)
	}

	return apperror.Wrap(ErrVerificationCodeInvalid)
}

func (s *Service) ResendVerification(ctx context.Context, req ResendVerificationRequest) error {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || !isValidEmail(email) {
		return apperror.Wrap(&ValidationError{Message: "format email tidak valid"})
	}

	var u User
	err := s.db.GetContext(ctx, &u, `
		SELECT id, name, email, username, password, shortcut_api_key, email_verified_at, created_at, updated_at
		FROM users
		WHERE lower(email) = $1
		LIMIT 1`, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		return apperror.Wrap(err)
	}
	if u.EmailVerifiedAt != nil {
		return apperror.Wrap(ErrEmailAlreadyVerified)
	}

	verifyCode, err := generateVerificationCode()
	if err != nil {
		return apperror.Wrap(err)
	}
	verifyHash, err := bcrypt.GenerateFromPassword([]byte(verifyCode), bcrypt.DefaultCost)
	if err != nil {
		return apperror.Wrap(err)
	}
	verifyExpiresAt := time.Now().Add(s.verifyTTL)

	if _, err := s.db.ExecContext(ctx, `
		UPDATE users SET
			email_verification_token = $1,
			email_verification_expires_at = $2,
			email_verification_attempts = 0,
			updated_at = NOW()
		WHERE id = $3`,
		string(verifyHash), verifyExpiresAt, u.ID,
	); err != nil {
		return apperror.Wrap(err)
	}

	if err := s.sendVerificationEmail(ctx, u, verifyCode, verifyExpiresAt); err != nil {
		return apperror.Wrap(err)
	}

	return nil
}

func (s *Service) sendVerificationEmail(ctx context.Context, u User, code string, expiresAt time.Time) error {
	if s.mailer == nil {
		log.Printf("[email] mailer belum dikonfigurasi, kode konfirmasi untuk %s: %s", u.Email, code)
		return nil
	}

	return s.mailer.SendVerificationEmail(ctx, u.Email, u.Name, code, expiresAt)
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

func (s *Service) ensureUniqueExcept(ctx context.Context, userID, username string) error {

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
