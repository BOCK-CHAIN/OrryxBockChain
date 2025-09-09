package main

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func SimpleTest(t *testing.T) {
	// Simple test without all the ABCI complexity
	fmt.Println("Starting simple HTTP server test...")

	// Start HTTP server
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"healthy"}`))
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		fmt.Println("HTTP server starting on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("HTTP server error: %v\n", err)
		}
	}()

	// Wait a bit and test
	time.Sleep(2 * time.Second)

	// Test the health endpoint
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		fmt.Printf("Health check failed: %v\n", err)
	} else {
		defer resp.Body.Close()
		fmt.Printf("Health check successful: %s\n", resp.Status)
	}

	// Shutdown
	time.Sleep(1 * time.Second)
	server.Shutdown(context.Background())
	fmt.Println("Test completed")
}
