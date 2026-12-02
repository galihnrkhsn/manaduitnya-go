package wallet

import "github.com/shopspring/decimal"

type Wallet struct {
	ID        string `db:"id" json:"id"`
	UserId    string `db:"user_id" json:"user_id"`
	Name      string `db:"name" json:"name"`
	Type      string `db:"type" json:"type"`
	Balance   string `db:"balance" json:"balance"`
	IsLiquid  bool   `db:"is_liquid" json:"is_liquid"`
	IsActive  bool   `db:"is_active" json:"is_active"`
	CreatedAt string `db:"created_at" json:"created_at"`
	UpdatedAt string `db:"updated_at" json:"updated_at"`
}

type WalletCreateRequest struct {
	Name     string          `json:"name"`
	Type     string          `json:"type"`
	Balance  decimal.Decimal `json:"balance"`
	IsLiquid bool            `json:"is_liquid"`
	IsActive bool            `json:"is_active"`
}

type WalletUpdateRequest struct {
	Name     *string `json:"name"`
	Type     *string `json:"type"`
	IsLiquid *bool   `json:"is_liquid"`
	IsActive *bool   `json:"is_active"`
}

type WalletResponse struct {
	Wallet Wallet `json:"wallet"`
}

type WalletFilter struct {
	Page   int    `json:"page"`
	Limit  int    `json:"limit"`
	Search string `json:"search"`
	Type   string `json:"type"`
}

type PaginationMeta struct {
	CurrentPage int `json:"current_page"`
	Limit       int `json:"limit"`
	TotalItems  int `json:"total_items"`
	TotalPages  int `json:"total_pages"`
}

type PaginatedWallets struct {
	Wallets []Wallet       `json:"wallets"`
	Meta    PaginationMeta `json:"meta"`
}

type TotalBalanceWallet struct {
	TotalBalanceAktif decimal.Decimal `db:"active" json:"total_balance_aktif"`
	TotalBalancePasif decimal.Decimal `db:"pasif" json:"total_balance_pasif"`
}

type ReconcileBalanceRequest struct {
	ActualBalance *decimal.Decimal `json:"actual_balance"`
}
