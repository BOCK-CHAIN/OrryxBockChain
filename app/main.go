package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cometbft/cometbft/abci/server"
	"go.uber.org/zap"

	"github.com/iPlatinum/bock/app/storage"
)

// main is the entrypoint for the BOCK ABCI++ application
func main() {
	// Load configuration
	config, err := LoadConfig()
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	var logger *zap.Logger
	if config.LogLevel == "debug" {
		logger, _ = zap.NewDevelopment()
	} else {
		logger, _ = zap.NewProduction()
	}
	defer logger.Sync()

	logger.Info("Starting BOCK ABCI++ application",
		zap.String("log_level", config.LogLevel),
		zap.String("data_dir", config.DataDir))

	// Create storage - for now using mock store
	store := storage.NewMockStore()
	defer store.Close()

	// Create ABCI++ application
	app := NewBockApplication(logger, config)

	// Context for graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start HTTP server for health checks
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"healthy"}`))
		})

		httpLn, err := net.Listen("tcp", ":8080")
		if err != nil {
			logger.Fatal("Error creating HTTP listener", zap.Error(err))
		}

		httpSrv := &http.Server{Handler: mux}
		logger.Info("HTTP server started", zap.Int("port", 8080))

		if err := httpSrv.Serve(httpLn); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", zap.Error(err))
		}
	}()

	// Start ABCI server
	socketAddr := "tcp://0.0.0.0:26658"
	srv := server.NewSocketServer(socketAddr, app)

	if err := srv.Start(); err != nil {
		logger.Fatal("Error starting ABCI server", zap.Error(err))
	}
	defer srv.Stop()

	logger.Info("ABCI server started", zap.String("address", socketAddr))
	logger.Info("BOCK blockchain ready - waiting for blocks...")

	// Handle shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	<-sigCh
	logger.Info("Received shutdown signal")

	// Graceful shutdown with timeout
	_, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	cancel()

	logger.Info("BOCK ABCI++ application stopped")
}
