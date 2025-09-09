package main

import (
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/cometbft/cometbft/abci/server"
	"go.uber.org/zap"
)

func TestABCIConnection(t *testing.T) {
	// Simple logger
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// App config
	app := &BockApplication{
		logger: logger,
		config: &AppConfig{
			LogLevel: "debug",
			HTTPPort: 8082, // fixed test HTTP port
			DataDir:  "test-data",
		},
	}

	// Pick a random free port for ABCI
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("Failed to listen: %v", err)
	}
	addr := ln.Addr().String()
	ln.Close()

	srv := server.NewSocketServer(addr, app)
	if err := srv.Start(); err != nil {
		t.Fatalf("Error starting ABCI server: %v", err)
	}
	defer srv.Stop()

	t.Logf("ABCI server started on %s", addr)

	// Start HTTP health server in background
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"status":"healthy"}`))
		})
		http.ListenAndServe(":8082", mux)
	}()

	t.Log("HTTP server started on port 8082")
	t.Log("Running for 2s...")
	time.Sleep(2 * time.Second)
}
