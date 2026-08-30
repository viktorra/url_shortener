package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/viktorra/url_shortener/internal/usecase"
)

type mockShortenUC struct {
	resp *usecase.ShortenResponse
	err  error
}

func (m *mockShortenUC) Execute(_ context.Context, _ usecase.ShortenRequest) (*usecase.ShortenResponse, error) {
	return m.resp, m.err
}

type mockRedirectUC struct {
	resp *usecase.RedirectResponse
	err  error
}

func (m *mockRedirectUC) Execute(_ context.Context, _ string) (*usecase.RedirectResponse, error) {
	return m.resp, m.err
}

func TestURLHandler_Shorten(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		setupShorten *mockShortenUC
		wantStatus   int
		wantCode     string
		wantError    string
	}{
		{
			name: "success auto-generated",
			body: `{"original_url": "https://example.com"}`,
			setupShorten: &mockShortenUC{
				resp: &usecase.ShortenResponse{
					ShortCode:   "abc123",
					ShortURL:    "http://localhost:8080/abc123",
					OriginalURL: "https://example.com",
				},
				err: nil,
			},
			wantStatus: http.StatusCreated,
			wantCode:   "abc123",
		},
		{
			name: "success custom code",
			body: `{"original_url": "https://google.com", "custom_code": "mycode"}`,
			setupShorten: &mockShortenUC{
				resp: &usecase.ShortenResponse{
					ShortCode:   "mycode",
					ShortURL:    "http://localhost:8080/mycode",
					OriginalURL: "https://google.com",
				},
				err: nil,
			},
			wantStatus: http.StatusCreated,
			wantCode:   "mycode",
		},
		{
			name: "success with TTL",
			body: `{"original_url": "https://example.com", "ttl_seconds": 3600}`,
			setupShorten: &mockShortenUC{
				resp: &usecase.ShortenResponse{
					ShortCode:   "ttlcode",
					ShortURL:    "http://localhost:8080/ttlcode",
					OriginalURL: "https://example.com",
				},
				err: nil,
			},
			wantStatus: http.StatusCreated,
			wantCode:   "ttlcode",
		},
		{
			name:         "missing original_url",
			body:         `{"custom_code": "test"}`,
			setupShorten: &mockShortenUC{},
			wantStatus:   http.StatusBadRequest,
			wantError:    "original_url is required",
		},
		{
			name:         "invalid custom_code too short",
			body:         `{"original_url": "https://example.com", "custom_code": "ab"}`,
			setupShorten: &mockShortenUC{},
			wantStatus:   http.StatusBadRequest,
			wantError:    "custom_code must be 3-20 alphanumeric characters",
		},
		{
			name:         "invalid custom_code special chars",
			body:         `{"original_url": "https://example.com", "custom_code": "my@code"}`,
			setupShorten: &mockShortenUC{},
			wantStatus:   http.StatusBadRequest,
			wantError:    "custom_code must be 3-20 alphanumeric characters",
		},
		{
			name:         "invalid JSON",
			body:         `{invalid json}`,
			setupShorten: &mockShortenUC{},
			wantStatus:   http.StatusBadRequest,
			wantError:    "invalid request body",
		},
		{
			name: "short code exists error",
			body: `{"original_url": "https://example.com", "custom_code": "existing"}`,
			setupShorten: &mockShortenUC{
				err: usecase.ErrShortCodeExists,
			},
			wantStatus: http.StatusConflict,
			wantError:  "short code already exists",
		},
		{
			name: "internal error",
			body: `{"original_url": "https://example.com"}`,
			setupShorten: &mockShortenUC{
				err: assertError{},
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := NewURLHandler(tt.setupShorten, &mockRedirectUC{})

			req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.Shorten(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}

			if tt.wantCode != "" {
				var resp map[string]string
				err := json.NewDecoder(w.Body).Decode(&resp)
				if err != nil {
					return
				}
				if resp["short_code"] != tt.wantCode {
					t.Errorf("short_code = %q, want %q", resp["short_code"], tt.wantCode)
				}
			}

			if tt.wantError != "" {
				var resp map[string]string
				err := json.NewDecoder(w.Body).Decode(&resp)
				if err != nil {
					return
				}
				if resp["error"] != tt.wantError {
					t.Errorf("error = %q, want %q", resp["error"], tt.wantError)
				}
			}
		})
	}
}

func TestURLHandler_Redirect(t *testing.T) {
	tests := []struct {
		name          string
		shortCode     string
		setupRedirect *mockRedirectUC
		wantStatus    int
		wantLocation  string
		wantError     string
	}{
		{
			name:      "successful redirect",
			shortCode: "abc123",
			setupRedirect: &mockRedirectUC{
				resp: &usecase.RedirectResponse{OriginalURL: "https://example.com"},
				err:  nil,
			},
			wantStatus:   http.StatusMovedPermanently,
			wantLocation: "https://example.com",
		},
		{
			name:      "not found",
			shortCode: "nonexistent",
			setupRedirect: &mockRedirectUC{
				err: usecase.ErrURLNotFound,
			},
			wantStatus: http.StatusNotFound,
			wantError:  "URL not found",
		},
		{
			name:      "expired",
			shortCode: "expired",
			setupRedirect: &mockRedirectUC{
				err: usecase.ErrURLExpired,
			},
			wantStatus: http.StatusGone,
			wantError:  "URL has expired",
		},
		{
			name:      "internal error",
			shortCode: "error",
			setupRedirect: &mockRedirectUC{
				err: assertError{},
			},
			wantStatus: http.StatusInternalServerError,
		},
		{
			name:          "empty short code",
			shortCode:     "",
			setupRedirect: &mockRedirectUC{},
			wantStatus:    http.StatusNotFound,
			wantError:     "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortenUC := &mockShortenUC{}
			redirectUC := tt.setupRedirect
			h := NewURLHandler(shortenUC, redirectUC)

			// Use the router to properly handle path values
			mux := http.NewServeMux()
			mux.HandleFunc("GET /{code}", h.Redirect)

			req := httptest.NewRequest(http.MethodGet, "/"+tt.shortCode, nil)
			w := httptest.NewRecorder()

			mux.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}

			if tt.wantLocation != "" {
				loc := w.Header().Get("Location")
				if loc != tt.wantLocation {
					t.Errorf("Location = %q, want %q", loc, tt.wantLocation)
				}
			}

			if tt.wantError != "" {
				var resp map[string]string
				err := json.NewDecoder(w.Body).Decode(&resp)
				if err != nil {
					return
				}
				if resp["error"] != tt.wantError {
					t.Errorf("error = %q, want %q", resp["error"], tt.wantError)
				}
			}
		})
	}
}

type assertError struct{}

func (assertError) Error() string {
	return "assertion error"
}
