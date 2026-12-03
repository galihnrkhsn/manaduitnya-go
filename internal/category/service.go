package category

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"manaduitnya-go/pkg/apperror"
	"math"
	"strings"

	"github.com/jmoiron/sqlx"
)

type ValidationError struct {
	Message string
}

type Service struct {
	db *sqlx.DB
}

type seedCategory struct {
	Name        string
	Type        string
	Icon        string
	Color       string
	IsEssential bool
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewService(db *sqlx.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) Create(ctx context.Context, userID string, req CategoriCreateRequest) (*Category, error) {
	name := strings.ToUpper(strings.TrimSpace(req.Name))
	if name == "" || req.Type == "" {
		return nil, apperror.Wrap(&ValidationError{Message: "Nama & Tipe Wajib diisi"})
	}

	var c Category
	err := s.db.QueryRowxContext(ctx, `
		INSERT INTO categories
			(user_id, name, type, icon, color, is_essential)
		VALUES
			($1,$2,$3,$4,$5,$6)
		RETURNING id, user_id, name, type, icon, color, is_essential, created_at
	`, userID, name, req.Type, req.Color, req.Icon, req.IsEssential).StructScan(&c)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperror.Wrap(err)
		}

		return nil, apperror.Wrap(err)
	}

	return &c, nil
}

func (s *Service) GetAll(ctx context.Context, userID string, filter CategoryFilter) (*PaginatedCategories, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Limit > 100 {
		filter.Limit = 100
	}

	conditions := []string{"user_id = $1"}
	args := []any{userID}

	if search := strings.TrimSpace(filter.Search); search != "" {
		args = append(args, "%"+search+"%")
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d)", len(args)))
	}

	if categoryType := strings.TrimSpace(filter.Type); categoryType != "" {
		args = append(args, categoryType)
		conditions = append(conditions, fmt.Sprintf("(type = $%d)", len(args)))
	}

	whereClause := "WHERE " + strings.Join(conditions, " AND ")

	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM categories %s", whereClause)
	var totalItems int
	if err := s.db.GetContext(ctx, &totalItems, countQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}

	offset := (filter.Page - 1) * filter.Limit
	args = append(args, filter.Limit, offset)

	dataQuery := fmt.Sprintf(`
		SELECT id, user_id, name, type, icon, color, is_essential, created_at
		FROM categories
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, len(args)-1, len(args))

	categories := []Category{}
	if err := s.db.SelectContext(ctx, &categories, dataQuery, args...); err != nil {
		return nil, apperror.Wrap(err)
	}

	totalPages := 0
	if totalItems > 0 {
		totalPages = int(math.Ceil(float64(totalItems) / float64(filter.Limit)))
	}

	return &PaginatedCategories{
		Categories: categories,
		Meta: PaginationMeta{
			CurrentPage: filter.Page,
			Limit:       filter.Limit,
			TotalItems:  totalItems,
			TotalPages:  totalPages,
		},
	}, nil
}

func (s *Service) GenerateSeed(ctx context.Context, userID string, ext sqlx.ExtContext) error {
	categories := []seedCategory{
		{Name: "Gaji & Pendapatan", Type: "INCOME", Icon: "wallet", Color: "#2D6A4F", IsEssential: false},
		{Name: "Bonus & Cashback", Type: "INCOME", Icon: "gift", Color: "#40916C", IsEssential: false},
		{Name: "Makan & Minum", Type: "EXPENSE", Icon: "utensils", Color: "#B4532A", IsEssential: true},
		{Name: "Kebutuhan Harian", Type: "EXPENSE", Icon: "shopping-bag", Color: "#D97706", IsEssential: true},
		{Name: "Transportasi & Bensin", Type: "EXPENSE", Icon: "car", Color: "#2563EB", IsEssential: true},
		{Name: "Tagihan & Utilitas", Type: "EXPENSE", Icon: "zap", Color: "#DC2626", IsEssential: true},
		{Name: "Kos & Tempat Tinggal", Type: "EXPENSE", Icon: "home", Color: "#4F46E5", IsEssential: true},
		{Name: "Cicilan & Pinjaman", Type: "EXPENSE", Icon: "credit-card", Color: "#9333EA", IsEssential: true},
		{Name: "Jajan & Kopi", Type: "EXPENSE", Icon: "coffee", Color: "#EA580C", IsEssential: false},
		{Name: "Belanja & Hiburan", Type: "EXPENSE", Icon: "film", Color: "#DB2777", IsEssential: false},
		{Name: "Biaya Admin & Penyesuaian", Type: "EXPENSE", Icon: "sliders", Color: "#64748B", IsEssential: false},
	}

	query := `
		INSERT INTO categories 
			(user_id, name, type, icon, color, is_essential)
		VALUES
			($1,$2,$3,$4,$5,$6)
	`

	for _, c := range categories {
		if _, err := ext.ExecContext(ctx, query, userID, c.Name, c.Type, c.Icon, c.Color, c.IsEssential); err != nil {
			return apperror.Wrap(err)
		}
	}

	return nil
}

func (s *Service) Update(ctx context.Context, userID, categoryID string, req CategoryUpdateRequest) (*Category, error) {
	var name *string
	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			return nil, apperror.New("nama kategori tidak boleh kosong")
		}
		name = &trimmed
	}

	if req.Type != nil {
		switch *req.Type {
		case "INCOME", "EXPENSE":
		default:
			return nil, apperror.New("tipe kategori tidak valid")
		}
	}

	var c Category
	err := s.db.QueryRowxContext(ctx, `
		UPDATE categories
		SET name = COALESCE($1, name),
			type = COALESCE($2, type),
			icon = COALESCE($3, icon),
			color = COALESCE($4, color),
			is_essential = COALESCE($5, is_essential)
		WHERE id = $6
		AND user_id = $7
		RETURNING id, user_id, name, type, icon, color, is_essential, created_at
	`, name, req.Type, req.Icon, req.Color, req.IsEssential, categoryID, userID).StructScan(&c)

	if err != nil {
		return nil, apperror.Wrap(err)
	}

	return &c, nil
}

func (s *Service) Delete(ctx context.Context, userID, categoryID string) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		DELETE FROM categories
		WHERE id = $1
		AND user_id = $2
	`, categoryID, userID)
	if err != nil {
		return apperror.Wrap(err)
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		return apperror.Wrap(err)
	}
	if rowAffected == 0 {
		return apperror.New("kategori tidak ditemukan")
	}

	if err := tx.Commit(); err != nil {
		return apperror.Wrap(err)
	}

	return nil
}

