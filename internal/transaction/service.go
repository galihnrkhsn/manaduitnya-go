package transaction

import (
	"context"
	"manaduitnya-go/pkg/apperror"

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

func nullableUUID(s string) any {
	if s == "" {
		return nil
	}

	return s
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
		if req.TargetWalletID == "" {
			return nil, apperror.New("dompet tujuan wajib diisi untuk transfer")
		}
		if req.TargetWalletID == req.WalletID {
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
			($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,'MANUAL','VERIFIED',$12)
		RETURNING id,user_id,wallet_id,target_wallet_id,category_id,recurring_id,type,amount,admin_fee,merchant,notes,transaction_date,source,status,raw_text,created_at,updated_at
	`, userID, req.WalletID, req.TargetWalletID, req.CategoryID, req.RecurringID, req.Type, req.Amount, adminFee, req.Merchant, req.Notes, req.TransactionDate, req.RawText).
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

func applyBalanceDelta(ctx context.Context, tx *sqlx.Tx, userID, txType, walletID, targetWalletID string, amount, adminFee decimal.Decimal, sign int64) error {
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
		`, inDelta, walletID, userID); err != nil {
			return apperror.Wrap(err)
		}
	}
	return nil
}
