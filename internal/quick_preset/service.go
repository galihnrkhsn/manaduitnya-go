package quickpreset

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"manaduitnya-go/internal/transaction"
	"manaduitnya-go/pkg/apperror"
	"math"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
)

type Service struct {
	db    *sqlx.DB
	txSvc *transaction.Service
}

func NewService(db *sqlx.DB, txSvc *transaction.Service) *Service {
	return &Service{
		db:    db,
		txSvc: txSvc,
	}
}

func (s *Service) Create(ctx context.Context, userID string, req PresetCreateReq) (*QuickPreset, error) {
	label := strings.ToUpper(strings.TrimSpace(req.Label))

	if label == "" || req.CategoryID == "" || req.WalletID == "" {
		return nil, apperror.New("label, kategori, dompet wajib diisi")
	}
	if !req.Amount.IsPositive() {
		return nil, apperror.New("jumlah tidak boleh negatif")
	}

	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	defer tx.Rollback()

	var p QuickPreset
	err = tx.QueryRowxContext(ctx, `
		INSERT INTO quick_presets
			(user_id, label, wallet_id, category_id, amount, merchant)
		VALUES
			($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, label, wallet_id, category_id, amount, merchant, created_at
	`, userID, label, req.WalletID, req.CategoryID, req.Amount, req.Merchant).StructScan(&p)
	if err != nil {
		return nil, apperror.Wrap(err)
	}
	if err := tx.Commit(); err != nil {
		return nil, apperror.Wrap(err)
	}

	return &p, nil
}

func (s *Service) GetAll(ctx context.Context, userID string, filter PresetFilter) (*PaginatedPresets, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	conditions := []string{"qp.user_id = $1"}
	args := []any{userID}
	argIdx := 2

	if filter.CategoryID != "" {
		conditions = append(conditions, fmt.Sprintf("qp.category_id = $%d", argIdx))
		args = append(args, filter.CategoryID)
		argIdx++
	}
	if filter.WalletID != "" {
		conditions = append(conditions, fmt.Sprintf("qp.wallet_id = $%d", argIdx))
		args = append(args, filter.WalletID)
		argIdx++
	}
	if filter.Search != "" {
		conditions = append(conditions, fmt.Sprintf("qp.label ILIKE $%d OR merchant ILIKE $%d", argIdx, argIdx))
		args = append(args, filter.Search)
		argIdx++
	}

	whereClause := strings.Join(conditions, " AND ")
	var totalItems int
	countQuery := fmt.Sprintf(`SELECT COUNT(*) FROM quick_presets qp WHERE %s`, whereClause)
	if err := s.db.GetContext(ctx, &totalItems, countQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}

	offset := (filter.Page - 1) * filter.Limit
	listQuery := fmt.Sprintf(`
		SELECT 
			qp.id, qp.user_id, qp.label, qp.wallet_id, qp.category_id, qp.amount, qp.merchant, qp.created_at,
			w.name AS wallet_name,
			c.name AS category_name
		FROM quick_presets qp
		JOIN wallets w ON w.id = qp.wallet_id
		JOIN categories c ON c.id = qp.category_id
		WHERE %s
		ORDER BY qp.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIdx, argIdx+1)

	args = append(args, filter.Limit, offset)

	var items []PresetDetail
	if err := s.db.SelectContext(ctx, &items, listQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}
	if items == nil {
		items = []PresetDetail{}
	}

	totalPages := int(math.Ceil(float64(totalItems) / float64(filter.Limit)))
	return &PaginatedPresets{
		Preset: items,
		Meta: PaginationMeta{
			CurrentPage: filter.Page,
			Limit:       filter.Limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *Service) Delete(ctx context.Context, userID, presetID string) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err)
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `
		DELETE FROM quick_presets
		WHERE id = $1
		AND user_id = $2
	`, presetID, userID); err != nil {
		return apperror.Wrap(err)
	}
	if err := tx.Commit(); err != nil {
		return apperror.Wrap(err)
	}
	return nil
}

func (s *Service) Execute(ctx context.Context, userID, presetID string) (*transaction.Transaction, error) {
	var preset PresetDetail
	err := s.db.GetContext(ctx, &preset, `
		SELECT 
			qp.id, qp.user_id, qp.label, qp.wallet_id, qp.category_id, qp.amount, qp.merchant, qp.created_at,
			c.type AS category_type
		FROM quick_presets qp
		JOIN categories c ON c.id = qp.category_id
		WHERE qp.id = $1
		AND qp.user_id = $2
	`, presetID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.New("preset tidak ditemukan")
		}
		return nil, apperror.Wrap(err)
	}

	merchant := ""
	if preset.Merchant != nil {
		merchant = *preset.Merchant
	}

	source := "QUICK_PRESET"

	now := time.Now()
	req := transaction.TransactionCreateRequest{
		WalletID:        preset.WalletID,
		CategoryID:      &preset.CategoryID,
		Type:            preset.CategoryType,
		Amount:          &preset.Amount,
		Merchant:        merchant,
		TransactionDate: &now,
		Source:          &source,
		Notes:           preset.Label,
	}

	return s.txSvc.Create(ctx, userID, req)
}
