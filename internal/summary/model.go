package summary

import "github.com/shopspring/decimal"

type CategoryBreakdown struct {
	CategoryID   string          `db:"category_id" json:"category_id"`
	CategoryName string          `db:"category_name" json:"category_name"`
	Total        decimal.Decimal `db:"total" json:"total"`
}

type DashboardSummary struct {
	LiquidBalance       decimal.Decimal     `json:"liquid_balance"`
	MonthlyIncome       decimal.Decimal     `json:"monthly_income"`
	MonthlyExpense      decimal.Decimal     `json:"monthly_expense"`
	NeedsReviewCount    int                 `json:"needs_review_count"`
	PendingConfirmCount int                 `json:"pending_confirm_count"`
	UpcomingBills       decimal.Decimal     `json:"upcoming_bills"`
	RemainingEssential  decimal.Decimal     `json:"remaining_essential"`
	SafeToSpend         decimal.Decimal     `json:"safe_to_spend"`
	ExpenseByCategory   []CategoryBreakdown `json:"expense_by_category"`
}
