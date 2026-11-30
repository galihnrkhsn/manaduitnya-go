package category

import (
	"context"
	"database/sql"
	"errors"
	"manaduitnya-go/pkg/apperror"
	"strings"

	"github.com/jmoiron/sqlx"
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

func (s *Service) Create(ctx context.Context, userID string, req CategoriCreateRequest) (*Category, error) {
	name := strings.ToUpper(strings.TrimSpace(req.Name))
	if name == "" || req.Type == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "Nama & Tipe Wajib diisi"})
	}

	var c Category
	err := s.db.QueryRowxContext(ctx, `
		INSERT INTO categories
			(user_id, name, type, icon, color, is_essential)
		VALUES
			($1,$2,$3,$4,$5,$6)
		RETURNING id, user_id, name, type, icon, color, is_essential, created_at
	`, userID, name, req.Type, req.Color, req.Icon, req.IsEssential).StructScan(&c)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(err)
		}

		return nil, apperror.Wrap(err)
	}

	return &c, nil
}
