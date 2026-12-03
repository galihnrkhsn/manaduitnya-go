package category

import (
	"encoding/json"
	"manaduitnya-go/internal/middleware"
	"manaduitnya-go/internal/user"
	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/response"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	svc *Service
	hu  *user.Handler
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	var req CategoriCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperror.Wrap(err))
		return
	}

	category, err := h.svc.Create(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", category)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	limit, _ := strconv.Atoi(query.Get("limit"))
	search := query.Get("search")
	_type := query.Get("type")

	filter := CategoryFilter{
		Page:   page,
		Limit:  limit,
		Search: search,
		Type:   _type,
	}

	result, err := h.svc.GetAll(r.Context(), userID, filter)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token tidak valid"))
		return
	}

	categoryID := chi.URLParam(r, "id")
	if categoryID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("kategori tidak valid"))
		return
	}

	var req CategoryUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, err)
		return
	}

	result, err := h.svc.Update(r.Context(), userID, categoryID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("token tidak valid"))
		return
	}

	categoryID := chi.URLParam(r, "id")
	if categoryID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("kategori tidak ditemukan"))
		return
	}

	if err := h.svc.Delete(r.Context(), userID, categoryID); err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", nil)
}

func (h *Handler) GetRules(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserId(r.Context())
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, apperror.New("token invalid"))
		return
	}
	result, err := h.svc.GetRules(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) CreateRules(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	var req CategoryRuleCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperror.Wrap(err))
		return
	}

	result, err := h.svc.CreateRules(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) DeleteRules(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	ruleID := chi.URLParam(r, "id")
	if ruleID == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("kategori rule tidak valid"))
		return
	}
	if err := h.svc.DeleteRule(r.Context(), userID, ruleID); err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", nil)
}
