package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/viktorra/url_shortener/internal/adapter/handler"
	"github.com/viktorra/url_shortener/internal/adapter/repository"
	"github.com/viktorra/url_shortener/internal/infrastructure"
	"github.com/viktorra/url_shortener/internal/usecase"
)

func main() {
	cfg := infrastructure.LoadConfig()

	urlRepo := repository.NewInMemoryURLRepository()

	shortenUC := usecase.NewShortenUseCase(urlRepo)
	redirectUC := usecase.NewRedirectUseCase(urlRepo)

	urlHandler := handler.NewURLHandler(shortenUC, redirectUC)

	router := infrastructure.NewRouter(urlHandler)

	server := &http.Server{
		Addr:         cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	go func() {
		log.Printf("Server starting on %s", cfg.HTTPPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}
