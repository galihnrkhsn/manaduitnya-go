package wallet

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"manaduitnya-go/pkg/apperror"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
)

var (
	ErrNameTaken = errors.New("nama sudah digunakan")
)

type ValidationError struct {
	Message string
}

type Service struct {
	db *sqlx.DB
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewService(db *sqlx.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) Create(ctx context.Context, userID string, req WalletCreateRequest) (*Wallet, error) {
	name := strings.ToUpper(strings.TrimSpace(req.Name))
	if name == "" || req.Type == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "Nama & tipe Wajib diisi."})
	}

	var w Wallet
	err := s.db.QueryRowxContext(ctx, `
		INSERT INTO wallets
			(user_id, name, type, balance, is_liquid, is_active)
		VALUES
			($1, $2, $3, $4, $5, $6)
		RETURNING id, name, type, balance, is_liquid, is_active, created_at, updated_at
	`, userID, name, req.Type, req.Balance, req.IsLiquid, req.IsActive,
	).StructScan(&w)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrNameTaken)
		}
		return nil, s.translateUniqueError(err)
	}

	return &w, nil
}

func (s *Service) translateUniqueError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch {
		case strings.Contains(pgErr.ConstraintName, "name"):
			return apperror.Wrap(ErrNameTaken)
		}
	}
	return apperror.Wrap(err)
}
