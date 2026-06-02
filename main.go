package main

import (
	"log"

	"github.com/john-peter/url-shortener-backend/internal/repository"
	"github.com/john-peter/url-shortener-backend/internal/router"
	"github.com/john-peter/url-shortener-backend/internal/service"
	"github.com/john-peter/url-shortener-backend/internal/validator"
)

func main() {
	validator.Register()

	// TODO: initialise DB connection and pass to repository
	// db := db.Connect(...)
	urlRepo := repository.NewURLRepository(nil)
	urlService := service.NewURLService(urlRepo)

	r := router.New(urlService)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
