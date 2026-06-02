package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/john-peter/url-shortener-backend/internal/service"
)

type ShortenRequest struct {
	LongURL   string     `json:"long_url"   binding:"required,url"`
	ShortCode *string    `json:"short_code" binding:"omitempty,min=1,max=20,alphanum"`
	ExpiresAt *time.Time `json:"expires_at" binding:"omitempty,future"`
}

type ShortenResponse struct {
	ID        uint       `json:"id"`
	ShortCode string     `json:"short_code"`
	LongURL   string     `json:"long_url"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type URLHandler struct {
	service service.URLService
}

func NewURLHandler(svc service.URLService) *URLHandler {
	return &URLHandler{service: svc}
}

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

func (h *URLHandler) Redirect(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing short code"})
		return
	}

	// TODO: look up original URL from storage
	c.JSON(http.StatusNotFound, gin.H{"error": "short code not found"})
}

func (h *URLHandler) Delete(c *gin.Context) {
	code := c.Param("code")
	if code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing short code"})
		return
	}

	// TODO: delete from storage
	c.JSON(http.StatusNoContent, nil)
}
