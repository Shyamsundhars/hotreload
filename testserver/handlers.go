package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// handleRoot is the landing page. Change Greeting in main.go and save —
// the next request will return the new message immediately.
func handleRoot(w http.ResponseWriter, r *http.Request) {
	log.Printf("[handler] GET / from %s", r.RemoteAddr)
	fmt.Fprintf(w,
		"%s\n\nVersion : %s\nTime    : %s\n\nEndpoints:\n  /        this page\n  /health  liveness check\n  /info    JSON details\n  /slow    5-second response (tests kill-during-request)\n",
		Greeting,
		Version,
		time.Now().Format(time.RFC3339),
	)
}

// handleHealth is a simple liveness probe.
func handleHealth(w http.ResponseWriter, r *http.Request) {
	log.Printf("[handler] GET /health from %s", r.RemoteAddr)
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "OK")
}

// handleInfo returns a JSON response. Useful for checking the version
// after a hot reload — curl http://localhost:8080/info | jq .
func handleInfo(w http.ResponseWriter, r *http.Request) {
	log.Printf("[handler] GET /info from %s", r.RemoteAddr)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{
		"version":  Version,
		"greeting": Greeting,
		"time":     time.Now().Format(time.RFC3339),
	})
}

// handleSlow sleeps for 5 seconds before responding. Use this to demonstrate
// that hotreload kills mid-flight requests cleanly when it restarts the server:
//
//  1. Open http://localhost:8080/slow in your browser (it will hang for 5s).
//  2. While it is hanging, save any .go file to trigger a hot reload.
//  3. hotreload will kill the server (and the slow request) immediately —
//     your browser will get a connection-reset error, proving the old process
//     was fully terminated before the new one started.
func handleSlow(w http.ResponseWriter, r *http.Request) {
	log.Printf("[handler] GET /slow from %s — sleeping 5s", r.RemoteAddr)
	time.Sleep(5 * time.Second)
	log.Printf("[handler] /slow completed for %s", r.RemoteAddr)
	fmt.Fprintln(w, "That was slow!")
}
