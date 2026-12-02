package category

type Category struct {
	ID          string `db:"id" json:"id"`
	UserID      string `db:"user_id" json:"user_id"`
	Name        string `db:"name" json:"name"`
	Type        string `db:"type" json:"type"`
	Icon        string `db:"icon" json:"icon"`
	Color       string `db:"color" json:"color"`
	IsEssential bool   `db:"is_essential" json:"is_essential"`
	CreatedAt   string `db:"created_at" json:"created_at"`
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
