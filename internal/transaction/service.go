package transaction

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"manaduitnya-go/pkg/apperror"
	"math"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

type Service struct {
	db *sqlx.DB
}

func NewService(db *sqlx.DB) *Service {
	return &Service{
		db: db,
	}
}

func nullableUUID(s *string) any {
	if s == nil || *s == "" {
		return nil
	}

	return *s
}

func (s *Service) Create(ctx context.Context, userID string, req TransactionCreateRequest) (*Transaction, error) {
	if req.WalletID == "" || req.Type == "" || req.Amount == nil || req.TransactionDate == nil {
		return nil, apperror.New("dompet, tipe, jumlah & tanggal transaksi wajib diisi")
	}

	if !req.Amount.IsPositive() {
		return nil, apperror.New("jumlah transaksi harus lebih dari 0")
	}

	adminFee := decimal.Zero
	if req.AdminFee != nil {
		if req.AdminFee.IsNegative() {
			return nil, apperror.New("biaya admin tidak boleh negatif")
		}
		adminFee = *req.AdminFee
	}

	switch req.Type {
	case "EXPENSE", "INCOME":
	case "TRANSFER":
		if req.TargetWalletID == nil || *req.TargetWalletID == "" {
			return nil, apperror.New("dompet tujuan wajib diisi untuk transfer")
		}
		if *req.TargetWalletID == req.WalletID {
			return nil, apperror.New("dompet tujuan tidak boleh sama dengan dompet asal")
		}
	default:
		return nil, apperror.New("tipe transaksi tidak valid (EXPENSE, INCOME, TRANSFER)")
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	defer tx.Rollback()

	var t Transaction
	err = tx.QueryRowxContext(ctx, `
		INSERT INTO transactions
			(user_id, wallet_id, target_wallet_id, category_id, recurring_id, type, amount, admin_fee, merchant, notes, transaction_date, source, status, raw_text)
		VALUES
			($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,'VERIFIED',$13)
		RETURNING id,user_id,wallet_id,target_wallet_id,category_id,recurring_id,type,amount,admin_fee,merchant,notes,transaction_date,source,status,raw_text,created_at,updated_at
	`, userID, req.WalletID, nullableUUID(req.TargetWalletID), nullableUUID(req.CategoryID), nullableUUID(req.RecurringID), req.Type, *req.Amount, adminFee, req.Merchant, req.Notes, *req.TransactionDate, req.Source, req.RawText).
		StructScan(&t)

	if err != nil {
		return nil, apperror.Wrap(err)
	}

	if err := applyBalanceDelta(ctx, tx, userID, t.Type, t.WalletID, t.TargetWalletID, t.Amount, t.AdminFee, 1); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, apperror.Wrap(err)
	}

	return &t, nil
}

func nullableText(s string) any {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return nil
	}

	return trimmed
}

