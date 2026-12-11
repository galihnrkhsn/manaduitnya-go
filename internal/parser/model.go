package parser

import "github.com/shopspring/decimal"

const (
	SourceShortcutOCR   = "SHORTCUT_OCR"
	SourceShortcutEmail = "SHORTCUT_EMAIL"

	StatusVerified    = "VERIFIED"
	StatusNeedsReview = "NEEDS_REVIEW"

	ConfidenceHigh        = "HIGH"
	ConfidenceNeedsReview = "NEEDS_REVIEW"

	TypeIncome   = "INCOME"
	TypeExpense  = "EXPENSE"
	TypeTransfer = "TRANSFER"
)

// ShortcutWebhookRequest adalah payload dari Apple Shortcuts. WalletID hanya
// diisi bila user sudah memilih dompet di sisi iPhone (menimpa hasil parser).
type ShortcutWebhookRequest struct {
	RawText  string  `json:"raw_text"`
	Source   string  `json:"source"`    // "SHORTCUT_OCR" | "SHORTCUT_EMAIL"
	WalletID *string `json:"wallet_id"` // opsional jika user sudah pilih di Shortcut
}

type ParseResult struct {
	Amount           decimal.Decimal `json:"amount"`
	WalletID         *string         `json:"wallet_id"`
	WalletName       *string         `json:"wallet_name,omitempty"`
	TargetWalletID   *string         `json:"target_wallet_id,omitempty"`
	TargetWalletName *string         `json:"target_wallet_name,omitempty"`
	CategoryID       *string         `json:"category_id"`
	Merchant         string          `json:"merchant"`
	Type             string          `json:"type"`                 // "EXPENSE" | "INCOME" | "TRANSFER"
	Confidence       string          `json:"confidence,omitempty"` // "HIGH" | "NEEDS_REVIEW"
}