func (s *Service) GetRules(ctx context.Context, userID string) ([]CategoryRules, error) {
	cr := make([]CategoryRules, 0)
	err := s.db.SelectContext(ctx, &cr, `
		SELECT id, user_id, keyword, category_id, default_wallet_id, priority, created_at
		FROM category_rules
		WHERE user_id = $1
	`, userID)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	return cr, nil
}

func (s *Service) CreateRules(ctx context.Context, userID string, req CategoryRuleCreateRequest) (*CategoryRules, error) {
	keyword := strings.TrimSpace(strings.ToLower(req.Keyword))
	if keyword == "" {
		return nil, apperror.New("keyword harus diisi")
	}
	if req.CategoryID == "" {
		return nil, apperror.New("kategory harus diisi")
	}

	var c CategoryRules
	err := s.db.QueryRowxContext(ctx, `
		INSERT INTO category_rules
			(user_id, keyword, category_id, default_wallet_id, priority)
		VALUES
			($1,$2,$3,$4,$5)
		RETURNING id, user_id, keyword, category_id, default_wallet_id, priority, created_at
	`, userID, keyword, req.CategoryID, req.DefaultWalletID, req.Priority).StructScan(&c)
	if err != nil {
		return nil, apperror.Wrap(err)
	}

	return &c, nil
}

func (s *Service) DeleteRule(ctx context.Context, userID, ruleID string) error {
	tx, err := s.db.BeginTxx(ctx, nil)
	if err != nil {
		return apperror.Wrap(err)
	}

	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		DELETE FROM category_rules
		WHERE id = $1
		AND user_id = $2
	`, ruleID, userID)
	if err != nil {
		return apperror.Wrap(err)
	}

	rowAffected, err := res.RowsAffected()
	if err != nil {
		return apperror.Wrap(err)
	}
	if rowAffected == 0 {
		return apperror.New("kategori rule tidak ditemukan")
	}

	if err := tx.Commit(); err != nil {
		return apperror.Wrap(err)
	}

	return nil
}
