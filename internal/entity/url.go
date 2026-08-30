package entity

import (
	"errors"
	"time"
)

var (
	ErrShortCodeEmpty   = errors.New("short code cannot be empty")
	ErrOriginalURLEmpty = errors.New("original URL cannot be empty")
)

type URL struct {
	ShortCode   string
	OriginalURL string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	ClickCount  int64
}

func NewURL(shortCode, originalURL string, ttl *time.Duration) (*URL, error) {
	if shortCode == "" {
		return nil, ErrShortCodeEmpty
	}
	if originalURL == "" {
		return nil, ErrOriginalURLEmpty
	}

	var expiresAt *time.Time
	if ttl != nil {
		exp := time.Now().Add(*ttl)
		expiresAt = &exp
	}

	return &URL{
		ShortCode:   shortCode,
		OriginalURL: originalURL,
		CreatedAt:   time.Now(),
		ExpiresAt:   expiresAt,
		ClickCount:  0,
	}, nil
}

func (u *URL) IsExpired() bool {
	if u.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*u.ExpiresAt)
}

func (u *URL) IncrementClick() {
	u.ClickCount++
}
