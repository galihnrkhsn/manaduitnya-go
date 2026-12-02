package wallet

import (
	"encoding/json"
	"manaduitnya-go/internal/middleware"
	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/response"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("Token tidak valid"))
		return
	}

	var req WalletCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	wallet, err := h.svc.Create(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}

	response.Success(w, http.StatusOK, "Berhasil", wallet)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("Token tidak valid"))
	}

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("limit"))
	search := query.Get("search")
	_type := query.Get("type")

	filter := WalletFilter{
		Page:   page,
		Limit:  limit,
		Search: search,
		Type:   _type,
	}

	result, err := h.svc.GetAll(r.Context(), userID, filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}

	response.Success(w, http.StatusOK, "Berhasil", result)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	walletID := chi.URLParam(r, "id")
	if walletID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("Dompet tidak valid"))
	}

	var req WalletUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.svc.Update(r.Context(), userID, walletID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err)
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	result, err := h.svc.TotalSaldo(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) ReconcileBalance(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	walletID := chi.URLParam(r, "id")
	if walletID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("Dompet tidak valid"))
	}

	var req ReconcileBalanceRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	if err := h.svc.ReconcileBalance(r.Context(), userID, walletID, req); err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", nil)
}
