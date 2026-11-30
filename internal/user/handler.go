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
