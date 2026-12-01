package service

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const MaxRequestBytes int64 = 64 * 1024
const maxRateEntries = 10000

type requestWindow struct {
	count int
	until time.Time
}
type requestLimiter struct {
	mu          sync.Mutex
	entries     map[string]requestWindow
	now         func() time.Time
	lastCleanup time.Time
}

func newRequestLimiter() *requestLimiter {
	return &requestLimiter{entries: make(map[string]requestWindow), now: time.Now}
}

// Счётчик защищён мьютексом. Истёкшие записи удаляем, размер карты ограничен.
func (l *requestLimiter) allow(key string, limit int, window time.Duration) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if l.lastCleanup.IsZero() || now.Sub(l.lastCleanup) >= time.Minute {
		for k, v := range l.entries {
			if !now.Before(v.until) {
				delete(l.entries, k)
			}
		}
		l.lastCleanup = now
	}
	entry, exists := l.entries[key]
	if !exists || !now.Before(entry.until) {
		if !exists && len(l.entries) >= maxRateEntries {
			return false, 60
		}
		entry = requestWindow{until: now.Add(window)}
	}
	if entry.count >= limit {
		seconds := int(entry.until.Sub(now).Seconds()) + 1
		return false, seconds
	}
	entry.count++
	l.entries[key] = entry
	return true, 0
}

// Используем адрес соединения. Заголовки X-Forwarded-For от клиента не считаем доверенными.
func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	if ip := net.ParseIP(r.RemoteAddr); ip != nil {
		return ip.String()
	}
	return "unknown"
}

// Ограничиваем частоту входа и опасных действий до вызова обработчиков.
func RequestLimits(next http.Handler) http.Handler {
	limiter := newRequestLimiter()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Запрещаем кешировать также ошибки гостевых маршрутов до роутера.
		if strings.HasPrefix(r.URL.Path, "/public/") {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			if r.Method == http.MethodGet {
				key, cap := "public-json:", 120
				if strings.Contains(r.URL.Path, "/images/") {
					key, cap = "public-images:", 300
				}
				if ok, retry := limiter.allow(key+ClientIP(r), cap, time.Minute); !ok {
					w.Header().Set("Retry-After", strconv.Itoa(retry))
					http.Error(w, "Слишком много запросов", 429)
					return
				}
			}
		}
		limit := 0
		window := time.Minute
		if r.Method == http.MethodPost && r.URL.Path == "/user/auth" {
			limit = 10
		}
		if r.Method == http.MethodPost && r.URL.Path == "/user" {
			limit = 5
			window = 10 * time.Minute
		}
		if (r.Method == http.MethodPatch || r.Method == http.MethodPut) && (r.URL.Path == "/user/password" || r.URL.Path == "/user/email") {
			limit = 5
		}
		if r.Method == http.MethodDelete && r.URL.Path == "/user/delete" {
			limit = 5
		}
		if r.Method == http.MethodPost && r.URL.Path == "/project" {
			limit = 5
		}
		if r.Method == http.MethodGet && (r.URL.Path == "/users" || r.URL.Path == "/projects" || r.URL.Path == "/slots" || strings.HasSuffix(r.URL.Path, "/candidates")) {
			limit = 120
		}
		if r.Method == http.MethodGet && r.URL.Path == "/ws/chats" {
			limit = 10
		}
		if limit > 0 {
			allowed, retry := limiter.allow(ClientIP(r)+"|"+r.URL.Path, limit, window)
			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(retry))
				http.Error(w, "Слишком много попыток. Попробуйте позже", http.StatusTooManyRequests)
				return
			}
		}
		// Для загрузки одного фото разрешаем больший запрос только на точном маршруте.
		maxBytes := MaxRequestBytes
		parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if r.Method == http.MethodPost && len(parts) == 3 && parts[0] == "project" && parts[2] == "images" {
			if id, err := strconv.Atoi(parts[1]); err == nil && id > 0 {
				maxBytes = 4 << 20
				if ok, retry := limiter.allow("image-upload:"+ClientIP(r), 20, time.Minute); !ok {
					w.Header().Set("Retry-After", strconv.Itoa(retry))
					http.Error(w, "Слишком много загрузок", 429)
					return
				}
			}
		}
		// Проверяем весь размер до обработчика: большой запрос не успеет изменить БД.
		if r.ContentLength > maxBytes {
			http.Error(w, "Запрос слишком большой", http.StatusRequestEntityTooLarge)
			return
		}
		if r.Body != nil && r.Body != http.NoBody {
			original := r.Body
			data, err := io.ReadAll(http.MaxBytesReader(w, original, maxBytes))
			original.Close()
			if err != nil {
				var tooLarge *http.MaxBytesError
				if errors.As(err, &tooLarge) {
					http.Error(w, "Запрос слишком большой", http.StatusRequestEntityTooLarge)
				} else {
					http.Error(w, "Не удалось прочитать запрос", http.StatusBadRequest)
				}
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(data))
			// Общая квота аккаунта действует и при смене IP. Email не сохраняем в карте открытым текстом.
			if r.Method == http.MethodPost && r.URL.Path == "/user/auth" {
				var input struct{ Email string }
				if json.Unmarshal(data, &input) == nil && input.Email != "" {
					sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(input.Email))))
					if ok, retry := limiter.allow(fmt.Sprintf("login-account:%x", sum), 10, 15*time.Minute); !ok {
						w.Header().Set("Retry-After", strconv.Itoa(retry))
						http.Error(w, "Слишком много попыток. Попробуйте позже", 429)
						return
					}
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Тайм-ауты не позволяют медленному клиенту бесконечно держать HTTP-соединение.
func NewHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: CORSMiddleware(RequestLimits(handler)),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 * 1024}
}
