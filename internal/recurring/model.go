package recurring

import (
	"time"

	"github.com/shopspring/decimal"
)

type RecurringSchedule struct {
	ID            string     `db:"id" json:"id"`
	UserID        string     `db:"user_id" json:"user_id"`
	Title         string     `db:"title" json:"title"`
	WalletID      string     `db:"wallet_id" json:"wallet_id"`
	CategoryID    string     `db:"category_id" json:"category_id"`
	Amount        string     `db:"amount" json:"amount"`
	ScheduleType  string     `db:"schedule_type" json:"schedule_type"`
	ExecutionMode string     `db:"execution_mode" json:"execution_mode"`
	BillingDay    string     `db:"billing_day" json:"billing_day"`
	TotalTenor    *string    `db:"total_tenor" json:"total_tenor"`
	CurrentTenor  string     `db:"current_tenor" json:"current_tenor"`
	Status        string     `db:"status" json:"status"`
	NextRunDate   string     `db:"next_run_date" json:"next_run_date"`
	LastRunAt     *time.Time `db:"last_run_at" json:"last_run_at"`
	CreatedAt     time.Time  `db:"created_at" json:"created_at"`
}

type RecurringCreateReq struct {
	Title         string          `json:"title"`
	WalletID      string          `json:"wallet_id"`
	CategoryID    string          `json:"category_id"`
	Amount        decimal.Decimal `json:"amount"`
	ScheduleType  string          `json:"schedule_type"`
	ExecutionMode string          `json:"execution_mode"`
	BillingDay    int             `json:"billing_day"`
	TotalTenor    *int            `json:"total_tenor"`
	CurrentTenor  int             `json:"current_tenor"`
	Status        string          `json:"status"`
	NextRunDate   string          `json:"next_run_date"`
	LastRunAt     *time.Time      `json:"last_run_at"`
}

type RecurringUpdateReq struct {
	Title         *string          `json:"title,omitempty"`
	WalletID      *string          `json:"wallet_id,omitempty"`
	CategoryID    *string          `json:"category_id,omitempty"`
	Amount        *decimal.Decimal `json:"amount,omitempty"`
	ScheduleType  *string          `json:"schedule_type,omitempty"`
	ExecutionMode *string          `json:"execution_mode,omitempty"`
	BillingDay    *int             `json:"billing_day,omitempty"`
	TotalTenor    *int             `json:"total_tenor,omitempty"`
	CurrentTenor  *int             `json:"current_tenor,omitempty"`
	Status        *string          `json:"status,omitempty"`
	NextRunDate   *time.Time       `json:"next_run_date,omitempty"`
	LastRunAt     *time.Time       `json:"last_run_at,omitempty"`
}

type RecurringDetail struct {
	RecurringSchedule
	WalletName   string `db:"wallet_name" json:"wallet_name"`
	CategoryName string `db:"category_name" json:"category_name"`
}

type RecurringFilter struct {
	Page         int    `json:"page"`
	Limit        int    `json:"limit"`
	StartDate    string `json:"start_date"`
	EndDate      string `json:"End_date"`
	Search       string `json:"search"`
	ScheduleType string `json:"schedule_type"`
	WalletID     string `json:"wallet_id"`
	CategoryID   string `json:"category_id"`
	Status       string `json:"status"`
}

type PaginationMeta struct {
	CurrentPage int `json:"current_page"`
	Limit       int `json:"limit"`
	TotalItems  int `json:"total_items"`
	TotalPages  int `json:"total_pages"`
}

type PaginatedRecurring struct {
	Recurring []RecurringDetail `json:"recurring"`
	Meta      PaginationMeta    `json:"meta"`
}
