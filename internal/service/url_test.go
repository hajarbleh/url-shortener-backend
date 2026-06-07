package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/john-peter/url-shortener-backend/internal/cache"
	"github.com/john-peter/url-shortener-backend/internal/mocks"
	"github.com/john-peter/url-shortener-backend/internal/model"
	"github.com/john-peter/url-shortener-backend/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func newService(repo *mocks.MockURLRepository, c *mocks.MockURLCache, f *mocks.MockURLFilter) URLService {
	return NewURLService(repo, c, f)
}

// ── Shorten ───────────────────────────────────────────────────────────────────

func TestShorten_CustomCode_Success(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "mylink"
	repo.On("ExistsByShortCode", mock.Anything, code).Return(false, nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).
		Run(func(args mock.Arguments) {
			args.Get(1).(*model.URL).ID = 1
		}).
		Return(nil)
	urlFilter.On("Add", code).Return()

	out, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL:   "https://example.com",
		ShortCode: &code,
	})

	assert.NoError(t, err)
	assert.Equal(t, "mylink", out.ShortCode)
	assert.Equal(t, "https://example.com", out.LongURL)
	repo.AssertExpectations(t)
	urlFilter.AssertExpectations(t)
}

func TestShorten_CustomCode_AlreadyTaken(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "taken"
	repo.On("ExistsByShortCode", mock.Anything, code).Return(true, nil)

	_, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL:   "https://example.com",
		ShortCode: &code,
	})

	assert.ErrorIs(t, err, ErrShortCodeTaken)
	repo.AssertNotCalled(t, "Create")
	urlFilter.AssertNotCalled(t, "Add")
	repo.AssertExpectations(t)
}

func TestShorten_GeneratedCode_Success(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	repo.On("Transact", mock.Anything, mock.Anything).Return(nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).
		Run(func(args mock.Arguments) {
			args.Get(1).(*model.URL).ID = 1
		}).
		Return(nil)
	// Encode(1) = "1"
	repo.On("UpdateShortCode", mock.Anything, uint(1), "1").Return(nil)
	urlFilter.On("Add", "1").Return()

	out, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL: "https://example.com",
	})

	assert.NoError(t, err)
	assert.Equal(t, "1", out.ShortCode)
	repo.AssertExpectations(t)
	urlFilter.AssertExpectations(t)
}

func TestShorten_GeneratedCode_IDCollision_RetriesWithOffset(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	repo.On("Transact", mock.Anything, mock.Anything).Return(nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).
		Run(func(args mock.Arguments) {
			args.Get(1).(*model.URL).ID = 1
		}).
		Return(nil)
	repo.On("UpdateShortCode", mock.Anything, uint(1), "1").Return(repository.ErrDuplicateShortCode)
	repo.On("UpdateShortCode", mock.Anything, uint(1), "2").Return(repository.ErrDuplicateShortCode)
	repo.On("UpdateShortCode", mock.Anything, uint(1), "3").Return(nil)
	urlFilter.On("Add", "3").Return()

	out, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL: "https://example.com",
	})

	assert.NoError(t, err)
	assert.Equal(t, "3", out.ShortCode)
	repo.AssertExpectations(t)
	urlFilter.AssertExpectations(t)
}

func TestShorten_GeneratedCode_AllIDRetriesExhausted_FallsBackToRandom(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	repo.On("Transact", mock.Anything, mock.Anything).Return(nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).
		Run(func(args mock.Arguments) {
			args.Get(1).(*model.URL).ID = 1
		}).
		Return(nil)
	repo.On("UpdateShortCode", mock.Anything, uint(1), mock.MatchedBy(func(code string) bool {
		return code == "1" || code == "2" || code == "3" || code == "4" || code == "5"
	})).Return(repository.ErrDuplicateShortCode)
	repo.On("UpdateShortCode", mock.Anything, uint(1), mock.MatchedBy(func(code string) bool {
		return code != "1" && code != "2" && code != "3" && code != "4" && code != "5"
	})).Return(nil).Once()
	urlFilter.On("Add", mock.AnythingOfType("string")).Return()

	out, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL: "https://example.com",
	})

	assert.NoError(t, err)
	assert.NotEmpty(t, out.ShortCode)
	repo.AssertExpectations(t)
	urlFilter.AssertExpectations(t)
}

// ── Redirect ──────────────────────────────────────────────────────────────────

func TestRedirect_FilterReject(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	urlFilter.On("MightExist", "invalid").Return(false)

	_, err := svc.Redirect(context.Background(), "invalid")

	assert.ErrorIs(t, err, ErrURLNotFound)
	urlCache.AssertNotCalled(t, "Get")
	repo.AssertNotCalled(t, "FindByShortCode")
	urlFilter.AssertExpectations(t)
}

