package webcoket

import (
	"HOTA/internal/service"
	"github.com/gorilla/websocket"
	"net/http"
	"strings"
	"sync"
	"time"
)

var upgrader = websocket.Upgrader{HandshakeTimeout: 5 * time.Second}
var connections = struct {
	sync.Mutex
	byIP map[string]int
}{byIP: make(map[string]int)}

// Учебное эхо доступно только с действующим токеном и ограничено по ресурсам.
func Chat(w http.ResponseWriter, r *http.Request) {
	token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if _, err := service.ValidateToken(token); err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}
	ip := service.ClientIP(r)
	connections.Lock()
	if connections.byIP[ip] >= 2 {
		connections.Unlock()
		http.Error(w, "Слишком много соединений", http.StatusTooManyRequests)
		return
	}
	connections.byIP[ip]++
	connections.Unlock()
	defer func() {
		connections.Lock()
		connections.byIP[ip]--
		if connections.byIP[ip] == 0 {
			delete(connections.byIP, ip)
		}
		connections.Unlock()
	}()
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	// WebSocket после Upgrade требует собственных ограничений и тайм-аутов.
	conn.SetReadLimit(16 * 1024)
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	for {
		kind, message, err := conn.ReadMessage()
		if err != nil {
			return
		}
		// Смена пароля отзывает доступ также у уже открытого соединения.
		if _, err := service.ValidateToken(token); err != nil {
			conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "Сессия завершена"), time.Now().Add(time.Second))
			return
		}
		conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if err := conn.WriteMessage(kind, message); err != nil {
			return
		}
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	}
}
