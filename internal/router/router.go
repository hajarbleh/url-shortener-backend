package router

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/john-peter/url-shortener-backend/internal/handler"
	"github.com/john-peter/url-shortener-backend/internal/service"
)

func New(urlService service.URLService) *gin.Engine {
	r := gin.Default()
	r.Use(cors.Default())

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	urlHandler := handler.NewURLHandler(urlService)

	r.POST("/shorten", urlHandler.Shorten)
	r.GET("/:code", urlHandler.Redirect)
	r.DELETE("/:code", urlHandler.Delete)

	r.GET("/health_check", healthCheck)

	return r
}

func healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{})
}
