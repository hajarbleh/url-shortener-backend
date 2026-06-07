package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/john-peter/url-shortener-backend/internal/handler"
	"github.com/john-peter/url-shortener-backend/internal/service"
	custValidator "github.com/john-peter/url-shortener-backend/internal/validator"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// mockURLService is a local testify mock — kept here to avoid an import cycle
// between the mocks package (which tests service) and the service package itself.
type mockURLService struct {
	mock.Mock
}

func (m *mockURLService) Shorten(ctx context.Context, input *service.ShortenInput) (*service.ShortenOutput, error) {
	args := m.Called(ctx, input)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*service.ShortenOutput), args.Error(1)
}

func (m *mockURLService) Redirect(ctx context.Context, shortCode string) (string, error) {
	args := m.Called(ctx, shortCode)
	return args.String(0), args.Error(1)
}

func (m *mockURLService) Delete(ctx context.Context, shortCode string) error {
	args := m.Called(ctx, shortCode)
	return args.Error(0)
}

func newTestRouter(svc *mockURLService) *gin.Engine {
	gin.SetMode(gin.TestMode)
	custValidator.Register()
	r := gin.New()
	h := handler.NewURLHandler(svc)
	r.POST("/shorten", h.Shorten)
	r.GET("/:code", h.Redirect)
	r.DELETE("/:code", h.Delete)
	return r
}

func postJSON(r *gin.Engine, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ── Shorten ───────────────────────────────────────────────────────────────────

func TestShortenHandler_Success(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	now := time.Now()
	svc.On("Shorten", mock.Anything, mock.MatchedBy(func(in *service.ShortenInput) bool {
		return in.LongURL == "https://example.com" && in.ShortCode == nil
	})).Return(&service.ShortenOutput{
		ID:        1,
		ShortCode: "abc123",
		LongURL:   "https://example.com",
		CreatedAt: now,
	}, nil)

	w := postJSON(r, `{"long_url":"https://example.com"}`)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp handler.ShortenResponse
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, uint(1), resp.ID)
	assert.Equal(t, "abc123", resp.ShortCode)
	assert.Equal(t, "https://example.com", resp.LongURL)
	svc.AssertExpectations(t)
}

func TestShortenHandler_WithCustomCode(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Shorten", mock.Anything, mock.MatchedBy(func(in *service.ShortenInput) bool {
		return in.ShortCode != nil && *in.ShortCode == "myalias"
	})).Return(&service.ShortenOutput{
		ID:        2,
		ShortCode: "myalias",
		LongURL:   "https://example.com",
		CreatedAt: time.Now(),
	}, nil)

	w := postJSON(r, `{"long_url":"https://example.com","short_code":"myalias"}`)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp handler.ShortenResponse
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "myalias", resp.ShortCode)
	svc.AssertExpectations(t)
}

func TestShortenHandler_WithExpiry(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	future := time.Now().Add(24 * time.Hour).Truncate(time.Second)
	svc.On("Shorten", mock.Anything, mock.MatchedBy(func(in *service.ShortenInput) bool {
		return in.ExpiresAt != nil
	})).Return(&service.ShortenOutput{
		ID:        3,
		ShortCode: "temp",
		LongURL:   "https://example.com",
		ExpiresAt: &future,
		CreatedAt: time.Now(),
	}, nil)

	body, _ := json.Marshal(map[string]any{
		"long_url":   "https://example.com",
		"expires_at": future.Format(time.RFC3339),
	})
	w := postJSON(r, string(body))

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp handler.ShortenResponse
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.NotNil(t, resp.ExpiresAt)
	svc.AssertExpectations(t)
}

func TestShortenHandler_MissingLongURL_Returns400(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	w := postJSON(r, `{}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Shorten")
}

func TestShortenHandler_InvalidURL_Returns400(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	w := postJSON(r, `{"long_url":"not-a-valid-url"}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Shorten")
}

func TestShortenHandler_ShortCodeTooLong_Returns400(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	// 21 chars — one over the max of 20
	w := postJSON(r, `{"long_url":"https://example.com","short_code":"abcdefghijklmnopqrstu"}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Shorten")
}

func TestShortenHandler_ShortCodeNonAlphanum_Returns400(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	w := postJSON(r, `{"long_url":"https://example.com","short_code":"my-alias"}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Shorten")
}

func TestShortenHandler_ExpiresAtInPast_Returns400(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	body := `{"long_url":"https://example.com","expires_at":"` + past + `"}`
	w := postJSON(r, body)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	svc.AssertNotCalled(t, "Shorten")
}

func TestShortenHandler_ShortCodeTaken_Returns409(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Shorten", mock.Anything, mock.Anything).Return(nil, service.ErrShortCodeTaken)

	w := postJSON(r, `{"long_url":"https://example.com","short_code":"taken"}`)

	assert.Equal(t, http.StatusConflict, w.Code)
	var body map[string]string
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.NotEmpty(t, body["error"])
	svc.AssertExpectations(t)
}

func TestShortenHandler_ServiceError_Returns500(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Shorten", mock.Anything, mock.Anything).Return(nil, errors.New("unexpected db error"))

	w := postJSON(r, `{"long_url":"https://example.com"}`)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}

// ── Redirect ──────────────────────────────────────────────────────────────────

func TestRedirectHandler_Success(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Redirect", mock.Anything, "abc123").Return("https://example.com", nil)

	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusMovedPermanently, w.Code)
	assert.Equal(t, "https://example.com", w.Header().Get("Location"))
	svc.AssertExpectations(t)
}

func TestRedirectHandler_NotFound_Returns404(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Redirect", mock.Anything, "missing").Return("", service.ErrURLNotFound)

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var body map[string]string
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "short code not found", body["error"])
	svc.AssertExpectations(t)
}

func TestRedirectHandler_Expired_Returns410(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Redirect", mock.Anything, "oldcode").Return("", service.ErrURLExpired)

	req := httptest.NewRequest(http.MethodGet, "/oldcode", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusGone, w.Code)
	var body map[string]string
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "short URL has expired", body["error"])
	svc.AssertExpectations(t)
}

func TestRedirectHandler_ServiceError_Returns500(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Redirect", mock.Anything, "abc123").Return("", errors.New("db failure"))

	req := httptest.NewRequest(http.MethodGet, "/abc123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}

// ── Delete ────────────────────────────────────────────────────────────────────

func TestDeleteHandler_Success(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Delete", mock.Anything, "abc123").Return(nil)

	req := httptest.NewRequest(http.MethodDelete, "/abc123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	svc.AssertExpectations(t)
}

func TestDeleteHandler_NotFound_Returns404(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Delete", mock.Anything, "missing").Return(service.ErrURLNotFound)

	req := httptest.NewRequest(http.MethodDelete, "/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	var body map[string]string
	assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	assert.Equal(t, "short code not found", body["error"])
	svc.AssertExpectations(t)
}

func TestDeleteHandler_ServiceError_Returns500(t *testing.T) {
	svc := &mockURLService{}
	r := newTestRouter(svc)

	svc.On("Delete", mock.Anything, "abc123").Return(errors.New("db failure"))

	req := httptest.NewRequest(http.MethodDelete, "/abc123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	svc.AssertExpectations(t)
}
