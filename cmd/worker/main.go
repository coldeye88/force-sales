package main

import (
	"context"
	"force-sales/internal/config"
	"force-sales/internal/jobs"
	"force-sales/internal/logging"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	logger := logging.New(log.Writer(), cfg.LogLevel)
	srv := jobs.NewServer(cfg.RedisAddr, cfg.RedisPassword)
	mux := jobs.NewMux()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := srv.Run(mux); err != nil {
			logger.Error("worker stopped", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	srv.Shutdown()
}
