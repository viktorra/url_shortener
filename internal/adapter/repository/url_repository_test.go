package repository

import (
	"context"
	"testing"
	"time"

	"github.com/viktorra/url_shortener/internal/entity"
	"github.com/viktorra/url_shortener/internal/usecase"
)

func TestInMemoryURLRepository_SaveAndFind(t *testing.T) {
	repo := NewInMemoryURLRepository()
	ctx := context.Background()

	url, _ := entity.NewURL("abc123", "https://example.com", nil)

	if err := repo.Save(ctx, url); err != nil {
		t.Fatalf("Save error: %v", err)
	}

	found, err := repo.FindByShortCode(ctx, "abc123")
	if err != nil {
		t.Fatalf("FindByShortCode error: %v", err)
	}
	if found == nil {
		t.Fatal("found URL is nil")
	}
	if found.ShortCode != "abc123" {
		t.Errorf("shortCode = %q, want %q", found.ShortCode, "abc123")
	}
	if found.OriginalURL != "https://example.com" {
		t.Errorf("originalURL = %q, want %q", found.OriginalURL, "https://example.com")
	}
}

func TestInMemoryURLRepository_FindNotFound(t *testing.T) {
	repo := NewInMemoryURLRepository()
	ctx := context.Background()

	_, err := repo.FindByShortCode(ctx, "nonexistent")
	if err != usecase.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}

func TestInMemoryURLRepository_Exists(t *testing.T) {
	repo := NewInMemoryURLRepository()
	ctx := context.Background()

	url, _ := entity.NewURL("testcode", "https://example.com", nil)
	err := repo.Save(ctx, url)
	if err != nil {
		return
	}

	exists, err := repo.Exists(ctx, "testcode")
	if err != nil {
		t.Fatalf("Exists error: %v", err)
	}
	if !exists {
		t.Error("expected exists = true")
	}

	exists, err = repo.Exists(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("Exists error: %v", err)
	}
	if exists {
		t.Error("expected exists = false")
	}
}

func TestInMemoryURLRepository_ConcurrentAccess(t *testing.T) {
	repo := NewInMemoryURLRepository()
	ctx := context.Background()

	// Concurrent writes
	done := make(chan bool, 100)
	for i := range 100 {
		go func(n int) {
			code := string(rune('a'+n%26)) + string(rune('0'+n%10))
			url, _ := entity.NewURL(code, "https://example.com", nil)
			err := repo.Save(ctx, url)
			if err != nil {
				return
			}
			done <- true
		}(i)
	}

	// Wait for all writes
	for range 100 {
		<-done
	}

	// Concurrent reads
	for range 100 {
		go func() {
			_, err := repo.FindByShortCode(ctx, "a0")
			if err != nil {
				return
			}
			done <- true
		}()
	}

	for i := 0; i < 100; i++ {
		<-done
	}
}

func TestInMemoryURLRepository_UpdateClickCount(t *testing.T) {
	repo := NewInMemoryURLRepository()
	ctx := context.Background()

	url, _ := entity.NewURL("clicktest", "https://example.com", nil)
	err := repo.Save(ctx, url)
	if err != nil {
		return
	}

	// Simulate redirect use case: find, increment, save
	found, _ := repo.FindByShortCode(ctx, "clicktest")
	found.IncrementClick()
	err = repo.Save(ctx, found)
	if err != nil {
		return
	}

	found, _ = repo.FindByShortCode(ctx, "clicktest")
	if found.ClickCount != 1 {
		t.Errorf("clickCount = %d, want 1", found.ClickCount)
	}
}

func TestInMemoryURLRepository_ExpiredURL(t *testing.T) {
	repo := NewInMemoryURLRepository()
	ctx := context.Background()

	past := time.Now().Add(-1 * time.Hour)
	url, _ := entity.NewURL("expired", "https://example.com", nil)
	url.ExpiresAt = &past
	err := repo.Save(ctx, url)
	if err != nil {
		return
	}

	found, err := repo.FindByShortCode(ctx, "expired")
	if err != nil {
		t.Fatalf("FindByShortCode error: %v", err)
	}
	if !found.IsExpired() {
		t.Error("expected URL to be expired")
	}
}
