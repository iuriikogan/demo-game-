package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/pacanelegpt/backend/internal/api/handlers"
	"github.com/pacanelegpt/backend/internal/config"
	"github.com/pacanelegpt/backend/internal/service/vertex"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cfg, err := config.LoadConfig(ctx)
	if err != nil {
		log.Fatalf("Fatal error loading configuration: %v", err)
	}

	vertexClient, err := vertex.NewClient(cfg)
	if err != nil {
		log.Fatalf("Fatal error initializing Vertex AI client: %v", err)
	}

	h := handlers.NewHandler(cfg, vertexClient)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", h.Healthz)
	mux.HandleFunc("/api/v1/odds/sports", h.AnalyzeSportsOdds)
	mux.HandleFunc("/api/v1/strategy/card-game", h.AnalyzeCardGame)
	mux.HandleFunc("/api/v1/assistant/chat", h.Chat)
	mux.HandleFunc("/api/v1/vision/analyze", h.AnalyzeBoardImage)

	// Serve static web & mobile frontend app
	fs := http.FileServer(http.Dir("./frontend"))
	mux.Handle("/", fs)

	server := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Printf("Starting pacaneleGPT backend server on port %s (env: %s, project: %s)...", cfg.Port, cfg.Environment, cfg.ProjectID)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", err)
		}
	}()

	// Graceful shutdown handling
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop
	log.Println("Shutting down server gracefully...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error shutting down server: %v", fmt.Errorf("server shutdown error: %w", err))
	} else {
		log.Println("Server stopped cleanly.")
	}
}