func TestRedirect_CacheHit(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	urlFilter.On("MightExist", "abc").Return(true)
	urlCache.On("Get", mock.Anything, "abc").Return("https://example.com", nil)

	longURL, err := svc.Redirect(context.Background(), "abc")

	assert.NoError(t, err)
	assert.Equal(t, "https://example.com", longURL)
	repo.AssertNotCalled(t, "FindByShortCode")
	urlFilter.AssertExpectations(t)
	urlCache.AssertExpectations(t)
}

func TestRedirect_CacheMiss_DBHit(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	longURL := "https://example.com"

	urlFilter.On("MightExist", code).Return(true)
	urlCache.On("Get", mock.Anything, code).Return("", cache.ErrCacheMiss)
	repo.On("FindByShortCode", mock.Anything, code).Return(&model.URL{
		ShortCode: &code,
		LongURL:   longURL,
	}, nil)
	urlCache.On("Set", mock.Anything, code, longURL, mock.AnythingOfType("time.Duration")).Return(nil)

	result, err := svc.Redirect(context.Background(), code)

	assert.NoError(t, err)
	assert.Equal(t, longURL, result)
	urlFilter.AssertExpectations(t)
	urlCache.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestRedirect_CacheMiss_DBHit_Expired(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	past := time.Now().Add(-time.Hour)

	urlFilter.On("MightExist", code).Return(true)
	urlCache.On("Get", mock.Anything, code).Return("", cache.ErrCacheMiss)
	repo.On("FindByShortCode", mock.Anything, code).Return(&model.URL{
		ShortCode: &code,
		LongURL:   "https://example.com",
		ExpiresAt: &past,
	}, nil)

	_, err := svc.Redirect(context.Background(), code)

	assert.ErrorIs(t, err, ErrURLExpired)
	urlCache.AssertNotCalled(t, "Set")
	urlFilter.AssertExpectations(t)
	urlCache.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestRedirect_CacheMiss_DBMiss(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "missing"
	urlFilter.On("MightExist", code).Return(true)
	urlCache.On("Get", mock.Anything, code).Return("", cache.ErrCacheMiss)
	repo.On("FindByShortCode", mock.Anything, code).Return(nil, repository.ErrNotFound)

	_, err := svc.Redirect(context.Background(), code)

	assert.ErrorIs(t, err, ErrURLNotFound)
	urlCache.AssertNotCalled(t, "Set")
	urlFilter.AssertExpectations(t)
	urlCache.AssertExpectations(t)
	repo.AssertExpectations(t)
}

func TestRedirect_CacheError_FallsBackToDB(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	longURL := "https://example.com"

	urlFilter.On("MightExist", code).Return(true)
	urlCache.On("Get", mock.Anything, code).Return("", errors.New("connection refused"))
	repo.On("FindByShortCode", mock.Anything, code).Return(&model.URL{
		ShortCode: &code,
		LongURL:   longURL,
	}, nil)
	urlCache.On("Set", mock.Anything, code, longURL, mock.AnythingOfType("time.Duration")).Return(nil)

	result, err := svc.Redirect(context.Background(), code)

	assert.NoError(t, err)
	assert.Equal(t, longURL, result)
	urlFilter.AssertExpectations(t)
	repo.AssertExpectations(t)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestDelete_Success_EvictsCache(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	repo.On("DeleteByShortCode", mock.Anything, code).Return(nil)
	urlCache.On("Delete", mock.Anything, code).Return(nil)

	err := svc.Delete(context.Background(), code)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
	urlCache.AssertExpectations(t)
}

func TestDelete_NotFound(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "missing"
	repo.On("DeleteByShortCode", mock.Anything, code).Return(repository.ErrNotFound)

	err := svc.Delete(context.Background(), code)

	assert.ErrorIs(t, err, ErrURLNotFound)
	urlCache.AssertNotCalled(t, "Delete")
	repo.AssertExpectations(t)
}

func TestDelete_CacheEvictionFails_StillReturnsSuccess(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	repo.On("DeleteByShortCode", mock.Anything, code).Return(nil)
	urlCache.On("Delete", mock.Anything, code).Return(errors.New("connection refused"))

	err := svc.Delete(context.Background(), code)

	assert.NoError(t, err)
	repo.AssertExpectations(t)
	urlCache.AssertExpectations(t)
}

func TestDelete_DBError(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	dbErr := errors.New("connection failed")
	repo.On("DeleteByShortCode", mock.Anything, code).Return(dbErr)

	err := svc.Delete(context.Background(), code)

	assert.ErrorIs(t, err, dbErr)
	urlCache.AssertNotCalled(t, "Delete")
	repo.AssertExpectations(t)
}

// ── Shorten — error paths ─────────────────────────────────────────────────────

func TestShorten_CustomCode_ExistsByShortCode_Error(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "mycode"
	dbErr := errors.New("connection failed")
	repo.On("ExistsByShortCode", mock.Anything, code).Return(false, dbErr)

	_, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL:   "https://example.com",
		ShortCode: &code,
	})

	assert.ErrorIs(t, err, dbErr)
	repo.AssertNotCalled(t, "Create")
	urlFilter.AssertNotCalled(t, "Add")
	repo.AssertExpectations(t)
}

func TestShorten_CustomCode_Create_Error(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "mycode"
	dbErr := errors.New("connection failed")
	repo.On("ExistsByShortCode", mock.Anything, code).Return(false, nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).Return(dbErr)

	_, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL:   "https://example.com",
		ShortCode: &code,
	})

	assert.ErrorIs(t, err, dbErr)
	urlFilter.AssertNotCalled(t, "Add")
	repo.AssertExpectations(t)
}

