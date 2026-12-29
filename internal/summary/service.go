package summary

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

func (s *Service) GetDashboardSummary(ctx context.Context, userID string, month, year int) (*DashboardSummary, error) {
	if month == 0 || year == 0 {
		now := time.Now()
		month = int(now.Month())
		year = now.Year()
	}

	res := &DashboardSummary{
		ExpenseByCategory: []CategoryBreakdown{},
	}

	err := s.db.GetContext(ctx, &res.LiquidBalance, `
		SELECT COALESCE(SUM(balance), 0)
		FROM wallets
		WHERE user_id = $1
		AND is_liquid = true
	`, userID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	var monthly struct {
		Income  decimal.Decimal `db:"income"`
		Expense decimal.Decimal `db:"expense"`
	}

	err = s.db.GetContext(ctx, &monthly, `
		SELECT
			COALSECE(SUM(CASE WHEN type = 'INCOME' THEN amount ELSE 0 END), 0) AS income,
			COALSECE(SUM(CASE WHEN type = 'EXPENSE' THEN amount ELSE 0 END), 0) AS expense
		FROM transactions
		WHERE user_id = $1
		AND status = 'VERIFIED'
		AND EXTRACT(MONTH FROM transaction_date) = $2
		AND EXTRACT(MONTH FROM transaction_date) = $3
	`, userID, month, year)

	if err != nil {
		return nil, apperror.Wrap(err)
	}
	res.MonthlyIncome = monthly.Income
	res.MonthlyExpense = monthly.Expense

	var counts struct {
		NeedsReview    int `db:"needs_review"`
		PendingConfirm int `db:"pending_confirm"`
	}

	err = s.db.GetContext(ctx, &counts, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'NEEDS_REVIEW') AS needs_review,
			COUNT(*) FILTER (WHERE status = 'PENDING_CONFIRMATION') AS pending_confirm
		FROM transactions
		WHERE user_id = $1
	`, userID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	res.NeedsReviewCount = counts.NeedsReview
	res.PendingConfirmCount = counts.PendingConfirm

	err = s.db.GetContext(ctx, &res.UpcomingBills, `
		SELECT COALESCE(SUM(amount), 0)
		FROM recurring_schedules
		WHERE user_id = $1
		AND status = 'ACTIVE'
		AND EXTRACT(MONTH FROM next_run_date) = $2
		AND EXTRACT(YEAR FROM next_run_date) = $3
	`, userID, month, year)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	err = s.db.GetContext(ctx, &res.RemainingEssential, `
		SELECT COALESCE(SUM(GREATEST(b.amount - COALESCE(t.spent), 0), 0)), 0)
		FROM budgets b
		JOIN categories c ON c.id = b.category_id
		LEFT JOIN (
			SELECT category_id, SUM(amount) AS spent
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
		AND c.is_essential = true
	`, userID, month, year)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	res.SafeToSpend = res.LiquidBalance.Sub(res.UpcomingBills).Sub(res.RemainingEssential)

	err = s.db.SelectContext(ctx, &res.ExpenseByCategory, `
		SELECT 
			c.id AS category_id, c.name AS category_name,
			COALESCE(SUM(t.amount), 0) AS total
		FROM transactions t
		JOIN categories c ON c.id = t.category_id
		WHERE t.user_id = $1
		AND t.type = 'EXPENSE'
		AND t.status = 'VERIFIED'
		AND EXTRACT(MONTH FROM t.transaction_date) = $2
		AND EXTRACT(YEAR FROM t.transaction_date) = $3
		GROUP BY c.id, c.name
		ORDER BY total DESC
	`, userID, month, year)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	return res, nil
}
