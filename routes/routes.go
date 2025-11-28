package routes

import (
	"encoding/json"
	"log"
	"net/http"
)

// APIResponse is a small wrapper for JSON responses
type APIResponse struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// WriteJSON writes a JSON response with given status code.
func WriteJSON(w http.ResponseWriter, code int, resp APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("write json error: %v", err)
	}
}

// WriteText writes a plain text response.
func WriteText(w http.ResponseWriter, code int, text string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(code)
	if _, err := w.Write([]byte(text)); err != nil {
		log.Printf("write text error: %v", err)
	}
}

// RegisterRoutes registers standard routes on the provided ServeMux.
// Pass wsHandler to mount the websocket endpoint. This centralizes routing in one place.
func RegisterRoutes(mux *http.ServeMux, wsHandler http.HandlerFunc) {
	// Simple health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, APIResponse{Status: "ok", Message: "healthy"})
	})

	// Plain text ping
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		WriteText(w, http.StatusOK, "pong")
		log.Printf("http /ping responded to %s", r.RemoteAddr)
	})

	// JSON ping under /api
	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, http.StatusOK, APIResponse{Status: "ok", Message: "pong"})
	})

	// WebSocket endpoint (provided by caller)
	mux.Handle("/ws", wsHandler)
}
