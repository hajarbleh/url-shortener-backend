package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/john-peter/url-shortener-backend/internal/service"
)

// ShortenRequest is the request body for creating a short URL.
type ShortenRequest struct {
	LongURL   string     `json:"long_url"   binding:"required,url"                    example:"https://example.com/very/long/path"`
	ShortCode *string    `json:"short_code" binding:"omitempty,min=1,max=20,alphanum" example:"myalias"`
	ExpiresAt *time.Time `json:"expires_at" binding:"omitempty,future"                example:"2026-12-31T23:59:59Z"`
}

// ShortenResponse is the response body after creating a short URL.
type ShortenResponse struct {
	ID        uint       `json:"id"                   example:"1"`
	ShortCode string     `json:"short_code"           example:"abc123"`
	LongURL   string     `json:"long_url"             example:"https://example.com/very/long/path"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" example:"2026-12-31T23:59:59Z"`
	CreatedAt time.Time  `json:"created_at"           example:"2026-01-01T00:00:00Z"`
}

// ErrorResponse is a generic error response.
type ErrorResponse struct {
	Error string `json:"error" example:"short code not found"`
}

type URLHandler struct {
	service service.URLService
}

func NewURLHandler(svc service.URLService) *URLHandler {
	return &URLHandler{service: svc}
}

// Shorten godoc
// @Summary      Create a short URL
// @Description  Creates a new short URL for the given long URL. Optionally accepts a custom short code and expiry time.
// @Tags         urls
// @Accept       json
// @Produce      json
// @Param        body  body      ShortenRequest   true  "Shorten request"
// @Success      201   {object}  ShortenResponse
// @Failure      400   {object}  ErrorResponse
// @Failure      409   {object}  ErrorResponse  "Short code already taken"
// @Failure      500   {object}  ErrorResponse
// @Router       /shorten [post]
func (h *URLHandler) Shorten(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := h.service.Shorten(c.Request.Context(), &service.ShortenInput{
		LongURL:   req.LongURL,
		ShortCode: req.ShortCode,
		ExpiresAt: req.ExpiresAt,
	})
	if err != nil {
		if errors.Is(err, service.ErrShortCodeTaken) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.JSON(http.StatusCreated, ShortenResponse{
		ID:        output.ID,
		ShortCode: output.ShortCode,
		LongURL:   output.LongURL,
		ExpiresAt: output.ExpiresAt,
		CreatedAt: output.CreatedAt,
	})
}

// Redirect godoc
// @Summary      Redirect to long URL
// @Description  Looks up the short code and redirects to the original long URL.
// @Tags         urls
// @Param        code  path  string  true  "Short code"  example(abc123)
// @Success      301
// @Failure      404   {object}  ErrorResponse  "Short code not found"
// @Failure      410   {object}  ErrorResponse  "Short URL has expired"
// @Failure      500   {object}  ErrorResponse
// @Router       /{code} [get]
func (h *URLHandler) Redirect(c *gin.Context) {
	code := c.Param("code")

	longURL, err := h.service.Redirect(c.Request.Context(), code)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrURLNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "short code not found"})
		case errors.Is(err, service.ErrURLExpired):
			c.JSON(http.StatusGone, gin.H{"error": "short URL has expired"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.Redirect(http.StatusMovedPermanently, longURL)
}

// Delete godoc
// @Summary      Delete a short URL
// @Description  Deletes the short URL associated with the given short code.
// @Tags         urls
// @Param        code  path  string  true  "Short code"  example(abc123)
// @Success      204
// @Failure      404   {object}  ErrorResponse  "Short code not found"
// @Failure      500   {object}  ErrorResponse
// @Router       /{code} [delete]
func (h *URLHandler) Delete(c *gin.Context) {
	code := c.Param("code")

	if err := h.service.Delete(c.Request.Context(), code); err != nil {
		if errors.Is(err, service.ErrURLNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "short code not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		return
	}

	c.Status(http.StatusNoContent)
}
