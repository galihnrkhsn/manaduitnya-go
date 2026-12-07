package transaction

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
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	var req TransactionCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusUnauthorized, apperror.Wrap(err))
		return
	}

	result, err := h.svc.Create(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("limit"))
	startDate := query.Get("start_date")
	endDate := query.Get("End_date")
	search := query.Get("search")
	_type := query.Get("type")
	walletID := query.Get("wallet_id")
	categoryID := query.Get("category_id")
	recurringID := query.Get("recurring_id")
	merchant := query.Get("merchant")
	status := query.Get("status")

	filter := TransactionFilter{
		Page:        page,
		Limit:       limit,
		StartDate:   startDate,
		EndDate:     endDate,
		Search:      search,
		Type:        _type,
		WalletID:    walletID,
		CategoryID:  categoryID,
		RecurringID: recurringID,
		Merchant:    merchant,
		Status:      status,
	}

	result, err := h.svc.GetAll(r.Context(), userID, filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	transactionID := chi.URLParam(r, "id")
	if transactionID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("transaksi tidak valid"))
		return
	}

	var req TransactionUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperror.Wrap(err))
		return
	}

	result, err := h.svc.Update(r.Context(), userID, transactionID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	transactionID := chi.URLParam(r, "id")
	if transactionID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("token invalid"))
		return
	}

	err := h.svc.Delete(r.Context(), userID, transactionID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", nil)
}
