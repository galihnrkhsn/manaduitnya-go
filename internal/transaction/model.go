package transaction

import (
	"time"

	"github.com/shopspring/decimal"
)

type Transaction struct {
	ID              string          `db:"id" json:"id"`
	UserID          string          `db:"user_id" json:"user_id"`
	WalletID        string          `db:"wallet_id" json:"wallet_id"`
	TargetWalletID  *string         `db:"target_wallet_id" json:"target_wallet_id"`
	CategoryID      *string         `db:"category_id" json:"category_id"`
	RecurringID     *string         `db:"recurring_id" json:"recurring_id"`
	Type            string          `db:"type" json:"type"`
	Amount          decimal.Decimal `db:"amount" json:"amount"`
	AdminFee        decimal.Decimal `db:"admin_fee" json:"admin_fee"`
	Merchant        *string         `db:"merchant" json:"merchant"`
	Notes           string          `db:"notes" json:"notes"`
	TransactionDate time.Time       `db:"transaction_date" json:"transaction_date"`
	Source          string          `db:"source" json:"source"`
	Status          string          `db:"status" json:"status"`
	RawText         *string         `db:"raw_text" json:"raw_text"`
	CreatedAt       time.Time       `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time       `db:"updated_at" json:"updated_at"`
}

type TransactionCreateRequest struct {
	WalletID        string           `json:"wallet_id"`
	TargetWalletID  *string          `json:"target_wallet_id"`
	CategoryID      *string          `json:"category_id"`
	RecurringID     *string          `json:"recurring_id"`
	Type            string           `json:"type"`
	Amount          *decimal.Decimal `json:"amount"`
	AdminFee        *decimal.Decimal `json:"admin_fee"`
	Merchant        string           `json:"merchant"`
	Notes           string           `json:"notes"`
	TransactionDate *time.Time       `json:"transaction_date"`
	Source          *string          `json:"source"`
	RawText         string           `json:"raw_text"`
}

// ShortcutIngestRequest dipakai parser webhook Apple Shortcuts. Berbeda dengan
// TransactionCreateRequest, status boleh NEEDS_REVIEW dan nominal boleh 0 agar
// transaksi yang gagal dibaca tetap masuk antrean verifikasi user.
type ShortcutIngestRequest struct {
	WalletID        *string          `json:"wallet_id"`
	TargetWalletID  *string          `json:"target_wallet_id"`
	CategoryID      *string          `json:"category_id"`
	Type            string           `json:"type"`
	Amount          decimal.Decimal  `json:"amount"`
	Merchant        string           `json:"merchant"`
	Source          string           `json:"source"`
	Status          string           `json:"status"`
	RawText         string           `json:"raw_text"`
	TransactionDate *time.Time       `json:"transaction_date"`
}


type TransactionUpdateRequest struct {
	WalletID        *string          `json:"wallet_id"`
	TargetWalletID  *string          `json:"target_wallet_id"`
	CategoryID      *string          `json:"category_id"`
	RecurringID     *string          `json:"recurring_id"`
	Type            *string          `json:"type"`
	Amount          *decimal.Decimal `json:"amount"`
	AdminFee        *decimal.Decimal `json:"admin_fee"`
	Merchant        *string          `json:"merchant"`
	Notes           *string          `json:"notes"`
	TransactionDate *time.Time       `json:"transaction_date"`
	Source          *string          `json:"source"`
	Status          *string          `json:"status"`
	RawText         *string          `json:"raw_text"`
}

type TransactionDetail struct {
	Transaction
	WalletName       string  `db:"wallet_name" json:"wallet_name"`
	TargetWalletName *string `db:"target_wallet_name" json:"target_wallet_name"`
	CategoryName     *string `db:"category_name" json:"category_name"`
}

type TransactionFilter struct {
	Page        int    `json:"page"`
	Limit       int    `json:"limit"`
	StartDate   string `json:"start_date"`
	EndDate     string `json:"End_date"`
	Search      string `json:"search"`
	Type        string `json:"type"`
	WalletID    string `json:"wallet_id"`
	CategoryID  string `json:"category_id"`
	RecurringID string `json:"recurring_id"`
	Merchant    string `json:"merchant"`
	Status      string `json:"status"`
}

type PaginationMeta struct {
	CurrentPage int `json:"current_page"`
	Limit       int `json:"limit"`
	TotalItems  int `json:"total_items"`
	TotalPages  int `json:"total_pages"`
}

type PaginatedTransactions struct {
	Transactions []TransactionDetail `json:"transactions"`
	Meta         PaginationMeta      `json:"meta"`
}
