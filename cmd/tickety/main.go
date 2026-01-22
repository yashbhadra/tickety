package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/grafana/go-mysql-server/server"
	"github.com/grafana/prometheus-alertmanager/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg := config.Load()
	log := logger.New(cfg.LogLevel)

	server, err := server.NewServer()
	if err != nil {
		panic(err)
	}

	defer server.Shutdown()

	go func() {
		log.Info("Starting server...")
		if err := server.Start(); err != http.ErrServerClosed {
			log.Fatal("Server error:", err)
		}
	}()
	<-ctx.Done()
	log.Info("Shutting down server...")
	server.Shutdown(context.Background())
}
