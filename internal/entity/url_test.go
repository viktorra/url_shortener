package entity

import (
	"testing"
	"time"
)

func TestNewURL(t *testing.T) {
	tests := []struct {
		name        string
		shortCode   string
		originalURL string
		ttl         *time.Duration
		wantErr     error
	}{
		{
			name:        "valid URL with TTL",
			shortCode:   "abc123",
			originalURL: "https://example.com",
			ttl:         func() *time.Duration { d := 1 * time.Hour; return &d }(),
			wantErr:     nil,
		},
		{
			name:        "valid URL without TTL",
			shortCode:   "xyz789",
			originalURL: "https://google.com",
			ttl:         nil,
			wantErr:     nil,
		},
		{
			name:        "empty short code",
			shortCode:   "",
			originalURL: "https://example.com",
			ttl:         nil,
			wantErr:     ErrShortCodeEmpty,
		},
		{
			name:        "empty original URL",
			shortCode:   "abc123",
			originalURL: "",
			ttl:         nil,
			wantErr:     ErrOriginalURLEmpty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := NewURL(tt.shortCode, tt.originalURL, tt.ttl)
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
			if url.ShortCode != tt.shortCode {
				t.Errorf("shortCode = %q, want %q", url.ShortCode, tt.shortCode)
			}
			if url.OriginalURL != tt.originalURL {
				t.Errorf("originalURL = %q, want %q", url.OriginalURL, tt.originalURL)
			}
			if url.ClickCount != 0 {
				t.Errorf("clickCount = %d, want 0", url.ClickCount)
			}
		})
	}
}

func TestURL_IsExpired(t *testing.T) {
	past := time.Now().Add(-1 * time.Hour)
	future := time.Now().Add(1 * time.Hour)

	tests := []struct {
		name      string
		expiresAt *time.Time
		want      bool
	}{
		{name: "no expiration", expiresAt: nil, want: false},
		{name: "expired", expiresAt: &past, want: true},
		{name: "not expired", expiresAt: &future, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url := &URL{ExpiresAt: tt.expiresAt}
			if got := url.IsExpired(); got != tt.want {
				t.Errorf("IsExpired() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestURL_IncrementClick(t *testing.T) {
	url := &URL{ClickCount: 0}
	url.IncrementClick()
	if url.ClickCount != 1 {
		t.Errorf("ClickCount = %d, want 1", url.ClickCount)
	}
	url.IncrementClick()
	if url.ClickCount != 2 {
		t.Errorf("ClickCount = %d, want 2", url.ClickCount)
	}
}
