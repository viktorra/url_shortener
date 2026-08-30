package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/viktorra/url_shortener/internal/usecase"
)

type ShortenRequest = usecase.ShortenRequest
type ShortenResponse = usecase.ShortenResponse
type RedirectResponse = usecase.RedirectResponse

type ShortenUseCase interface {
	Execute(ctx context.Context, req ShortenRequest) (*ShortenResponse, error)
}

type RedirectUseCase interface {
	Execute(ctx context.Context, shortCode string) (*RedirectResponse, error)
}

type URLHandler struct {
	shortenUC  ShortenUseCase
	redirectUC RedirectUseCase
}

func NewURLHandler(shortenUC ShortenUseCase, redirectUC RedirectUseCase) *URLHandler {
	return &URLHandler{
		shortenUC:  shortenUC,
		redirectUC: redirectUC,
	}
}

type shortenRequest struct {
	OriginalURL string `json:"original_url"`
	CustomCode  string `json:"custom_code,omitempty"`
	TTLSeconds  *int   `json:"ttl_seconds,omitempty"`
}

type shortenResponse struct {
	ShortCode   string     `json:"short_code"`
	ShortURL    string     `json:"short_url"`
	OriginalURL string     `json:"original_url"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.OriginalURL == "" {
		writeError(w, http.StatusBadRequest, "original_url is required")
		return
	}

	if req.CustomCode != "" && !isValidShortCode(req.CustomCode) {
		writeError(w, http.StatusBadRequest, "custom_code must be 3-20 alphanumeric characters")
		return
	}

	var ttl *time.Duration
	if req.TTLSeconds != nil {
		d := time.Duration(*req.TTLSeconds) * time.Second
		ttl = &d
	}

	resp, err := h.shortenUC.Execute(r.Context(), usecase.ShortenRequest{
		OriginalURL: req.OriginalURL,
		CustomCode:  req.CustomCode,
		TTL:         ttl,
	})
	if err != nil {
		switch err {
		case usecase.ErrShortCodeExists:
			writeError(w, http.StatusConflict, "short code already exists")
		case usecase.ErrInvalidShortCode:
			writeError(w, http.StatusBadRequest, "invalid short code")
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusCreated, shortenResponse{
		ShortCode:   resp.ShortCode,
		ShortURL:    resp.ShortURL,
		OriginalURL: resp.OriginalURL,
		ExpiresAt:   resp.ExpiresAt,
	})
}

func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := r.PathValue("code")
	if shortCode == "" {
		writeError(w, http.StatusBadRequest, "short code is required")
		return
	}

	resp, err := h.redirectUC.Execute(r.Context(), shortCode)
	if err != nil {
		switch err {
		case usecase.ErrURLNotFound:
			writeError(w, http.StatusNotFound, "URL not found")
		case usecase.ErrURLExpired:
			writeError(w, http.StatusGone, "URL has expired")
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	http.Redirect(w, r, resp.OriginalURL, http.StatusMovedPermanently)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		return
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

const (
	alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

func isValidShortCode(code string) bool {
	if len(code) < 3 || len(code) > 20 {
		return false
	}
	for _, r := range code {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}
