package ws

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Hub struct {
	mu      sync.RWMutex
	writeMu sync.Mutex
	clients map[int]map[*websocket.Conn]bool 
}

func NewHub() *Hub {
	return &Hub{clients: make(map[int]map[*websocket.Conn]bool)}
}

func (h *Hub) Register(userID int, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[userID] == nil {
		h.clients[userID] = make(map[*websocket.Conn]bool)
	}
	h.clients[userID][conn] = true
}

func (h *Hub) Unregister(userID int, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.clients[userID]; ok {
		delete(conns, conn)
		if len(conns) == 0 {
			delete(h.clients, userID)
		}
	}
}

func (h *Hub) Broadcast(userIDs []int, msg interface{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, id := range userIDs {
		for conn := range h.clients[id] {
			h.writeMu.Lock()
			_ = conn.WriteJSON(msg)
			h.writeMu.Unlock()
		}
	}
}