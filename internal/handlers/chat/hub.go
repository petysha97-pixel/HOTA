package chat

import (
	"HOTA/internal/models"
	repo "HOTA/internal/repositories/chat"
	"sync"
)

type socketEvent struct {
	Type      string              `json:"type"`
	UserID    int                 `json:"userID,omitempty"`
	Message   *models.ChatMessage `json:"message,omitempty"`
	ClientID  string              `json:"clientID,omitempty"`
	Duplicate bool                `json:"duplicate,omitempty"`
	Code      int                 `json:"code,omitempty"`
	Error     string              `json:"error,omitempty"`
	ChatType  string              `json:"chatType,omitempty"`
	ChatID    int                 `json:"chatID,omitempty"`
	LastID    int64               `json:"lastID,omitempty"`
}

// Hub хранит только подключения. История сообщений живёт в SQLite.
type hub struct {
	mu      sync.Mutex
	clients map[*socketClient]bool
	byIP    map[string]int
}

func newHub() *hub { return &hub{clients: make(map[*socketClient]bool), byIP: make(map[string]int)} }
func (h *hub) reserve(ip string) *socketClient {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(h.clients) >= 256 || h.byIP[ip] >= 20 {
		return nil
	}
	c := &socketClient{hub: h, ip: ip, send: make(chan socketEvent, 64), done: make(chan struct{})}
	h.clients[c] = true
	h.byIP[ip]++
	return c
}

// До успешной авторизации соединение не участвует в рассылке.
func (h *hub) authenticate(c *socketClient, userID int, token string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	count := 0
	for other := range h.clients {
		if other.userID == userID {
			count++
		}
	}
	if count >= 3 {
		return false
	}
	c.userID = userID
	c.token = token
	return true
}
func (h *hub) snapshot() []*socketClient {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := []*socketClient{}
	for c := range h.clients {
		if c.userID > 0 {
			out = append(out, c)
		}
	}
	return out
}
func (h *hub) remove(c *socketClient) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[c] {
		delete(h.clients, c)
		h.byIP[c.ip]--
		if h.byIP[c.ip] == 0 {
			delete(h.byIP, c.ip)
		}
	}
}

// Личные сообщения получают только два собеседника; для проекта проверяем текущее участие.
func (h *hub) publish(message models.ChatMessage, peer int, origin *socketClient) {
	for _, c := range h.snapshot() {
		if c == origin {
			continue
		}
		m := message
		if m.ChatType == "direct" {
			if c.userID != m.UserID && c.userID != peer {
				continue
			}
			if c.userID == peer {
				m.ChatID = m.UserID
			}
		} else {
			if _, err := repo.ProjectState(m.ChatID, c.userID); err != nil {
				continue
			}
		}
		c.enqueue(socketEvent{Type: "message.created", Message: &m})
	}
}

// Прочтение синхронизируем между устройствами этого пользователя, без чужих read receipts.
func (h *hub) readUpdate(me int, kind string, id int, lastID int64, origin *socketClient) {
	for _, c := range h.snapshot() {
		if c.userID == me && c != origin {
			c.enqueue(socketEvent{Type: "read.updated", ChatType: kind, ChatID: id, LastID: lastID})
		}
	}
}
