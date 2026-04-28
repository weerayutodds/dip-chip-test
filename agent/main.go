package main

import (
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/tnl/dip-chip-agent/reader"
	"github.com/tnl/dip-chip-agent/ws"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// BIND_ADDR controls the listen interface.
	// Default "127.0.0.1" (localhost only). Set to "0.0.0.0" in Docker.
	bindAddr := os.Getenv("BIND_ADDR")
	if bindAddr == "" {
		bindAddr = "127.0.0.1"
	}

	// RESTRICT_LOCALHOST=false disables the localhost-only middleware.
	// Set to "false" when running behind a trusted network (e.g. Docker internal network).
	restrictLocalhost := os.Getenv("RESTRICT_LOCALHOST") != "false"

	r := reader.New()
	hub := ws.New()

	// Forward card events to WebSocket clients.
	go func() {
		for evt := range r.Events {
			switch evt.Type {
			case reader.EventInserted:
				hub.Broadcast("card_inserted", nil)
			case reader.EventData:
				hub.Broadcast("card_data", evt.Data)
			case reader.EventRemoved:
				hub.Broadcast("card_removed", nil)
			case reader.EventError:
				hub.Broadcast("card_error", map[string]string{"error": evt.Error.Error()})
			}
		}
	}()

	r.Start()

	wrap := func(h http.HandlerFunc) http.HandlerFunc {
		if restrictLocalhost {
			return localhostOnly(h)
		}
		return h
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health",      wrap(handleHealth(r)))
	mux.HandleFunc("/card/status", wrap(handleCardStatus(r)))
	mux.HandleFunc("/card/read",   wrap(handleCardRead(r)))
	mux.HandleFunc("/ws",          wrap(hub.ServeHTTP))

	addr := bindAddr + ":" + port
	log.Printf("[Agent] Listening on http://%s", addr)
	log.Printf("[Agent] WebSocket   on ws://%s/ws", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("[Agent] Fatal: %v", err)
	}
}

// ── Middleware ────────────────────────────────────────────────────────────────

func localhostOnly(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || (host != "127.0.0.1" && host != "::1") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// ── Handlers ──────────────────────────────────────────────────────────────────

func handleHealth(r *reader.Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status":          "UP",
			"readerConnected": r.ReaderConnected(),
			"cardPresent":     r.CardPresent(),
		})
	}
}

func handleCardStatus(r *reader.Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"readerConnected": r.ReaderConnected(),
			"cardPresent":     r.CardPresent(),
		})
	}
}

func handleCardRead(r *reader.Reader) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		data, err := r.ReadCard()
		if err != nil {
			status := http.StatusInternalServerError
			if err.Error() == "no reader connected" || err.Error() == "no card present" {
				status = http.StatusBadRequest
			}
			writeJSON(w, status, map[string]any{"success": false, "error": err.Error()})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": data})
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
