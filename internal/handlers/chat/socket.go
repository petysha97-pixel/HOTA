package chat

import (
	repo "HOTA/internal/repositories/chat"
	"HOTA/internal/service"
	"encoding/json"
	"errors"
	"github.com/gorilla/websocket"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type socketFrame struct {
	Type     string `json:"type"`
	Token    string `json:"token,omitempty"`
	ChatType string `json:"chatType,omitempty"`
	ChatID   int    `json:"chatID,omitempty"`
	Text     string `json:"text,omitempty"`
	ClientID string `json:"clientID,omitempty"`
	LastID   int64  `json:"lastID,omitempty"`
}
type socketClient struct {
	hub    *hub
	ip     string
	conn   *websocket.Conn
	userID int
	token  string
	send   chan socketEvent
	done   chan struct{}
	once   sync.Once
}

func (c *socketClient) close() {
	c.once.Do(func() {
		close(c.done)
		if c.conn != nil {
			c.conn.Close()
		}
		c.hub.remove(c)
	})
}

// Медленный клиент отключается, а не заставляет сервер копить сообщения без ограничения.
func (c *socketClient) enqueue(event socketEvent) {
	select {
	case <-c.done:
		return
	default:
	}
	select {
	case c.send <- event:
	case <-c.done:
	default:
		c.close()
	}
}
func decodeFrame(data []byte) (socketFrame, error) {
	var frame socketFrame
	if !utf8.Valid(data) {
		return frame, errors.New("ожидается UTF-8")
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&frame); err != nil {
		return frame, err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return frame, errors.New("ожидается один JSON объект")
	}
	return frame, nil
}
func allowedChatOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	allowed := os.Getenv("CHAT_ALLOWED_ORIGINS")
	if allowed == "" {
		allowed = "http://localhost:5500,http://127.0.0.1:5500"
	}
	for _, value := range strings.Split(allowed, ",") {
		if origin == strings.TrimSpace(value) {
			return true
		}
	}
	return false
}

// Браузер передаёт JWT первым кадром, а не в URL. На авторизацию даём 5 секунд.
func (h *Handler) Socket(w http.ResponseWriter, r *http.Request) {
	if r.URL.RawQuery != "" {
		http.Error(w, "Токен передаётся первым сообщением, без параметров URL", 400)
		return
	}
	c := h.hub.reserve(service.ClientIP(r))
	if c == nil {
		http.Error(w, "Слишком много соединений", 429)
		return
	}
	defer c.close()
	upgrader := websocket.Upgrader{HandshakeTimeout: 5 * time.Second, CheckOrigin: allowedChatOrigin, ReadBufferSize: 4096, WriteBufferSize: 4096}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	c.conn = conn
	conn.SetReadLimit(8192)
	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	kind, data, err := conn.ReadMessage()
	if err != nil {
		return
	}
	frame, err := decodeFrame(data)
	if err != nil || kind != websocket.TextMessage || frame.Type != "auth" {
		conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(1008, "Требуется авторизация"), time.Now().Add(time.Second))
		return
	}
	subject, err := service.ValidateToken(frame.Token)
	if err != nil {
		conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(1008, "Не авторизован"), time.Now().Add(time.Second))
		return
	}
	userID, err := strconv.Atoi(subject)
	if err != nil {
		return
	}
	if !h.hub.authenticate(c, userID, frame.Token) {
		conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseTryAgainLater, "Слишком много соединений пользователя"), time.Now().Add(time.Second))
		return
	}
	// Единственная запись до старта writer. Дальше все JSON-кадры пишет только writer.
	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err := conn.WriteJSON(socketEvent{Type: "ready", UserID: userID}); err != nil {
		return
	}
	conn.SetReadLimit(32 * 1024)
	conn.SetReadDeadline(time.Now().Add(70 * time.Second))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(70 * time.Second)) })
	go c.writer()
	window := time.Now()
	frames := 0
	for {
		kind, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if kind != websocket.TextMessage {
			return
		}
		if time.Since(window) >= time.Minute {
			window = time.Now()
			frames = 0
		}
		frames++
		if frames > 60 {
			return
		}
		if _, err := service.ValidateToken(c.token); err != nil {
			return
		}
		conn.SetReadDeadline(time.Now().Add(70 * time.Second))
		frame, err := decodeFrame(data)
		if err != nil {
			c.enqueue(socketEvent{Type: "error", Code: 400, Error: "Неверный формат события"})
			continue
		}
		// Не отражаем огромный некорректный clientID в сообщении об ошибке.
		if len(frame.ClientID) > 80 {
			frame.ClientID = ""
		}
		if frame.ChatID <= 0 || (frame.ChatType != "direct" && frame.ChatType != "project") {
			c.enqueue(socketEvent{Type: "error", Code: 400, Error: "Неверный чат", ClientID: frame.ClientID})
			continue
		}
		switch frame.Type {
		case "send":
			if err := validateMessage(frame.Text, frame.ClientID); err != nil {
				c.enqueue(socketEvent{Type: "error", Code: 400, Error: err.Error(), ClientID: frame.ClientID})
				continue
			}
			message, duplicate, err := h.send(c.userID, frame.ChatID, frame.ChatType, frame.Text, frame.ClientID, c)
			if err != nil {
				code, text := errorStatus(err)
				c.enqueue(socketEvent{Type: "error", Code: code, Error: text, ClientID: frame.ClientID})
				continue
			}
			c.enqueue(socketEvent{Type: "ack", Message: &message, ClientID: frame.ClientID, Duplicate: duplicate})
		case "read":
			if err := h.markRead(c.userID, frame.ChatID, frame.ChatType, frame.LastID, c); err != nil {
				code, text := errorStatus(err)
				c.enqueue(socketEvent{Type: "error", Code: code, Error: text})
				continue
			}
			c.enqueue(socketEvent{Type: "read.updated", ChatType: frame.ChatType, ChatID: frame.ChatID, LastID: frame.LastID})
		default:
			c.enqueue(socketEvent{Type: "error", Code: 400, Error: "Неизвестное событие"})
		}
	}
}

// Одна горутина пишет в сокет; другая читает. Это правило gorilla/websocket.
func (c *socketClient) writer() {
	defer c.close()
	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-c.done:
			return
		case event := <-c.send:
			if _, err := service.ValidateToken(c.token); err != nil {
				return
			}
			// Права перепроверяем прямо перед записью: участника могли исключить, пока кадр стоял в очереди.
			projectID := 0
			if event.Message != nil && event.Message.ChatType == "project" {
				projectID = event.Message.ChatID
			}
			if event.ChatType == "project" {
				projectID = event.ChatID
			}
			if projectID > 0 {
				if _, err := repo.ProjectState(projectID, c.userID); err != nil {
					continue
				}
			}
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteJSON(event); err != nil {
				return
			}
		case <-ticker.C:
			if _, err := service.ValidateToken(c.token); err != nil {
				return
			}
			if err := c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(10*time.Second)); err != nil {
				return
			}
		}
	}
}