// CreateFromShortcut menyimpan hasil parser OCR/email. Saldo hanya diterapkan
// bila status VERIFIED; status NEEDS_REVIEW/PENDING_CONFIRMATION disimpan
// sebagai draf agar user melengkapinya lewat PATCH /transactions/{id}.
func (s *Service) CreateFromShortcut(ctx context.Context, userID string, req ShortcutIngestRequest) (*Transaction, error) {
	txType := strings.ToUpper(strings.TrimSpace(req.Type))
	switch txType {
	case "INCOME", "EXPENSE", "TRANSFER":
	default:
		return nil, apperror.New("tipe transaksi tidak valid (EXPENSE, INCOME, TRANSFER)")
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status == "" {
		status = "VERIFIED"
	}
	switch status {
	case "VERIFIED", "NEEDS_REVIEW", "PENDING_CONFIRMATION":
	default:
		return nil, apperror.New("status transaksi tidak valid")
	}

	source := strings.ToUpper(strings.TrimSpace(req.Source))
	if source == "" {
		source = "SHORTCUT_OCR"
	}
	switch source {
	case "MANUAL", "SHORTCUT_OCR", "SHORTCUT_EMAIL", "RECURRING", "RECONCILE", "QUICK_PRESET":
	default:
		return nil, apperror.New("sumber transaksi tidak valid")
	}

	if req.Amount.IsNegative() {
		return nil, apperror.New("jumlah transaksi tidak boleh negatif")
	}

	transactionDate := time.Now()
	if req.TransactionDate != nil {
		transactionDate = *req.TransactionDate
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	defer tx.Rollback()

	walletID := ""
	if req.WalletID != nil {
		walletID = strings.TrimSpace(*req.WalletID)
	}
	if walletID == "" {
		// Dompet tidak terdeteksi parser: pakai dompet aktif pertama agar baris
		// transaksi tetap bisa disimpan dan muncul di antrean verifikasi.
		if err := tx.GetContext(ctx, &walletID, `
			SELECT id
			FROM wallets
			WHERE user_id = $1
			AND is_active = true
			ORDER BY is_liquid DESC, created_at ASC
			LIMIT 1
		`, userID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, apperror.New("dompet tidak ditemukan, buat dompet terlebih dahulu")
			}
			return nil, apperror.Wrap(err)
		}
		if status == "VERIFIED" {
			status = "NEEDS_REVIEW"
		}
	}

	if !req.Amount.IsPositive() && status == "VERIFIED" {
		status = "NEEDS_REVIEW"
	}

	var targetWalletID *string
	if txType == "TRANSFER" {
		if req.TargetWalletID == nil || strings.TrimSpace(*req.TargetWalletID) == "" {
			return nil, apperror.New("dompet tujuan transfer tidak terdeteksi")
		}
		targetID := strings.TrimSpace(*req.TargetWalletID)
		if targetID == walletID {
			return nil, apperror.New("dompet tujuan tidak boleh sama dengan dompet asal")
		}
		targetWalletID = &targetID
	}

	var t Transaction
	err = tx.QueryRowxContext(ctx, `
		INSERT INTO transactions
			(user_id, wallet_id, target_wallet_id, category_id, type, amount, admin_fee, merchant, notes, transaction_date, source, status, raw_text)
		VALUES
			($1,$2,$3,$4,$5,$6,0,$7,$8,$9,$10,$11,$12)
		RETURNING id,user_id,wallet_id,target_wallet_id,category_id,recurring_id,type,amount,admin_fee,merchant,notes,transaction_date,source,status,raw_text,created_at,updated_at
	`, userID, walletID, nullableUUID(targetWalletID), nullableUUID(req.CategoryID), txType, req.Amount,
		nullableText(req.Merchant), "Dicatat otomatis dari Apple Shortcuts", transactionDate, source, status, nullableText(req.RawText),
	).StructScan(&t)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	if t.Status == "VERIFIED" {
		if err := applyBalanceDelta(ctx, tx, userID, t.Type, t.WalletID, t.TargetWalletID, t.Amount, t.AdminFee, 1); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, apperror.Wrap(err)
	}

	return &t, nil
}

func applyBalanceDelta(ctx context.Context, tx *sqlx.Tx, userID, txType, walletID string, targetWalletID *string, amount, adminFee decimal.Decimal, sign int64) error {
	s := decimal.NewFromInt(sign)
	switch txType {
	case "EXPENSE":
		delta := amount.Add(adminFee).Neg().Mul(s)
		if _, err := tx.ExecContext(ctx, `
			UPDATE wallets SET balance = balance + $1 WHERE id = $2 AND user_id = $3
		`, delta, walletID, userID); err != nil {
			return apperror.Wrap(err)
		}
	case "INCOME":
		delta := amount.Mul(s)
		if _, err := tx.ExecContext(ctx, `
			UPDATE wallets SET balance = balance + $1 WHERE id = $2 AND user_id = $3
		`, delta, walletID, userID); err != nil {
			return apperror.Wrap(err)
		}
	case "TRANSFER":
		outDelta := amount.Add(adminFee).Neg().Mul(s)
		inDelta := amount.Mul(s)
		if _, err := tx.ExecContext(ctx, `
			UPDATE wallets SET balance = balance + $1 WHERE id = $2 AND user_id = $3
		`, outDelta, walletID, userID); err != nil {
			return apperror.Wrap(err)
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE wallets SET balance = balance + $1 WHERE id = $2 AND user_id = $3
		`, inDelta, targetWalletID, userID); err != nil {
			return apperror.Wrap(err)
		}
	}
	return nil
}

func (s *Service) GetAll(ctx context.Context, userID string, filter TransactionFilter) (*PaginatedTransactions, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	conditions := []string{"t.user_id = $1"}
	args := []any{userID}
	argIdx := 2

	if filter.StartDate != "" {
		conditions = append(conditions, fmt.Sprintf("t.transaction_date >= $%d", argIdx))
		args = append(args, filter.StartDate)
		argIdx++
	}
	if filter.EndDate != "" {
		conditions = append(conditions, fmt.Sprintf("t.transaction_date <= $%d", argIdx))
		args = append(args, filter.EndDate)
		argIdx++
	}
	if filter.WalletID != "" {
		conditions = append(conditions, fmt.Sprintf("t.wallet_id = $%d OR t.target_wallet_id = $%d", argIdx, argIdx))
		args = append(args, filter.WalletID)
		argIdx++
	}
	if filter.RecurringID != "" {
		conditions = append(conditions, fmt.Sprintf("t.recurring_id = $%d", argIdx))
		args = append(args, filter.RecurringID)
		argIdx++
	}
	if filter.Type != "" {
		conditions = append(conditions, fmt.Sprintf("t.type = $%d", argIdx))
		args = append(args, filter.Type)
		argIdx++
	}
	if filter.Status != "" {
		conditions = append(conditions, fmt.Sprintf("t.status = $%d", argIdx))
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.Merchant != "" {
		conditions = append(conditions, fmt.Sprintf("t.merchant = $%d", argIdx))
		args = append(args, filter.Merchant)
		argIdx++
	}
	if search := strings.TrimSpace(filter.Search); search != "" {
		conditions = append(conditions, fmt.Sprintf("(t.merchant ILIKE $%d OR t.notes ILIKE $%d)", argIdx, argIdx))
		args = append(args, "%"+search+"%")
		argIdx++
	}

	whereClause := strings.Join(conditions, " AND ")
	var totalItems int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM transactions t WHERE %s`, whereClause)
	if err := s.db.GetContext(ctx, &totalItems, countQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}

	offset := (filter.Page - 1) * filter.Limit
	listQuery := fmt.Sprintf(`
		SELECT
			t.id, t.user_id, t.wallet_id, t.target_wallet_id,
			t.category_id, t.recurring_id, t.type, t.amount,
			t.admin_fee, t.merchant, t.notes, t.transaction_date,
			t.source, t.status, t.raw_text,
			t.created_at, t.updated_at,
			w.name AS wallet_name,
			tw.name AS target_wallet_name,
			c.name AS category_name
		FROM transactions t
		JOIN wallets w ON w.id = t.wallet_id
		LEFT JOIN wallets tw ON tw.id = t.target_wallet_id
		LEFT JOIN categories c ON c.id = t.category_id
		WHERE %s
		ORDER BY t.transaction_date DESC, t.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit, offset)

	var items []TransactionDetail
	if err := s.db.SelectContext(ctx, &items, listQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}
	if items == nil {
		items = []TransactionDetail{}
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(filter.Limit)))
	return &PaginatedTransactions{
		Transactions: items,
		Meta: PaginationMeta{
			CurrentPage: filter.Page,
			Limit:       filter.Limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *Service) Update(ctx context.Context, userID, transactionID string, req TransactionUpdateRequest) (*Transaction, error) {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	defer tx.Rollback()

	var old Transaction
	err = tx.GetContext(ctx, &old, `
		SELECT
			id, user_id, wallet_id, target_wallet_id, category_id, recurring_id, type, amount, admin_fee
			merchant, notes, transaction_date, source, status, raw_text, created_at, updated_at	
		FROM transactions
		WHERE id = $1
		AND user_id = $2
		FOR UPDATE
	`, transactionID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.New("transaksi tidak ditemukan")
		}
		return nil, apperror.Wrap(err)
	}

	if old.Status == "VERIFIED" {
		if err := applyBalanceDelta(ctx, tx, userID, old.Type, old.WalletID, old.TargetWalletID, old.Amount, old.AdminFee, -1); err != nil {
			return nil, apperror.Wrap(err)
		}
	}
	if req.WalletID != nil {
		old.WalletID = *req.WalletID
	}
	if req.TargetWalletID != nil {
		old.TargetWalletID = req.TargetWalletID
	}
	if req.CategoryID != nil {
		old.CategoryID = req.CategoryID
	}
	if req.RecurringID != nil {
		old.RecurringID = req.RecurringID
	}
	if req.Type != nil {
		old.Type = *req.Type
	}
	if req.Amount != nil {
		old.Amount = *req.Amount
	}
	if req.AdminFee != nil {
		old.AdminFee = *req.AdminFee
	}
	if req.Merchant != nil {
		old.Merchant = req.Merchant
	}
	if req.Notes != nil {
		old.Notes = *req.Notes
	}
	if req.TransactionDate != nil {
		old.TransactionDate = *req.TransactionDate
	}
	if req.Source != nil {
		old.Source = *req.Source
	}
	if req.Status != nil {
		old.Status = *req.Status
	}
	if req.RawText != nil {
		old.RawText = req.RawText
	}

	if !old.Amount.IsPositive() {
		return nil, apperror.New("jumlah transaksi harus lebih dari 0")
	}
	if old.AdminFee.IsNegative() {
		return nil, apperror.New("biaya admin tidak boleh negatif")
	}
	switch old.Type {
	case "EXPENSE", "INCOME":
	case "TRANSFER":
		if old.TargetWalletID == nil {
			return nil, apperror.New("dompet tujuan wajib diisi untuk transfer")
		}
		if *old.TargetWalletID == old.WalletID {
			return nil, apperror.New("dompet tujuan tidak boleh sama dengan dompet asal")
		}
	default:
		return nil, apperror.New("tipe transaksi tidak valid")
	}

	var updated Transaction
	err = tx.QueryRowxContext(ctx, `
		UPDATE transactions
		SET wallet_id = $1,
			target_wallet_id = $2,
			category_id = $3,
			recurring_id = $4,
			type = $5,
			amount = $6,
			admin_fee = $7,
			merchant = $8,
			notes = $9,
			transaction_date = $10,
			source = $11,
			status = $12,
			raw_text = $13,
			updated_at = NOW()
		WHERE id = $14
		AND user_id = $15
		RETURNING id, user_id, wallet_id, target_wallet_id, category_id, recurring_id, type, amount, admin_fee,
			merchant, notes, transaction_date, source, status, raw_text, created_at, updated_at
	`, old.WalletID, nullableUUID(old.TargetWalletID), nullableUUID(old.CategoryID), nullableUUID(old.RecurringID),
		old.Type, old.Amount, old.AdminFee, old.Merchant, old.Notes, old.TransactionDate, old.Source, old.Status,
		old.RawText, transactionID, userID,
	).StructScan(&updated)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	if updated.Status == "VERIFIED" {
		if err := applyBalanceDelta(ctx, tx, userID, updated.Type, updated.WalletID, updated.TargetWalletID, updated.Amount, updated.AdminFee, 1); err != nil {
			return nil, apperror.Wrap(err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, apperror.Wrap(err)
	}
	return &updated, nil
}

func (s *Service) Delete(ctx context.Context, userID, transactionID string) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err)
	}
	defer tx.Rollback()

	var old Transaction
	err = tx.GetContext(ctx, &old, `
		SELECT
			id, user_id, wallet_id, target_wallet_id, category_id, recurring_id, type, amount, admin_fee,
			merchant, notes, transaction_date, source, status, raw_text, created_at, updated_at
		FROM transactions
		WHERE id = $1
		AND user_id = $2
		FOR UPDATE
	`, transactionID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.New("transaksi tidak ditemukan")
		}
		return apperror.Wrap(err)
	}

	if old.Status == "VERIFIED" {
		if err := applyBalanceDelta(ctx, tx, userID, old.Type, old.WalletID, old.TargetWalletID, old.Amount, old.AdminFee, -1); err != nil {
			return apperror.Wrap(err)
		}
	}

	if _, err := tx.ExecContext(ctx, `
		DELETE FROM transactions
		WHERE id = $1
		AND user_id = $2
	`, transactionID, userID); err != nil {
		return apperror.Wrap(err)
	}

	if err := tx.Commit(); err != nil {
		return apperror.Wrap(err)
	}
	return nil
}
