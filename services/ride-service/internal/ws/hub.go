package ws

import (
	errs "ride-service/internal/errors"
	"sync"
	"time"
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

	if existing, ok := h.clients[client.passengerID]; ok {
		existing.Close()
	}

	h.clients[client.passengerID] = client

}

func (h *Hub) Unregister(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if existing, ok := h.clients[client.passengerID]; ok && existing == client {
		delete(h.clients, client.passengerID)
	}
}

func (h *Hub) SendToPassenger(passengerID string, msg []byte) error {
	h.mu.RLock()
	client, ok := h.clients[passengerID]
	h.mu.RUnlock()
	if !ok {
		return errs.ErrClientNotConnected
	}

	client.Send(msg)
	time.Sleep(1 * time.Second)
	return nil
}

func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
