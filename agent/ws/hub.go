// Package ws provides a WebSocket broadcast hub.
package ws

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		// Allow only localhost origins
		origin := r.Header.Get("Origin")
		return origin == "" ||
			origin == "http://localhost:5173" ||
			origin == "http://127.0.0.1:5173" ||
			origin == "http://localhost:3000" ||
			origin == "http://127.0.0.1:3000"
	},
}

// Hub manages WebSocket clients and broadcasts messages to all of them.
type Hub struct {
	mu      sync.RWMutex
	clients map[*websocket.Conn]struct{}
}

// New creates an initialised Hub.
func New() *Hub {
	return &Hub{clients: make(map[*websocket.Conn]struct{})}
}

// ServeHTTP upgrades an HTTP connection to WebSocket and registers the client.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] Upgrade error: %v", err)
		return
	}

	h.mu.Lock()
	h.clients[conn] = struct{}{}
	h.mu.Unlock()

	log.Println("[WS] Client connected")

	// Read loop — keeps connection alive and detects close.
	go func() {
		defer func() {
			h.mu.Lock()
			delete(h.clients, conn)
			h.mu.Unlock()
			conn.Close()
			log.Println("[WS] Client disconnected")
		}()
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
}

// Broadcast sends a JSON message to every connected client.
func (h *Hub) Broadcast(event string, payload any) {
	type msg struct {
		Event string `json:"event"`
		Data  any    `json:"data,omitempty"`
	}
	b, err := json.Marshal(msg{Event: event, Data: payload})
	if err != nil {
		log.Printf("[WS] Marshal error: %v", err)
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()
	for conn := range h.clients {
		if err := conn.WriteMessage(websocket.TextMessage, b); err != nil {
			log.Printf("[WS] Write error: %v", err)
		}
	}
}
