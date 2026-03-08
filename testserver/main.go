// testserver demonstrates hotreload against a realistic multi-file Go server.
//
// It intentionally:
//   - Spawns a background goroutine that logs every second (proves real-time streaming)
//   - Holds a TCP port (proves the old process is fully killed before the new one starts)
//   - Has logic spread across multiple files (proves multi-file watching works)
//
// To trigger a hot reload: change the Version or Greeting constant and save.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// ── Change these and save to trigger a hot reload ─────────────────────────────

const (
	Version  = "1.0.1"
	Greeting = "Hello from testserver!"
	Port     = "8080"
)

// ─────────────────────────────────────────────────────────────────────────────

func main() {
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	log.Printf("[main] testserver v%s starting on :%s", Version, Port)

	// Background worker — logs every second so you can SEE real-time streaming.
	// If logs were buffered you'd only see them after the process exits.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go startWorker(ctx)

	// Register all HTTP routes.
	mux := http.NewServeMux()
	registerRoutes(mux)

	srv := &http.Server{
		Addr:    ":" + Port,
		Handler: mux,
	}

	// Graceful shutdown on SIGINT/SIGTERM.
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
		<-quit
		log.Printf("[main] shutdown signal received")
		cancel()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shutdownCancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("[main] listening on http://localhost:%s", Port)
	log.Printf("[main] greeting: %q", Greeting)
	log.Printf("[main] endpoints: / /health /info /slow")

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("[main] server error: %v", err)
		os.Exit(1)
	}

	log.Printf("[main] server shut down cleanly")
}
