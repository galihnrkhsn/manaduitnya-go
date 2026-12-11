package parser

import (
	"encoding/json"
	"net/http"
	"strings"

	"manaduitnya-go/internal/middleware"
	"manaduitnya-go/pkg/apperror"
	"manaduitnya-go/pkg/response"
)

const maxBodyBytes = 1 << 20 // 1 MB, cukup untuk teks OCR/email

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Preview(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	req, ok := decodeShortcutRequest(w, r)
	if !ok {
		return
	}

	result, err := h.svc.Preview(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusOK, "berhasil", result)
}

func (h *Handler) Ingest(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.RequireUserID(w, r)
	if !ok {
		return
	}

	req, ok := decodeShortcutRequest(w, r)
	if !ok {
		return
	}

	result, err := h.svc.Ingest(r.Context(), userID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, apperror.Wrap(err))
		return
	}

	response.Success(w, http.StatusCreated, "berhasil", result)
}

func decodeShortcutRequest(w http.ResponseWriter, r *http.Request) (ShortcutWebhookRequest, bool) {
	var req ShortcutWebhookRequest

	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, apperror.Wrap(err))
		return req, false
	}

	if strings.TrimSpace(req.RawText) == "" {
		response.Error(w, http.StatusBadRequest, apperror.New("raw_text wajib diisi"))
		return req, false
	}

	source := strings.ToUpper(strings.TrimSpace(req.Source))
	if source != "" && source != SourceShortcutOCR && source != SourceShortcutEmail {
		response.Error(w, http.StatusBadRequest, apperror.New("source tidak valid (SHORTCUT_OCR atau SHORTCUT_EMAIL)"))
		return req, false
	}

	return req, true
}
