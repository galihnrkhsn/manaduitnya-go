package budget

import (
	"context"
	"manaduitnya-go/pkg/apperror"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{db: db}
}

func (s *Service) List(ctx context.Context, userID string, month, year int) ([]BudgetItem, error) {
	if month == 0 || year == 0 {
		now := time.Now()
		month = int(now.Month())
		year = now.Year()
	}

	var items []BudgetItem
	query := `
		SELECT
			b.id,
			b.category_id,
			b.name AS category_name,
			b.month,
			b.year,
			b.amount AS limit_amount,
			COALESCE(t.spent, 0) AS spent_amount,
		FROM budgets b
		JOIN categories c ON c.id = b.category_id
		LEFT JOIN (
			SELECT 
				category_id,
				SUM(amount) AS spent
			FROM transactions
			WHERE user_id = $1
			AND type = 'EXPENSE'
			AND status = 'VERIFIED'
			AND EXTRACT(MONTH FROM transaction_date) = $2
			AND EXTRACT(YEAR FROM transaction_date) = $3
			GROUP BY category_id
		) t ON t.category_id = b.category_id
		WHERE b.user_id = $1
		AND b.month = $2
		AND b.year = $3
		ORDER BY c.name ASC
	`

	if err := s.db.SelectContext(ctx, &items, query, userID, month, year); err != nil {
		return nil, apperror.Wrap(err)
	}

	for i := range items {
		if items[i].LimitAmount.GreaterThan(decimal.Zero) {
			pct, _ := items[i].SpentAmount.Div(items[i].LimitAmount).Mul(decimal.NewFromInt(100)).Round(2).Float64()
			items[i].Percetage = pct
		}
	}
	return items, nil
}

func (s *Service) Upsert(ctx context.Context, userID string, req UpsertBudgetReq) (*Budget, error) {
	var res Budget
	query := `
		INSERT INTO budgets
			(user_id, category_id, month, year, amount)
		VALUES
			($1,$2,$3,$4,$5)
		ON CONFLICT (user_id, category_id, month, year)
		DO UPDATE SET amount = EXCLUDED.amount, updated_at = NOW()
		RETURNING id, user_id, category_id, month, year, amount, created_at, updated_at
	`
	if err := s.db.GetContext(ctx, &res, query, userID, req.CategoryID, req.Month, req.Year, req.Amount); err != nil {
		return nil, err
	}

	return &res, nil
}
