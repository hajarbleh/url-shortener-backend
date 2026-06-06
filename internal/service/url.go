package service

import (
	"context"
	"errors"
	"time"

	"github.com/john-peter/url-shortener-backend/internal/cache"
	"github.com/john-peter/url-shortener-backend/internal/filter"
	"github.com/john-peter/url-shortener-backend/internal/model"
	"github.com/john-peter/url-shortener-backend/internal/repository"
	"github.com/john-peter/url-shortener-backend/internal/shortcode"
)

const defaultCacheTTL = 24 * time.Hour

var (
	ErrShortCodeTaken = errors.New("short code is already taken")
	ErrURLNotFound    = errors.New("short code not found")
	ErrURLExpired     = errors.New("short URL has expired")
)

type ShortenInput struct {
	LongURL   string
	ShortCode *string
	ExpiresAt *time.Time
}

type ShortenOutput struct {
	ID        uint
	ShortCode string
	LongURL   string
	ExpiresAt *time.Time
	CreatedAt time.Time
}

type URLService interface {
	Shorten(ctx context.Context, input *ShortenInput) (*ShortenOutput, error)
	Redirect(ctx context.Context, shortCode string) (longURL string, err error)
	Delete(ctx context.Context, shortCode string) error
}

type urlService struct {
	repo   repository.URLRepository
	cache  cache.URLCache
	filter filter.URLFilter
}

func NewURLService(repo repository.URLRepository, cache cache.URLCache, filter filter.URLFilter) URLService {
	return &urlService{repo: repo, cache: cache, filter: filter}
}

func (s *urlService) Delete(ctx context.Context, shortCode string) error {
	err := s.repo.DeleteByShortCode(ctx, shortCode)
	if errors.Is(err, repository.ErrNotFound) {
		return ErrURLNotFound
	}
	if err != nil {
		return err
	}
	_ = s.cache.Delete(ctx, shortCode)
	return nil
}

func (s *urlService) Redirect(ctx context.Context, shortCode string) (string, error) {
	// Bloom filter — if the code is definitely not in the set, skip cache and DB
	if !s.filter.MightExist(shortCode) {
		return "", ErrURLNotFound
	}

	// Cache hit — skip DB entirely
	if longURL, err := s.cache.Get(ctx, shortCode); err == nil {
		return longURL, nil
	}

	// Cache miss — query DB
	url, err := s.repo.FindByShortCode(ctx, shortCode)
	if errors.Is(err, repository.ErrNotFound) {
		return "", ErrURLNotFound
	}
	if err != nil {
		return "", err
	}
	if url.IsExpired() {
		return "", ErrURLExpired
	}

	// Populate cache — best-effort, a failure here doesn't affect the response
	_ = s.cache.Set(ctx, shortCode, url.LongURL, cacheTTL(url))

	return url.LongURL, nil
}

// cacheTTL returns the TTL for a cache entry.
// For URLs with an expiry, it uses the remaining time so the cache entry
// expires together with the URL. For permanent URLs, a fixed TTL is used
// to prevent stale entries from living forever.
func cacheTTL(url *model.URL) time.Duration {
	if url.ExpiresAt != nil {
		return time.Until(*url.ExpiresAt)
	}
	return defaultCacheTTL
}

func (s *urlService) Shorten(ctx context.Context, input *ShortenInput) (*ShortenOutput, error) {
	url := &model.URL{
		LongURL:   input.LongURL,
		ExpiresAt: input.ExpiresAt,
	}

	if input.ShortCode != nil {
		return s.shortenWithCustomCode(ctx, url, *input.ShortCode)
	}

	return s.shortenWithGeneratedCode(ctx, url)
}

func (s *urlService) shortenWithCustomCode(ctx context.Context, url *model.URL, code string) (*ShortenOutput, error) {
	taken, err := s.repo.ExistsByShortCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, ErrShortCodeTaken
	}

	url.ShortCode = &code
	if err := s.repo.Create(ctx, url); err != nil {
		return nil, err
	}

	s.filter.Add(code)
	return toOutput(url), nil
}

func (s *urlService) shortenWithGeneratedCode(ctx context.Context, url *model.URL) (*ShortenOutput, error) {
	err := s.repo.Transact(ctx, func(tx repository.URLRepository) error {
		if err := tx.Create(ctx, url); err != nil {
			return err
		}
		code, err := assignGeneratedCode(ctx, tx, url.ID)
		if err != nil {
			return err
		}
		url.ShortCode = &code
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.filter.Add(*url.ShortCode)
	return toOutput(url), nil
}

// assignGeneratedCode first tries base62-encoding the row ID (with a small
// offset window). If every encoded value is already taken — indicating a
// targeted collision attack — it falls back to random code generation whose
// output cannot be predicted or pre-claimed.
func assignGeneratedCode(ctx context.Context, repo repository.URLRepository, id uint) (string, error) {
	const idRetries = 5
	for offset := uint(0); offset < idRetries; offset++ {
		code := shortcode.Encode(id + offset)
		err := repo.UpdateShortCode(ctx, id, code)
		if err == nil {
			return code, nil
		}
		if !errors.Is(err, repository.ErrDuplicateShortCode) {
			return "", err
		}
	}

	const randomRetries = 10
	for range randomRetries {
		code, err := shortcode.Random(shortcode.DefaultRandomLength)
		if err != nil {
			return "", err
		}
		err = repo.UpdateShortCode(ctx, id, code)
		if err == nil {
			return code, nil
		}
		if !errors.Is(err, repository.ErrDuplicateShortCode) {
			return "", err
		}
	}

	return "", errors.New("failed to assign a unique short code after retries")
}

func toOutput(url *model.URL) *ShortenOutput {
	return &ShortenOutput{
		ID:        url.ID,
		ShortCode: *url.ShortCode,
		LongURL:   url.LongURL,
		ExpiresAt: url.ExpiresAt,
		CreatedAt: url.CreatedAt,
	}
}
