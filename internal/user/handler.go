package user

import (
	"encoding/json"
	"errors"
	"fmt"
	"manaduitnya-go/internal/middleware"
	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/response"
	"net/http"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req UserRegisterRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	res, err := h.svc.Register(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusCreated, "Registrasi berhasil, silakan masukkan kode konfirmasi yang dikirim ke email Anda", res)
}

func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req VerifyEmailRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	u, err := h.svc.VerifyEmail(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Email berhasil dikonfirmasi, silakan login", u)
}

func (h *Handler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req ResendVerificationRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.svc.ResendVerification(r.Context(), req); err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Jika email terdaftar dan belum dikonfirmasi, kode konfirmasi sudah dikirim ulang", nil)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req UserLoginRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	res, err := h.svc.Login(r.Context(), req)
	if err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Login berhasil", res)
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	u, err := h.svc.GetProfile(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Profil pengguna", u)
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	var req UserUpdateRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	u, err := h.svc.UpdateProfile(r.Context(), userID, req)
	if err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Profil berhasil diperbarui", u)
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	var req UserChangePasswordRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.svc.ChangePassword(r.Context(), userID, req); err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "Password berhasil diubah", nil)
}

func (h *Handler) RegenerateShortcutKey(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	res, err := h.svc.RegenerateShortcutKey(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}

	response.Success(w, http.StatusOK, "API key shortcut berhasil dibuat ulang", res)
}

func decodeJSON(r *http.Request, dst interface{}) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return apperror.New(fmt.Sprintf("payload JSON tidak valid: %v", err))
	}
	return nil
}

func writeError(w http.ResponseWriter, err error) {
	var validationErr *ValidationError

	switch {
	case errors.As(err, &validationErr):
		response.Error(w, http.StatusBadRequest, err)
	case errors.Is(err, ErrInvalidCredentials), errors.Is(err, ErrEmailNotVerified):
		response.Error(w, http.StatusUnauthorized, err)
	case errors.Is(err, ErrUserNotFound):
		response.Error(w, http.StatusNotFound, err)
	case errors.Is(err, ErrEmailTaken), errors.Is(err, ErrUsernameTaken), errors.Is(err, ErrEmailAlreadyVerified):
		response.Error(w, http.StatusConflict, err)
	case errors.Is(err, ErrPasswordMismatch), errors.Is(err, ErrVerificationCodeInvalid), errors.Is(err, ErrVerificationAttemptsExceeded):
		response.Error(w, http.StatusBadRequest, err)
	default:
		response.Error(w, http.StatusInternalServerError, err)
	}
}
