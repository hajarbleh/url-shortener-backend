// @title           URL Shortener API
// @version         1.0
// @description     A simple URL shortener service.
// @host            localhost:8080
// @BasePath        /

package main

import (
	"log"
	"os"

	"context"

	_ "github.com/john-peter/url-shortener-backend/docs"
	"github.com/john-peter/url-shortener-backend/internal/cache"
	"github.com/john-peter/url-shortener-backend/internal/db"
	"github.com/john-peter/url-shortener-backend/internal/filter"
	"github.com/john-peter/url-shortener-backend/internal/repository"
	"github.com/john-peter/url-shortener-backend/internal/router"
	"github.com/john-peter/url-shortener-backend/internal/service"
	"github.com/john-peter/url-shortener-backend/internal/validator"
)

func main() {
	validator.Register()

	database, err := db.Connect(db.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     getEnv("DB_PORT", "3306"),
		User:     getEnv("DB_USER", "root"),
		Password: getEnv("DB_PASSWORD", ""),
		Name:     getEnv("DB_NAME", "url_shortener_db"),
	})
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	urlCache := cache.NewRedisCache(cache.Config{
		Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
	})

	urlRepo := repository.NewURLRepository(database)

	urlFilter := filter.NewBloomFilter(1_000_000, 0.01)
	codes, err := urlRepo.FindAllShortCodes(context.Background())
	if err != nil {
		log.Fatalf("failed to warm up bloom filter: %v", err)
	}
	for _, code := range codes {
		urlFilter.Add(code)
	}
	log.Printf("bloom filter warmed up with %d codes", len(codes))

	urlService := service.NewURLService(urlRepo, urlCache, urlFilter)

	r := router.New(urlService)

	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
