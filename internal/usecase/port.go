package usecase

import (
	"context"
	"errors"

	"github.com/viktorra/url_shortener/internal/entity"
)

var (
	ErrURLNotFound      = errors.New("URL not found")
	ErrShortCodeExists  = errors.New("short code already exists")
	ErrURLExpired       = errors.New("URL has expired")
	ErrInvalidShortCode = errors.New("invalid short code")
)

type URLRepository interface {
	Save(ctx context.Context, url *entity.URL) error
	FindByShortCode(ctx context.Context, shortCode string) (*entity.URL, error)
	Exists(ctx context.Context, shortCode string) (bool, error)
}
