package parser

import (
	"context"
	"strings"

	"manaduitnya-go/internal/transaction"
	"manaduitnya-go/pkg/apperror"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type Service struct {
	db     *sqlx.DB
	parser *OCRParser
	txSvc  *transaction.Service
}

func NewService(db *sqlx.DB, txSvc *transaction.Service) *Service {
	return &Service{
		db:     db,
		parser: NewOCRParser(),
		txSvc:  txSvc,
	}
}

// Preview menjalankan parser tanpa menulis ke database.
func (s *Service) Preview(ctx context.Context, userID string, req ShortcutWebhookRequest) (*ParseResult, error) {
	text := strings.TrimSpace(req.RawText)
	if text == "" {
		return nil, apperror.New("raw_text wajib diisi")
	}

	wallets, err := s.listWallets(ctx, userID)
	if err != nil {
		return nil, err
	}

	rules, err := s.listRules(ctx, userID)
	if err != nil {
		return nil, err
	}

	result := s.parser.Parse(text, wallets, rules)

	// Dompet yang sudah dipilih user di Shortcut menimpa hasil deteksi teks.
	if req.WalletID != nil && strings.TrimSpace(*req.WalletID) != "" {
		walletID := strings.TrimSpace(*req.WalletID)
		result.WalletID = &walletID
		result.WalletName = nil
		for _, wallet := range wallets {
			if wallet.ID == walletID {
				walletName := wallet.Name
				result.WalletName = &walletName
				break
			}
		}

		if result.TargetWalletID != nil && *result.TargetWalletID == walletID {
			result.TargetWalletID = nil
			result.TargetWalletName = nil
			result.Type = TypeExpense
			result.Confidence = ConfidenceNeedsReview
		}
	}

	return &result, nil
}

// Ingest menyimpan hasil parser ke tabel transactions lewat transaction service.
// Nominal 0, dompet tidak terdeteksi, atau confidence rendah disimpan sebagai
// NEEDS_REVIEW sehingga saldo belum berubah sampai user memverifikasi.
func (s *Service) Ingest(ctx context.Context, userID string, req ShortcutWebhookRequest) (*transaction.Transaction, error) {
	result, err := s.Preview(ctx, userID, req)
	if err != nil {
		return nil, err
	}

	status := StatusVerified
	if result.Amount.LessThanOrEqual(decimal.Zero) || result.WalletID == nil || result.Confidence != ConfidenceHigh {
		status = StatusNeedsReview
	}

	return s.txSvc.CreateFromShortcut(ctx, userID, transaction.ShortcutIngestRequest{
		WalletID:       result.WalletID,
		TargetWalletID: result.TargetWalletID,
		CategoryID:     result.CategoryID,
		Type:           result.Type,
		Amount:         result.Amount,
		Merchant:       result.Merchant,
		Source:         normalizeSource(req.Source),
		Status:         status,
		RawText:        req.RawText,
	})
}

func normalizeSource(source string) string {
	switch strings.ToUpper(strings.TrimSpace(source)) {
	case SourceShortcutEmail:
		return SourceShortcutEmail
	case "", SourceShortcutOCR:
		return SourceShortcutOCR
	default:
		return SourceShortcutOCR
	}
}

func (s *Service) listWallets(ctx context.Context, userID string) ([]WalletCandidate, error) {
	wallets := make([]WalletCandidate, 0)
	if err := s.db.SelectContext(ctx, &wallets, `
		SELECT id, name
		FROM wallets
		WHERE user_id = $1
		AND is_active = true
		ORDER BY created_at ASC
	`, userID); err != nil {
		return nil, apperror.Wrap(err)
	}

	return wallets, nil
}

func (s *Service) listRules(ctx context.Context, userID string) ([]CategoryRuleCandidate, error) {
	rules := make([]CategoryRuleCandidate, 0)
	if err := s.db.SelectContext(ctx, &rules, `
		SELECT
			cr.category_id,
			c.type AS category_type,
			cr.keyword,
			cr.default_wallet_id,
			cr.priority
		FROM category_rules cr
		JOIN categories c ON c.id = cr.category_id
		WHERE cr.user_id = $1
		ORDER BY cr.priority DESC, cr.created_at ASC
	`, userID); err != nil {
		return nil, apperror.Wrap(err)
	}

	return rules, nil
}
