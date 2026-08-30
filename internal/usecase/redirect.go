package usecase

import (
	"context"
)

type RedirectUseCase struct {
	repo URLRepository
}

func NewRedirectUseCase(repo URLRepository) *RedirectUseCase {
	return &RedirectUseCase{repo: repo}
}

type RedirectResponse struct {
	OriginalURL string
}

func (uc *RedirectUseCase) Execute(ctx context.Context, shortCode string) (*RedirectResponse, error) {
	url, err := uc.repo.FindByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if url.IsExpired() {
		return nil, ErrURLExpired
	}

	url.IncrementClick()
	if err := uc.repo.Save(ctx, url); err != nil {
		return nil, err
	}

	return &RedirectResponse{
		OriginalURL: url.OriginalURL,
	}, nil
}
