package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"taskmanagementapi/internal/config"
	"taskmanagementapi/internal/server"
)

func main() {
	cfg := config.MustLoad()

	srv, cleanup, err := server.New(cfg)
	if err != nil {
		log.Fatalf("server init: %v", err)
	}
	defer cleanup()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server listen: %v", err)
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.App.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown: %v", err)
	}
}
