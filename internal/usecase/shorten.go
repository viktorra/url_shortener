package usecase

import (
	"context"
	"crypto/rand"
	"time"

	"github.com/viktorra/url_shortener/internal/entity"
)

type ShortenUseCase struct {
	repo URLRepository
}

func NewShortenUseCase(repo URLRepository) *ShortenUseCase {
	return &ShortenUseCase{repo: repo}
}

type ShortenRequest struct {
	OriginalURL string
	CustomCode  string
	TTL         *time.Duration
}

type ShortenResponse struct {
	ShortCode   string
	ShortURL    string
	OriginalURL string
	ExpiresAt   *time.Time
}

const (
	alphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLen  = 7
)

func (uc *ShortenUseCase) Execute(ctx context.Context, req ShortenRequest) (*ShortenResponse, error) {
	shortCode := req.CustomCode
	if shortCode == "" {
		var err error
		shortCode, err = uc.generateUniqueCode(ctx)
		if err != nil {
			return nil, err
		}
	} else {
		exists, err := uc.repo.Exists(ctx, shortCode)
		if err != nil {
			return nil, err
		}
		if exists {
			return nil, ErrShortCodeExists
		}
	}

	url, err := entity.NewURL(shortCode, req.OriginalURL, req.TTL)
	if err != nil {
		return nil, err
	}

	if err := uc.repo.Save(ctx, url); err != nil {
		return nil, err
	}

	return &ShortenResponse{
		ShortCode:   url.ShortCode,
		ShortURL:    "http://localhost:8080/" + url.ShortCode,
		OriginalURL: url.OriginalURL,
		ExpiresAt:   url.ExpiresAt,
	}, nil
}

func (uc *ShortenUseCase) generateUniqueCode(ctx context.Context) (string, error) {
	for i := 0; i < 10; i++ {
		code := generateRandomCode(codeLen)
		exists, err := uc.repo.Exists(ctx, code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", ErrShortCodeExists
}

func generateRandomCode(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		for i := range b {
			b[i] = alphabet[0]
		}
	}
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}
