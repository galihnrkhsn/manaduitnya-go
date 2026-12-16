package recurring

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

	var req RecurringCreateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperror.Wrap(err))
		return
	}

	result, err := h.svc.Create(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusCreated, "berhasil", result)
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
	endDate := query.Get("end_date")
	search := query.Get("search")
	scheduleType := query.Get("shedule_type")
	wallet_id := query.Get("wallet_id")
	category_id := query.Get("category_id")
	status := query.Get("status")

	filter := RecurringFilter{
		Page:         page,
		Limit:        limit,
		StartDate:    startDate,
		EndDate:      endDate,
		Search:       search,
		ScheduleType: scheduleType,
		WalletID:     wallet_id,
		CategoryID:   category_id,
		Status:       status,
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

	recurringID := chi.URLParam(r, "id")
	if recurringID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("recurring tidak ditemukan"))
		return
	}

	var req RecurringUpdateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperror.Wrap(err))
		return
	}

	result, err := h.svc.Update(r.Context(), userID, recurringID, req)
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

	recurringID := chi.URLParam(r, "id")
	if recurringID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("jadwal tidak ditemukan"))
		return
	}

	err := h.svc.Delete(r.Context(), userID, recurringID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", nil)
}
