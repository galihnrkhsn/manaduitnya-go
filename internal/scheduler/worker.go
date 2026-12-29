package scheduler

import (
	"context"
	"database/sql"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type Worker struct {
	db  *sqlx.DB
	loc *time.Location
}

func NewWorker(db *sqlx.DB) *Worker {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	return &Worker{
		db:  db,
		loc: loc,
	}
}

type dueSchedule struct {
	ID            string          `db:"id"`
	UserID        string          `db:"user_id"`
	Title         string          `db:"title"`
	WalletID      string          `db:"wallet_id"`
	CategoryID    string          `db:"category_id"`
	Amount        decimal.Decimal `db:"amount"`
	ScheduleType  string          `db:"schedule_type"`
	ExecutionMode string          `db:"execution_mode"`
	BillingDay    int             `db:"billing_day"`
	TotalTenor    *int            `db:"total_tenor"`
	CurrentTenor  int             `db:"current_tenor"`
	NextRunDate   time.Time       `db:"next_run_date"`
}

func (w *Worker) Start(ctx context.Context) {
	go func() {
		for {
			now := time.Now().In(w.loc)
			next := time.Date(now.Year(), now.Month(), now.Day(), 0, 5, 0, 0, w.loc)
			if !next.After(now) {
				next = next.AddDate(0, 0, 1)
			}

			timer := time.NewTimer(time.Until(next))
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
				if err := w.ProcessDueSchedules(ctx); err != nil {
					log.Printf("[scheduler] error process due schedules: %v", err)
				}
			}
		}
	}()
}

func (w *Worker) ProcessDueSchedules(ctx context.Context) error {
	today := time.Now().In(w.loc).Format("2006-01-02")

	tx, err := w.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var schedules []dueSchedule
	query := `
		SELECT id, user_id, title, wallet_id, category_id, amount, schedule_type, execution_mode,
			billing_day, total_tenor, current_tenor, next_run_date
		FROM manaduitnya.recurring_schedules
		WHERE status = 'ACTIVE' AND next_run_date <= $1::date
		FOR UPDATE SKIP LOCKED
	`
	if err := tx.SelectContext(ctx, &schedules, query, today); err != nil {
		return err
	}

	for _, s := range schedules {
		if err := w.processOne(ctx, tx, s); err != nil {
			log.Printf("[scheduler] gagal proses schedule %s: %v", s.ID, err)
			return err
		}
	}

	return tx.Commit()
}

func (w *Worker) processOne(ctx context.Context, tx *sqlx.Tx, s dueSchedule) error {
	txStatus := "PENDING_CONFIRMATION"
	if s.ExecutionMode == "AUTO_DEDUCT" {
		txStatus = "VERIFIED"

		var balance decimal.Decimal
		err := tx.GetContext(ctx, &balance, `
			SELECT balance FROM manaduitnya.wallets
			WHERE id = $1 AND user_id = $2
			FOR UPDATE
		`, s.WalletID, s.UserID)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE wallets
			SET balance = balance - $1, updated_at = NOW()
			WHERE id = $2
			AND user_id = $3
		`, s.Amount, s.WalletID, s.UserID)
		if err != nil {
			return err
		}
	}

	_, err := tx.ExecContext(ctx, `
		INSERT INTO transactions
			(
				user_id, wallet_id, category_id, type, amount, description, source, status,
				recurring_schedule_id, transaction_date
			)
		VALUES (
			$1, $2, $3, 'EXPENSE', $4, $5, 'RECURRING', $6, $7, $8
		)
	`, s.UserID, s.WalletID, s.CategoryID, s.Amount, s.Title, txStatus, s.ID, s.NextRunDate)
	if err != nil {
		return err
	}

	nextTenor := s.CurrentTenor + 1
	nextStatus := "ACTIVE"
	var NextRunDate sql.NullTime

	if s.ScheduleType == "INSTALLMENT" && s.TotalTenor != nil && nextTenor >= *s.TotalTenor {
		nextStatus = "COMPLETED"
	} else {
		NextRunDate = sql.NullTime{
			Time:  calcNextRunDate(s.NextRunDate, s.BillingDay),
			Valid: true,
		}
	}

	if NextRunDate.Valid {
		_, err = tx.ExecContext(ctx, `
			UPDATE recurring_schedules
			SET current_tenor = $1,
				status = $2,
				next_run_date = $3,
				last_run_at = NOW()
			WHERE id = $4
		`, nextTenor, nextStatus, NextRunDate.Time, s.ID)
	} else {
		_, err = tx.ExecContext(ctx, `
			UPDATE recurring_schedules
			SET current_tenor = $1
				status = $2,
				last_run_at = NOW()
			WHERE id = $3
		`, nextTenor, nextStatus, s.ID)
	}

	return err
}

func calcNextRunDate(current time.Time, billingDay int) time.Time {
	year, month, _ := current.Date()
	nextMonth := month + 1
	if nextMonth > 12 {
		nextMonth = 1
		year++
	}

	lastDayOfNextMonth := time.Date(year, nextMonth+1, 0, 0, 0, 0, 0, current.Location()).Day()
	day := billingDay
	if day > lastDayOfNextMonth {
		day = lastDayOfNextMonth
	}
	if day < 1 {
		day = 1
	}

	return time.Date(year, nextMonth, day, 0, 0, 0, 0, current.Location())
}
