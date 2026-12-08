package quickpreset

import (
	"time"

	"github.com/shopspring/decimal"
)

type QuickPreset struct {
	ID         string          `db:"id" json:"id"`
	UserID     string          `db:"user_id" json:"user_id"`
	Label      string          `db:"label" json:"label"`
	WalletID   string          `db:"wallet_id" json:"wallet_id"`
	CategoryID string          `db:"category_id" json:"category_id"`
	Amount     decimal.Decimal `db:"amount" json:"amount"`
	Merchant   *string         `db:"merchant" json:"merchant"`
	CreatedAt  time.Time       `db:"created_at" json:"created_at"`
}

type PresetCreateReq struct {
	Label      string           `json:"label"`
	WalletID   string           `json:"wallet_id"`
	CategoryID string           `json:"category_id"`
	Amount     *decimal.Decimal `json:"amount"`
	Merchant   string           `json:"merchant"`
}

type PresetUpdateReq struct {
	Label      *string          `json:"label"`
	WalletID   *string          `json:"wallet_id"`
	CategoryID *string          `json:"category_id"`
	Amount     *decimal.Decimal `json:"amount"`
	Merchant   *string          `json:"merchant"`
}

type PresetDetail struct {
	QuickPreset
	WalletName   string  `db:"wallet_name" json:"wallet_name"`
	CategoryName *string `db:"category_name" json:"category_name"`
	CategoryType string  `db:"category_type" json:"category_type"`
}

type PresetFilter struct {
	Page       int    `json:"page"`
	Limit      int    `json:"limit"`
	Search     string `json:"search"`
	WalletID   string `json:"wallet_id"`
	CategoryID string `json:"category_id"`
}

type PaginationMeta struct {
	CurrentPage int `json:"current_page"`
	Limit       int `json:"limit"`
	TotalItems  int `json:"total_items"`
	TotalPages  int `json:"total_pages"`
}

type PaginatedPresets struct {
	Preset []PresetDetail `json:"preset"`
	Meta   PaginationMeta `json:"meta"`
}