func TestShorten_CustomCode_WithExpiry(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "mylink"
	future := time.Now().Add(24 * time.Hour)
	repo.On("ExistsByShortCode", mock.Anything, code).Return(false, nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).
		Run(func(args mock.Arguments) {
			args.Get(1).(*model.URL).ID = 1
		}).
		Return(nil)
	urlFilter.On("Add", code).Return()

	out, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL:   "https://example.com",
		ShortCode: &code,
		ExpiresAt: &future,
	})

	assert.NoError(t, err)
	assert.NotNil(t, out.ExpiresAt)
	assert.WithinDuration(t, future, *out.ExpiresAt, time.Second)
	repo.AssertExpectations(t)
}

func TestShorten_GeneratedCode_Create_Error(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	dbErr := errors.New("connection failed")
	repo.On("Transact", mock.Anything, mock.Anything).Return(nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).Return(dbErr)

	_, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL: "https://example.com",
	})

	assert.ErrorIs(t, err, dbErr)
	urlFilter.AssertNotCalled(t, "Add")
	repo.AssertExpectations(t)
}

func TestShorten_GeneratedCode_AllRetriesExhausted_ReturnsError(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	repo.On("Transact", mock.Anything, mock.Anything).Return(nil)
	repo.On("Create", mock.Anything, mock.AnythingOfType("*model.URL")).
		Run(func(args mock.Arguments) {
			args.Get(1).(*model.URL).ID = 1
		}).
		Return(nil)
	// Every UpdateShortCode call (ID-based and random) returns ErrDuplicateShortCode.
	repo.On("UpdateShortCode", mock.Anything, uint(1), mock.AnythingOfType("string")).
		Return(repository.ErrDuplicateShortCode)

	_, err := svc.Shorten(context.Background(), &ShortenInput{
		LongURL: "https://example.com",
	})

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to assign a unique short code")
	urlFilter.AssertNotCalled(t, "Add")
	repo.AssertExpectations(t)
}

// ── Redirect — error paths ────────────────────────────────────────────────────

func TestRedirect_DBError(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	dbErr := errors.New("connection failed")
	urlFilter.On("MightExist", code).Return(true)
	urlCache.On("Get", mock.Anything, code).Return("", cache.ErrCacheMiss)
	repo.On("FindByShortCode", mock.Anything, code).Return(nil, dbErr)

	_, err := svc.Redirect(context.Background(), code)

	assert.ErrorIs(t, err, dbErr)
	urlCache.AssertNotCalled(t, "Set")
	repo.AssertExpectations(t)
}

func TestRedirect_CacheMiss_CacheSetFails_StillReturnsURL(t *testing.T) {
	repo := &mocks.MockURLRepository{}
	urlCache := &mocks.MockURLCache{}
	urlFilter := &mocks.MockURLFilter{}
	svc := newService(repo, urlCache, urlFilter)

	code := "abc"
	longURL := "https://example.com"
	urlFilter.On("MightExist", code).Return(true)
	urlCache.On("Get", mock.Anything, code).Return("", cache.ErrCacheMiss)
	repo.On("FindByShortCode", mock.Anything, code).Return(&model.URL{
		ShortCode: &code,
		LongURL:   longURL,
	}, nil)
	urlCache.On("Set", mock.Anything, code, longURL, mock.AnythingOfType("time.Duration")).
		Return(errors.New("cache failure"))

	result, err := svc.Redirect(context.Background(), code)

	assert.NoError(t, err)
	assert.Equal(t, longURL, result)
	repo.AssertExpectations(t)
	urlCache.AssertExpectations(t)
}
