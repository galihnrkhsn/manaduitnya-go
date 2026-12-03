package category

import "time"

type Category struct {
	ID          string    `db:"id" json:"id"`
	UserID      string    `db:"user_id" json:"user_id"`
	Name        string    `db:"name" json:"name"`
	Type        string    `db:"type" json:"type"`
	Icon        string    `db:"icon" json:"icon"`
	Color       string    `db:"color" json:"color"`
	IsEssential bool      `db:"is_essential" json:"is_essential"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
}

type CategoriCreateRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Icon        string `json:"icon"`
	Color       string `json:"color"`
	IsEssential bool   `json:"is_essential"`
}

type CategoryUpdateRequest struct {
	Name        *string `json:"name"`
	Type        *string `json:"type"`
	Icon        *string `json:"icon"`
	Color       *string `json:"color"`
	IsEssential *bool   `json:"is_essential"`
}

type CategoryFilter struct {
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

type PaginatedCategories struct {
	Categories []Category     `json:"categories"`
	Meta       PaginationMeta `json:"meta"`
}

type CategoryRules struct {
	ID              string    `db:"id" json:"id"`
	UserID          string    `db:"user_id" json:"user_id"`
	Keyword         string    `db:"keyword" json:"keyword"`
	CategoryID      string    `db:"category_id" json:"category_id"`
	DefaultWalletID string    `db:"default_wallet_id" json:"default_wallet_id"`
	Priority        int       `db:"priority" json:"priority"`
	CreatedAt       time.Time `db:"created_at" json:"created_at"`
}

type CategoryRuleCreateRequest struct {
	Keyword         string  `json:"keyword"`
	CategoryID      string  `json:"category_id"`
	DefaultWalletID *string `json:"default_wallet_id"`
	Priority        int     `json:"priority"`
}

type CategoryRuleUpdateRequest struct {
	Keyword         *string `json:"keyword"`
	CategoryID      *string `json:"category_id"`
	DefaultWalletID *string `json:"default_wallet_id"`
	Priority        *int    `json:"priority"`
}
