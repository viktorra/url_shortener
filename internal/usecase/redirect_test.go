package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/viktorra/url_shortener/internal/entity"
)

type redirectMockRepo struct {
	data map[string]*entity.URL
}

func newRedirectMockRepo() *redirectMockRepo {
	return &redirectMockRepo{data: make(map[string]*entity.URL)}
}

func (m *redirectMockRepo) Save(_ context.Context, url *entity.URL) error {
	m.data[url.ShortCode] = url
	return nil
}

func (m *redirectMockRepo) FindByShortCode(_ context.Context, shortCode string) (*entity.URL, error) {
	url, ok := m.data[shortCode]
	if !ok {
		return nil, ErrURLNotFound
	}
	return url, nil
}

func (m *redirectMockRepo) Exists(_ context.Context, shortCode string) (bool, error) {
	_, ok := m.data[shortCode]
	return ok, nil
}

func TestRedirectUseCase_Execute(t *testing.T) {
	past := time.Now().Add(-1 * time.Hour)
	future := time.Now().Add(1 * time.Hour)

	tests := []struct {
		name        string
		shortCode   string
		setup       func(*redirectMockRepo)
		wantURL     string
		wantErr     error
		checkClicks func(*testing.T, *redirectMockRepo, string)
	}{
		{
			name:      "successful redirect",
			shortCode: "abc123",
			setup: func(r *redirectMockRepo) {
				url, _ := entity.NewURL("abc123", "https://example.com", nil)
				r.data["abc123"] = url
			},
			wantURL: "https://example.com",
			wantErr: nil,
			checkClicks: func(t *testing.T, r *redirectMockRepo, code string) {
				if r.data[code].ClickCount != 1 {
					t.Errorf("click count = %d, want 1", r.data[code].ClickCount)
				}
			},
		},
		{
			name:        "URL not found",
			shortCode:   "nonexistent",
			setup:       func(r *redirectMockRepo) {},
			wantURL:     "",
			wantErr:     ErrURLNotFound,
			checkClicks: nil,
		},
		{
			name:      "URL expired",
			shortCode: "expired",
			setup: func(r *redirectMockRepo) {
				url, _ := entity.NewURL("expired", "https://example.com", nil)
				url.ExpiresAt = &past
				r.data["expired"] = url
			},
			wantURL:     "",
			wantErr:     ErrURLExpired,
			checkClicks: nil,
		},
		{
			name:      "valid TTL not expired",
			shortCode: "valid",
			setup: func(r *redirectMockRepo) {
				url, _ := entity.NewURL("valid", "https://google.com", nil)
				url.ExpiresAt = &future
				r.data["valid"] = url
			},
			wantURL: "https://google.com",
			wantErr: nil,
			checkClicks: func(t *testing.T, r *redirectMockRepo, code string) {
				if r.data[code].ClickCount != 1 {
					t.Errorf("click count = %d, want 1", r.data[code].ClickCount)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newRedirectMockRepo()
			tt.setup(repo)
			uc := NewRedirectUseCase(repo)

			resp, err := uc.Execute(context.Background(), tt.shortCode)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("expected error %v, got nil", tt.wantErr)
				} else if err.Error() != tt.wantErr.Error() {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if resp == nil {
				t.Fatal("response is nil")
			}
			if resp.OriginalURL != tt.wantURL {
				t.Errorf("originalURL = %q, want %q", resp.OriginalURL, tt.wantURL)
			}
			if tt.checkClicks != nil {
				tt.checkClicks(t, repo, tt.shortCode)
			}
		})
	}
}
