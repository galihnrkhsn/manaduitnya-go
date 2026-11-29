package user

import "time"

// RoleUser adalah peran default pemilik akun pada sistem keuangan pribadi.
const RoleUser = "USER"

type User struct {
	ID             string    `db:"id" json:"id"`
	Name           string    `db:"name" json:"name"`
	Email          string    `db:"email" json:"email"`
	Username       string    `db:"username" json:"username"`
	Password       string    `db:"password" json:"-"`
	ShortcutApiKey string    `db:"shortcut_api_key" json:"shortcut_api_key"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

type UserRegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// UserUpdateRequest memakai string kosong sebagai penanda "tidak diubah",
// sehingga payload parsial tetap aman untuk data lama.
type UserUpdateRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Username string `json:"username"`
}

type UserChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type ShortcutKeyResponse struct {
	ShortcutApiKey string `json:"shortcut_api_key"`
}

type AuthResponse struct {
	Token string `json:"access_token"`
	User  User   `json:"user"`
}
