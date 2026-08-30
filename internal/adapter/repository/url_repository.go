package repository

import (
	"context"
	"errors"
	"sync"

	"github.com/viktorra/url_shortener/internal/entity"
	"github.com/viktorra/url_shortener/internal/usecase"
)

type InMemoryURLRepository struct {
	mu   sync.RWMutex
	data map[string]*entity.URL
}

func NewInMemoryURLRepository() *InMemoryURLRepository {
	return &InMemoryURLRepository{
		data: make(map[string]*entity.URL),
	}
}

func (r *InMemoryURLRepository) Save(_ context.Context, url *entity.URL) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.data[url.ShortCode] = url
	return nil
}

func (r *InMemoryURLRepository) FindByShortCode(_ context.Context, shortCode string) (*entity.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	url, ok := r.data[shortCode]
	if !ok {
		return nil, usecase.ErrURLNotFound
	}
	return url, nil
}

func (r *InMemoryURLRepository) Exists(_ context.Context, shortCode string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.data[shortCode]
	return ok, nil
}

type PostgresURLRepository struct {
	// db *sql.DB
}

func NewPostgresURLRepository() *PostgresURLRepository {
	return &PostgresURLRepository{}
}

func (r *PostgresURLRepository) Save(ctx context.Context, url *entity.URL) error {
	return errors.New("not implemented: use InMemoryURLRepository for now")
}

func (r *PostgresURLRepository) FindByShortCode(ctx context.Context, shortCode string) (*entity.URL, error) {
	return nil, usecase.ErrURLNotFound
}

func (r *PostgresURLRepository) Exists(ctx context.Context, shortCode string) (bool, error) {
	return false, nil
}
