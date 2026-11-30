package auth

import "manaduitnya-go/internal/user"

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

type VerifyEmailRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type ResendVerificationRequest struct {
	Email string `json:"email"`
}

type RegisterResponse struct {
	Email            string `json:"email"`
	VerificationSent bool   `json:"verification_sent"`
}

type ShortcutKeyResponse struct {
	ShortcutApiKey string `json:"shortcut_api_key"`
}

type AuthResponse struct {
	Token string    `json:"access_token"`
	User  user.User `json:"user"`
}
