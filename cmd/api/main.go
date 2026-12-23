package main

import (
	"context"
	"force-sales/internal/auth"
	"force-sales/internal/config"
	"force-sales/internal/httpx"
	"force-sales/internal/logging"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	logger := logging.New(log.Writer(), cfg.LogLevel)
	tokens, err := auth.NewTokenManager([]byte(cfg.JWTSigningKey), cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	if err != nil {
		logger.Error("invalid auth configuration", "error", err)
		return
	}
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: httpx.NewRouter(tokens), ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		logger.Info("API listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("API server stopped", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdown, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		logger.Error("API shutdown failed", "error", err)
	}
}
