package main

import (
	"net/http"
)

// registerRoutes wires up all HTTP handlers onto mux.
// Adding a new endpoint here and saving will trigger a hot reload.
func registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/slow", handleSlow)
}
