package recurring

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"manaduitnya-go/pkg/apperror"
	"math"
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
		return nil, apperror.Wrap(err)
	}

	offset := (filter.Page - 1) * filter.Limit
	listQuery := fmt.Sprintf(`
		SELECT 
			rs.id, rs.user_id, rs.title, rs.wallet_id, rs.category_id, rs.amount, 
			rs.schedule_type, rs.execution_mode, rs.billing_day, rs.total_tenor, rs.current_tenor, 
			rs.status, rs.next_run_date, rs.last_run_at, rs.created_at,
			w.name AS wallet_name, c.name AS category_name
		FROM recurring_schedules rs
		JOIN wallets w ON w.id = rs.wallet_id
		JOIN categories c ON c.id = rs.category_id
		WHERE %s
		ORDER BY rs.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit, offset)

	var items []RecurringDetail
	if err := s.db.SelectContext(ctx, &items, listQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}
	if items == nil {
		items = []RecurringDetail{}
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(filter.Limit)))
	return &PaginatedRecurring{
		Recurring: items,
		Meta: PaginationMeta{
			CurrentPage: filter.Page,
			Limit:       filter.Limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *Service) Update(ctx context.Context, UserID, recurringID string, req RecurringUpdateReq) (*RecurringSchedule, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	defer tx.Rollback()

	var title *string
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return nil, apperror.New("title tidak boleh kosong")
		}
		title = &trimmed
	}

	var r RecurringSchedule
	err = tx.QueryRowxContext(ctx, `
		UPDATE recurring_schedules
		SET title = COALESCE($1, title),
			wallet_id = COALESCE($2, wallet_id),
			category_id = COALESCE($3, category_id),
			amount = COALESCE($4, amount),
			schedule_type = COALESCE($5, schedule_type),
			execution_mode = COALESCE($6, execution_mode),
			billing_day = COALESCE($7, billing_day),
			total_tenor = COALESCE($8, total_tenor),
			current_tenor = COALESCE($9, current_tenor),
			status = COALESCE($10, status),
			next_run_date = COALESCE($11, next_run_date),
			last_run_at = COALESCE($12, last_run_at)
		WHERE id = $13
		AND user_id = $14
		RETURNING id, user_id, title, wallet_id, category_id, amount, schedule_type, execution_mode, billing_day, total_tenor, current_tenor, status, next_run_date, last_run_at, created_at
	`, title, req.WalletID, req.CategoryID, req.Amount, req.ScheduleType, req.ExecutionMode, req.BillingDay, req.TotalTenor, req.CurrentTenor, req.Status, req.NextRunDate, req.LastRunAt, recurringID, UserID).StructScan(&r)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.New("recurring tidak ditemukan")
		}
		return nil, apperror.Wrap(err)
	}

	if err := tx.Commit(); err != nil {
		return nil, apperror.Wrap(err)
	}

	return &r, nil
}

func (s *Service) Delete(ctx context.Context, userID, recurringID string) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		DELETE FROM recurring_schedules
		WHERE id = $1
		AND user_id = $2
	`, recurringID, userID)
	if err != nil {
		return apperror.Wrap(err)
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		return apperror.Wrap(err)
	}
	if rowAffected == 0 {
		return apperror.New("recurring tidak ditemukan")
	}

	if err := tx.Commit(); err != nil {
		return apperror.Wrap(err)
	}

	return nil
}
