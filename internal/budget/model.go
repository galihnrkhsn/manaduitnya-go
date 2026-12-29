package budget

import (
	"time"

	"github.com/shopspring/decimal"
)

type BudgetItem struct {
	ID           string          `db:"id" json:"id"`
	CategoryID   string          `db:"category_id" json:"category_id"`
	CategoryName string          `db:"category_name" json:"category_name"`
	Month        int             `db:"month" json:"month"`
	Year         int             `db:"year" json:"year"`
	LimitAmount  decimal.Decimal `db:"limit_amount" json:"limit_amount"`
	SpentAmount  decimal.Decimal `db:"spent_amount" json:"spent_amount"`
	Percetage    float64         `json:"percentage"`
}

type UpsertBudgetReq struct {
	CategoryID string          `json:"category_id"`
	Month      int             `json:"month"`
	Year       int             `json:"year"`
	Amount     decimal.Decimal `json:"amount"`
}

type Budget struct {
	ID         string          `db:"id" json:"id"`
	UserID     string          `db:"user_id" json:"user_id"`
	CategoryID string          `db:"category_id" json:"category_id"`
	Month      int             `db:"month" json:"month"`
	Year       int             `db:"year" json:"year"`
	Amount     decimal.Decimal `db:"amount" json:"amount"`
	CreatedAt  time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time       `db:"updated_at" json:"updated_at"`
}
