package wallet

type Wallet struct {
	ID        string `db:"id" json:"id"`
	UserId    string `db:"user_id" json:"user_id"`
	Name      string `db:"name" json:"name"`
	Type      string `db:"type" json:"type"`
	Balance   string `db:"balance" json:"balance"`
	IsLiquid  string `db:"is_liquid" json:"is_liquid"`
	IsActive  string `db:"is_active" json:"is_active"`
	CreatedAt string `db:"created_at" json:"created_at"`
	UpdatedAt string `db:"updated_at" json:"updated_at"`
}

type WalletCreateRequest struct {
	UserId   string `json:"user_id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Balance  string `json:"balance"`
	IsLiquid string `json:"is_liquid"`
	IsActive string `json:"is_active"`
}

type WalletUpdateRequest struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Balance  string `json:"balance"`
	IsLiquid string `json:"is_liquid"`
	IsActive string `json:"is_active"`
}

type WalletResponse struct {
	Wallet Wallet `json:"wallet"`
}
