package webcoket

import (
	"HOTA/internal/models"
	"HOTA/internal/repositories"
	"HOTA/internal/service"
	"database/sql"
	"github.com/gorilla/websocket"
	_ "modernc.org/sqlite"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestChatAuthenticationLimitsAndRevocation(t *testing.T) {
	t.Setenv("SECRET_JWT", "test-only-websocket-secret-at-least-32-bytes")
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "ws.db"))
	if err != nil {
		t.Fatal(err)
	}
	old := models.UserDB
	models.UserDB = db
	defer func() { models.UserDB = old; db.Close() }()
	if _, err := db.Exec("CREATE TABLE users(id INTEGER PRIMARY KEY,Password TEXT NOT NULL);INSERT INTO users VALUES(1,'test')"); err != nil {
		t.Fatal(err)
	}
	if err := repositories.EnsureTokenVersion(db); err != nil {
		t.Fatal(err)
	}
	token, err := service.CreatJWT(1)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(Chat))
	defer server.Close()
	address := "ws" + strings.TrimPrefix(server.URL, "http")
	headers := http.Header{"Authorization": []string{"Bearer " + token.Token}}
	if conn, response, err := websocket.DefaultDialer.Dial(address, nil); err == nil {
		conn.Close()
		t.Fatal("anonymous accepted")
	} else if response == nil || response.StatusCode != 401 {
		t.Fatal("expected 401")
	}
	foreign := headers.Clone()
	foreign.Set("Origin", "https://other.example")
	if conn, response, err := websocket.DefaultDialer.Dial(address, foreign); err == nil {
		conn.Close()
		t.Fatal("foreign origin accepted")
	} else if response == nil || response.StatusCode != 403 {
		t.Fatal("expected 403")
	}
	first, _, err := websocket.DefaultDialer.Dial(address, headers)
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	second, _, err := websocket.DefaultDialer.Dial(address, headers)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	if conn, response, err := websocket.DefaultDialer.Dial(address, headers); err == nil {
		conn.Close()
		t.Fatal("third connection accepted")
	} else if response == nil || response.StatusCode != 429 {
		t.Fatal("expected 429")
	}
	first.SetReadDeadline(time.Now().Add(2 * time.Second))
	first.WriteMessage(websocket.TextMessage, []byte("hello"))
	_, message, err := first.ReadMessage()
	if err != nil || string(message) != "hello" {
		t.Fatalf("echo failed: %s %v", message, err)
	}
	second.SetReadDeadline(time.Now().Add(2 * time.Second))
	second.WriteMessage(websocket.TextMessage, []byte(strings.Repeat("x", 16*1024+1)))
	if _, _, err := second.ReadMessage(); !websocket.IsCloseError(err, websocket.CloseMessageTooBig) {
		t.Fatalf("oversize not closed: %v", err)
	}
	if _, err := db.Exec("UPDATE users SET token_version=token_version+1 WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	first.SetReadDeadline(time.Now().Add(2 * time.Second))
	first.WriteMessage(websocket.TextMessage, []byte("after revocation"))
	if _, _, err := first.ReadMessage(); !websocket.IsCloseError(err, websocket.ClosePolicyViolation) {
		t.Fatalf("revoked socket active: %v", err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		connections.Lock()
		active := len(connections.byIP)
		connections.Unlock()
		if active == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("connections not released")
		}
		time.Sleep(time.Millisecond)
	}
}
