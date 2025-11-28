package connmgr

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Manager keeps track of active websocket connections and allows broadcasting messages.
type Manager struct {
	mu    sync.Mutex
	conns map[*websocket.Conn]struct{}
	idMap map[string]*websocket.Conn
	rev   map[*websocket.Conn]string
	times map[*websocket.Conn]time.Time
}

// New creates a new Manager.
func New() *Manager {
	return &Manager{
		conns: make(map[*websocket.Conn]struct{}),
		idMap: make(map[string]*websocket.Conn),
		rev:   make(map[*websocket.Conn]string),
		times: make(map[*websocket.Conn]time.Time),
	}
}

// Add registers a connection.
func (m *Manager) Add(c *websocket.Conn) {
	m.mu.Lock()
	m.conns[c] = struct{}{}
	m.times[c] = time.Now().UTC()
	m.mu.Unlock()
	log.Printf("connmgr: added connection %v (total=%d)", c.RemoteAddr(), m.Count())
}

// RegisterID associates a client-provided id with the connection.
// If id is empty this is a no-op.
func (m *Manager) RegisterID(c *websocket.Conn, id string) {
	if id == "" {
		return
	}
	m.mu.Lock()
	m.idMap[id] = c
	m.rev[c] = id
	m.mu.Unlock()
	log.Printf("connmgr: registered id %s for %v", id, c.RemoteAddr())
}

// Remove unregisters a connection.
func (m *Manager) Remove(c *websocket.Conn) {
	m.mu.Lock()
	delete(m.conns, c)
	delete(m.times, c)
	if id, ok := m.rev[c]; ok {
		delete(m.idMap, id)
		delete(m.rev, c)
	}
	m.mu.Unlock()
	log.Printf("connmgr: removed connection %v (total=%d)", c.RemoteAddr(), m.Count())
}

// Broadcast sends a text message to all registered connections.
// Connections that error during write will be removed.
// It returns the number of successful writes and the number of failures.
func (m *Manager) Broadcast(msg []byte) (sent int, failed int) {
	m.mu.Lock()
	conns := make([]*websocket.Conn, 0, len(m.conns))
	for c := range m.conns {
		conns = append(conns, c)
	}
	m.mu.Unlock()

	for _, c := range conns {
		if err := c.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Printf("broadcast write error to %v: %v", c.RemoteAddr(), err)
			// remove conn
			m.Remove(c)
			c.Close()
			failed++
		} else {
			log.Printf("broadcast wrote message to %v", c.RemoteAddr())
			sent++
		}
	}
	return sent, failed
}

// Count returns current connection count.
func (m *Manager) Count() int {
	m.mu.Lock()
	n := len(m.conns)
	m.mu.Unlock()
	return n
}

// List returns the remote addresses of current connections.
func (m *Manager) List() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := make([]string, 0, len(m.conns))
	for c := range m.conns {
		if id, ok := m.rev[c]; ok && id != "" {
			list = append(list, id+"@"+c.RemoteAddr().String())
		} else {
			list = append(list, c.RemoteAddr().String())
		}
	}
	return list
}

// ClientInfo is the structured information about a connected client.
type ClientInfo struct {
	ID          string    `json:"id,omitempty"`
	Addr        string    `json:"addr"`
	ConnectedAt time.Time `json:"connectedAt"`
}

// ListInfo returns detailed info for each connected client.
func (m *Manager) ListInfo() []ClientInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := make([]ClientInfo, 0, len(m.conns))
	for c := range m.conns {
		id := ""
		if v, ok := m.rev[c]; ok {
			id = v
		}
		t := time.Time{}
		if tt, ok := m.times[c]; ok {
			t = tt
		}
		ci := ClientInfo{ID: id, Addr: c.RemoteAddr().String(), ConnectedAt: t}
		list = append(list, ci)
	}
	return list
}

// SendTo sends a message to a specific client identified by remote address.
// Returns (true, nil) if sent, (false, nil) if target not found, or (false, err) on write error.
func (m *Manager) SendTo(addr string, msg []byte) (bool, error) {
	m.mu.Lock()
	// find the connection pointer
	var target *websocket.Conn
	for c := range m.conns {
		if c.RemoteAddr().String() == addr {
			target = c
			break
		}
	}
	m.mu.Unlock()

	if target == nil {
		return false, nil
	}

	if err := target.WriteMessage(websocket.TextMessage, msg); err != nil {
		log.Printf("sendto write error to %v: %v", target.RemoteAddr(), err)
		m.Remove(target)
		target.Close()
		return false, fmt.Errorf("write error: %w", err)
	}
	log.Printf("sent message to %v", target.RemoteAddr())
	return true, nil
}

// SendToID sends a message to a specific client by its registered id.
// Returns (true, nil) if sent, (false, nil) if target not found, or (false, err) on write error.
func (m *Manager) SendToID(id string, msg []byte) (bool, error) {
	m.mu.Lock()
	target, ok := m.idMap[id]
	m.mu.Unlock()
	if !ok || target == nil {
		return false, nil
	}
	if err := target.WriteMessage(websocket.TextMessage, msg); err != nil {
		log.Printf("sendtoid write error to %v: %v", target.RemoteAddr(), err)
		m.Remove(target)
		target.Close()
		return false, fmt.Errorf("write error: %w", err)
	}
	log.Printf("sent message to id %s (%v)", id, target.RemoteAddr())
	return true, nil
}
