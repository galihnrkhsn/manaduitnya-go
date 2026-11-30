package user

import "time"

const RoleUser = "USER"

type User struct {
	ID              string     `db:"id" json:"id"`
	Name            string     `db:"name" json:"name"`
	Email           string     `db:"email" json:"email"`
	Username        string     `db:"username" json:"username"`
	Password        string     `db:"password" json:"-"`
	ShortcutApiKey  string     `db:"shortcut_api_key" json:"shortcut_api_key"`
	EmailVerifiedAt *time.Time `db:"email_verified_at" json:"email_verified_at"`
	CreatedAt       time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at" json:"updated_at"`
}

type UserUpdateRequest struct {
	Name     string `json:"name"`
	Username string `json:"username"`
}

type UserChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type AuthResponse struct {
	Token string `json:"access_token"`
	User  User   `json:"user"`
}
