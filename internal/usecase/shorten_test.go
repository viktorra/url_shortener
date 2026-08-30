package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/viktorra/url_shortener/internal/entity"
)

type shortenMockRepo struct {
	data map[string]*entity.URL
}

func newShortenMockRepo() *shortenMockRepo {
	return &shortenMockRepo{data: make(map[string]*entity.URL)}
}

func (m *shortenMockRepo) Save(_ context.Context, url *entity.URL) error {
	m.data[url.ShortCode] = url
	return nil
}

func (m *shortenMockRepo) FindByShortCode(_ context.Context, shortCode string) (*entity.URL, error) {
	url, ok := m.data[shortCode]
	if !ok {
		return nil, ErrURLNotFound
	}
	return url, nil
}

func (m *shortenMockRepo) Exists(_ context.Context, shortCode string) (bool, error) {
	_, ok := m.data[shortCode]
	return ok, nil
}

func TestShortenUseCase_Execute(t *testing.T) {
	tests := []struct {
		name          string
		req           ShortenRequest
		setup         func(*shortenMockRepo)
		wantCode      string
		wantErr       error
		checkResponse func(*ShortenResponse) bool
	}{
		{
			name: "auto-generated code",
			req: ShortenRequest{
				OriginalURL: "https://example.com",
			},
			setup:    func(r *shortenMockRepo) {},
			wantCode: "",
			wantErr:  nil,
			checkResponse: func(r *ShortenResponse) bool {
				return r.ShortCode != "" && r.OriginalURL == "https://example.com"
			},
		},
		{
			name: "custom code",
			req: ShortenRequest{
				OriginalURL: "https://google.com",
				CustomCode:  "mycode",
			},
			setup:    func(r *shortenMockRepo) {},
			wantCode: "mycode",
			wantErr:  nil,
			checkResponse: func(r *ShortenResponse) bool {
				return r.ShortCode == "mycode" && r.OriginalURL == "https://google.com"
			},
		},
		{
			name: "custom code already exists",
			req: ShortenRequest{
				OriginalURL: "https://google.com",
				CustomCode:  "existing",
			},
			setup: func(r *shortenMockRepo) {
				url, _ := entity.NewURL("existing", "https://other.com", nil)
				r.data["existing"] = url
			},
			wantCode:      "",
			wantErr:       ErrShortCodeExists,
			checkResponse: nil,
		},
		{
			name: "with TTL",
			req: ShortenRequest{
				OriginalURL: "https://example.com",
				TTL:         func() *time.Duration { d := 1 * time.Hour; return &d }(),
			},
			setup:    func(r *shortenMockRepo) {},
			wantCode: "",
			wantErr:  nil,
			checkResponse: func(r *ShortenResponse) bool {
				return r.ExpiresAt != nil && r.ExpiresAt.After(time.Now())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newShortenMockRepo()
			tt.setup(repo)
			uc := NewShortenUseCase(repo)

			resp, err := uc.Execute(context.Background(), tt.req)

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
			if tt.wantCode != "" && resp.ShortCode != tt.wantCode {
				t.Errorf("shortCode = %q, want %q", resp.ShortCode, tt.wantCode)
			}
			if tt.checkResponse != nil && !tt.checkResponse(resp) {
				t.Errorf("response check failed: %+v", resp)
			}
		})
	}
}

func TestShortenUseCase_GenerateUniqueCode(t *testing.T) {
	repo := newShortenMockRepo()
	// Fill up some codes
	for i := 0; i < 5; i++ {
		url, _ := entity.NewURL("code"+string(rune('0'+i)), "https://example.com", nil)
		repo.data[url.ShortCode] = url
	}

	uc := NewShortenUseCase(repo)
	code, err := uc.generateUniqueCode(context.Background())

	if err != nil {
		t.Fatalf("generateUniqueCode error: %v", err)
	}
	if code == "" {
		t.Fatal("generated empty code")
	}
	if len(code) != 7 {
		t.Errorf("code length = %d, want 7", len(code))
	}
	if _, exists := repo.data[code]; exists {
		t.Errorf("generated code %q already exists in repo", code)
	}
}
