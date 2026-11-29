package user

import (
	"encoding/json"
	"errors"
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

// Register menangani POST /api/v1/auth/register.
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

	response.Success(w, http.StatusCreated, "Registrasi berhasil", res)
}

// Login menangani POST /api/v1/auth/login.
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

// GetProfile menangani GET /api/v1/users/me (butuh Bearer token).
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

// UpdateProfile menangani PUT /api/v1/users/me.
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

// ChangePassword menangani PUT /api/v1/users/me/password.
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

// RegenerateShortcutKey menangani POST /api/v1/users/me/shortcut-key.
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
		return apperror.New("payload JSON tidak valid")
	}
	return nil
}

// writeError menerjemahkan error domain dari service menjadi HTTP status.
func writeError(w http.ResponseWriter, err error) {
	var validationErr *ValidationError

	switch {
	case errors.As(err, &validationErr):
		response.Error(w, http.StatusBadRequest, err)
	case errors.Is(err, ErrInvalidCredentials):
		response.Error(w, http.StatusUnauthorized, err)
	case errors.Is(err, ErrUserNotFound):
		response.Error(w, http.StatusNotFound, err)
	case errors.Is(err, ErrEmailTaken), errors.Is(err, ErrUsernameTaken):
		response.Error(w, http.StatusConflict, err)
	case errors.Is(err, ErrPasswordMismatch):
		response.Error(w, http.StatusBadRequest, err)
	default:
		response.Error(w, http.StatusInternalServerError, err)
	}
}

