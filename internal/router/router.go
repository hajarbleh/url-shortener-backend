package router

import (
	"github.com/gin-gonic/gin"
	"github.com/john-peter/url-shortener-backend/internal/handler"
	"github.com/john-peter/url-shortener-backend/internal/service"
)

func New(urlService service.URLService) *gin.Engine {
	r := gin.Default()

	urlHandler := handler.NewURLHandler(urlService)

	r.POST("/shorten", urlHandler.Shorten)
	r.GET("/:code", urlHandler.Redirect)
	r.DELETE("/:code", urlHandler.Delete)

	return r
}
