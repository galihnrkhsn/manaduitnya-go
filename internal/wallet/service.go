package wallet

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"manaduitnya-go/pkg/apperror"

	"github.com/jmoiron/sqlx"
	"github.com/shopspring/decimal"
)

var (
	ErrNameTaken = errors.New("nama sudah digunakan")
)

type ValidationError struct {
	Message string
}

type Service struct {
	db *sqlx.DB
}

type seedWallet struct {
	Name     string
	Type     string
	IsLiquid bool
	IsActive bool
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewService(db *sqlx.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) Create(ctx context.Context, userID string, req WalletCreateRequest) (*Wallet, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || req.Type == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "Nama & tipe Wajib diisi."})
	}

	var w Wallet
	err := s.db.QueryRowxContext(ctx, `
		INSERT INTO wallets
			(user_id, name, type, balance, is_liquid, is_active)
		VALUES
			($1, $2, $3, $4, $5, $6)
		RETURNING id, name, type, balance, is_liquid, is_active, created_at, updated_at
	`, userID, name, req.Type, req.Balance, req.IsLiquid, req.IsActive,
	).StructScan(&w)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(ErrNameTaken)
		}
		return nil, apperror.Wrap(err)
	}

	return &w, nil
}

func (s *Service) GetAll(ctx context.Context, userID string, filter WalletFilter) (*PaginatedWallets, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	conditions := []string{"user_id = $1", "is_active = true"}
	args := []any{userID}

	if search := strings.TrimSpace(filter.Search); search != "" {
		args = append(args, "%"+search+"%")
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR balance::text ILIKE $%d)", len(args), len(args)))
	}

	if walletType := strings.TrimSpace(filter.Type); walletType != "" {
		args = append(args, walletType)
		conditions = append(conditions, fmt.Sprintf("type = $%d", len(args)))
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM wallets %s", whereClause)
	var totalItems int
	if err := s.db.GetContext(ctx, &totalItems, countQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}

	offset := (filter.Page - 1) * filter.Limit
	args = append(args, filter.Limit, offset)

	dataQuery := fmt.Sprintf(`
		SELECT id, name, type, balance, is_liquid, created_at, updated_at
		FROM wallets
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, len(args)-1, len(args))

	wallets := []Wallet{}
	if err := s.db.SelectContext(ctx, &wallets, dataQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(filter.Limit)))
	}

	return &PaginatedWallets{
		Wallets: wallets,
		Meta: PaginationMeta{
			CurrentPage: filter.Page,
			Limit:       filter.Limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *Service) Update(ctx context.Context, userID, walletID string, req WalletUpdateRequest) (*Wallet, error) {
	if req.Name == nil && req.Type == nil && req.IsActive == nil && req.IsLiquid == nil {
		return nil, apperror.New("tidak ada data yang diubah")
	}

	var name *string
	if req.Name != nil {
		trimmed := strings.ToUpper(strings.TrimSpace(*req.Name))
		if trimmed == "" {
			return nil, apperror.New("nama dompet tidak boleh kosong")
		}
		name = &trimmed
	}

	if req.Type != nil {
		switch *req.Type {
		case "BANK", "EWALLET", "MERCHANT_WALLET", "CASH":
		default:
			return nil, apperror.New("tipe dompet tidak valid")
		}
	}

	var w Wallet
	err := s.db.QueryRowxContext(ctx, `
		UPDATE wallets
		SET name = COALESCE($1, name),
			type = COALESCE($2, type),
			is_liquid = COALESCE($3, is_liquid),
			is_active = COALESCE($4, is_active),
			updated_at = NOW()
		WHERE id = $5
		AND user_id = $6
		RETURNING id, name, type, balance, is_liquid, is_active, created_at, updated_at
	`, name, req.Type, req.IsLiquid, req.IsActive, walletID, userID).StructScan(&w)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.New("Dompet tidak ditemukan")
		}
		return nil, apperror.Wrap(err)
	}

	return &w, nil
}

func (s *Service) GetByID(ctx context.Context, walletID, userID string) (*Wallet, error) {
	var w Wallet
	err := s.db.GetContext(ctx, &w, `
		SELECT id, user_id, name, type, balance, is_liquid, is_active, created_at, updated_at
		FROM wallets
		WHERE id = $1
		AND user_id = $2
	`, walletID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.New("dompet tidak ditemukan")
		}
		return nil, err
	}
	return &w, nil
}

func (s *Service) GenerateSeed(ctx context.Context, userID string, ext sqlx.ExtContext) error {
	wallets := []seedWallet{
		{Name: "Cash", Type: "CASH", IsLiquid: true, IsActive: true},
	}

	query := `
		INSERT INTO wallets
			(user_id, name, type, is_liquid, is_active)
		VALUES
			($1,$2,$3,$4,$5)
	`

	for _, w := range wallets {
		if _, err := ext.ExecContext(ctx, query, userID, w.Name, w.Type, w.IsLiquid, w.IsActive); err != nil {
			return apperror.Wrap(err)
		}
	}

	return nil
}

func (s *Service) TotalSaldo(ctx context.Context, userID string) (*TotalBalanceWallet, error) {
	var res TotalBalanceWallet
	err := s.db.QueryRowxContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN is_liquid = true THEN balance ELSE 0 END), 0) AS active,
			COALESCE(SUM(CASE WHEN is_liquid = false THEN balance ELSE 0 END), 0) AS pasif
		FROM wallets
		WHERE user_id = $1
		AND is_active = true
	`, userID).StructScan(&res)

	if err != nil {
		return nil, apperror.Wrap(err)
	}

	return &res, nil
}

func (s *Service) ReconcileBalance(ctx context.Context, userID, walletID string, req ReconcileBalanceRequest) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err)
	}
	defer tx.Rollback()

	var currentBalance decimal.Decimal
	err = tx.GetContext(ctx, &currentBalance, `
		SELECT balance
		FROM wallets
		WHERE id = $1
		AND user_id = $2
		AND is_active = true
		FOR UPDATE
	`, walletID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.New("dompet tidak ditemukan")
		}
		return apperror.Wrap(err)
	}

	diff := req.ActualBalance.Sub(currentBalance)
	if diff.IsZero() {
		return nil
	}

	var categoryID string
	err = tx.GetContext(ctx, &categoryID, `
		SELECT id
		FROM categories
		WHERE user_id = $1
		AND name = 'Biaya Admin & Penyesuaian'
		LIMIT 1
	`, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperror.New("kategori 'Biaya Admin & Penyesuaian tidak ditemukan'")
		}
		return apperror.Wrap(err)
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE wallets
		SET balance = $1,
			updated_at = NOW()
		WHERE id = $2
		AND user_id = $3
	`, req.ActualBalance, walletID, userID); err != nil {
		return apperror.Wrap(err)
	}

	txType := "INCOME"
	amount := diff
	if diff.IsNegative() {
		txType = "Expense"
		amount = diff.Abs()
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO transactions 
			(user_id, wallet_id, category_id, type, amount, source, status, notes)
		VALUES
			($1,$2,$3,$4,$5,'RECONCILE','VERIFIED','Penyesuaian saldo otomatis')	
	`, userID, walletID, categoryID, txType, amount); err != nil {
		return apperror.Wrap(err)
	}

	return tx.Commit()
}
