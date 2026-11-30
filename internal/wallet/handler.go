package wallet

import (
	"encoding/json"
	"manaduitnya-go/internal/middleware"
	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/response"
	"net/http"
	"strconv"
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
