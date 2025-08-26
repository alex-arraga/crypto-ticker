// internal/adapters/websocket_notifier.go
package adapters

import (
	"crypto-ticker/internal/domain"
	"encoding/json"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

type WebSocketNotifier struct {
	mu       sync.Mutex
	clients  map[*websocket.Conn]bool
	upgrader websocket.Upgrader
}

func NewWebSocketNotifier() *WebSocketNotifier {
	return &WebSocketNotifier{
		clients:  make(map[*websocket.Conn]bool),
		upgrader: websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }},
	}
}

func (w *WebSocketNotifier) HandleConnections(wr http.ResponseWriter, r *http.Request) {
	conn, err := w.upgrader.Upgrade(wr, r, nil)
	if err != nil {
		return
	}
	w.mu.Lock()
	w.clients[conn] = true
	w.mu.Unlock()
}

func (w *WebSocketNotifier) Broadcast(price domain.Price) {
	w.mu.Lock()
	defer w.mu.Unlock()

	msg, _ := json.Marshal(price)
	for client := range w.clients {
		client.WriteMessage(websocket.TextMessage, msg)
	}
}
