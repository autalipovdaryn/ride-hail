package ws

import (
	errs "driver-service/internal/errors"
	"sync"
)

type Hub struct {
	clients map[string]*Client
	mu      sync.RWMutex
}

func NewWSHub() *Hub {
	return &Hub{
		clients: make(map[string]*Client),
	}
}

func (h *Hub) Register(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if existing, ok := h.clients[client.driverID]; ok {
		existing.Close()
	}

	h.clients[client.driverID] = client

}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if existing, ok := h.clients[client.driverID]; ok && existing == client {
		delete(h.clients, client.driverID)
	}
}

func (h *Hub) SendToDriver(driverID string, msg []byte) error {
	h.mu.RLock()
	client, ok := h.clients[driverID]
	h.mu.RUnlock()
	if !ok {
		return errs.ErrClientNotConnected
	}

	client.Send(msg)
	return nil
}

func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
