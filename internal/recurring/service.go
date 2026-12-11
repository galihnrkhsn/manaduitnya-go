package recurring

import (
	"context"
	"fmt"
	"manaduitnya-go/pkg/apperror"
	"strings"

	"github.com/jmoiron/sqlx"
)

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) Create(ctx context.Context, userID string, req RecurringCreateReq) (*RecurringSchedule, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	defer tx.Rollback()

	var r RecurringSchedule
	err = tx.QueryRowxContext(ctx, `
		INSERT INTO recurring_schedules
			(user_id, title, wallet_id, category_id, amount, schedule_type, execution_mode, billing_day, total_tenor, current_tenor, status, next_run_date, last_run_at)
		VALUES
			($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, user_id, title, wallet_id, category_id, amount, schedule_type, execution_mode, billing_day, total_tenor, current_tenor, status, next_run_date, last_run_at, created_at
	`, userID, req.Title, req.WalletID, req.CategoryID, req.Amount, req.ScheduleType, req.ExecutionMode, req.BillingDay, req.TotalTenor, req.CurrentTenor, req.Status, req.NextRunDate, req.LastRunAt).StructScan(&r)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, apperror.Wrap(err)
	}

	return &r, nil
}

func (s *Service) GetAll(ctx context.Context, userID string, filter RecurringFilter) (*PaginatedRecurring, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	conditions := []string{"rs.user_id = $1"}
	args := []any{userID}
	argIdx := 2

	if filter.StartDate != "" {
		if filter.EndDate == "" {
			return nil, apperror.New("tanggal selesai harus diisi")
		}
		conditions = append(conditions, fmt.Sprintf("rs.created_at >= $%d AND rs.created_at <= $%d", argIdx, argIdx))
		args = append(args, filter.StartDate, filter.EndDate)
		argIdx++
	}
	if filter.ScheduleType != "" {
		conditions = append(conditions, fmt.Sprintf("rs.schedule_type = $%d", argIdx))
		args = append(args, filter.ScheduleType)
		argIdx++
	}
	if filter.CategoryID != "" {
		conditions = append(conditions, fmt.Sprintf("rs.category_id = $%d", argIdx))
		args = append(args, filter.CategoryID)
		argIdx++
	}
	if filter.WalletID != "" {
		conditions = append(conditions, fmt.Sprintf("rs.wallet_id = $%d", argIdx))
		args = append(args, filter.WalletID)
		argIdx++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("rs.status = $%d", argIdx))
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("rs.title = $%d", argIdx))
		args = append(args, filter.Search)
		argIdx++
	}

	whereClause := strings.Join(conditions, " AND ")
	var totalItems int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM recurring_schedules rs WHERE %s", whereClause)
	if err := s.db.GetContext(ctx, &totalItems, countQuery, args...); err != nil {

	}
}
