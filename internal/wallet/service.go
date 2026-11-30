package wallet

import "github.com/jmoiron/sqlx"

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
