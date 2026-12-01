package service

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRequestBodyLimitBeforeHandler(t *testing.T) {
	calls := 0
	handler := RequestLimits(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		w.Write(body)
	}))
	for _, unknown := range []bool{false, true} {
		r := httptest.NewRequest("POST", "/anything", strings.NewReader(strings.Repeat("x", int(MaxRequestBytes)+1)))
		if unknown {
			r.ContentLength = -1
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 413 || calls != 0 {
			t.Fatalf("oversize reached handler: %d calls=%d", w.Code, calls)
		}
	}
	payload := bytes.Repeat([]byte("x"), int(MaxRequestBytes))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", "/anything", bytes.NewReader(payload)))
	if w.Code != 200 || calls != 1 || !bytes.Equal(w.Body.Bytes(), payload) {
		t.Fatal("boundary body changed")
	}
}
func TestRequestRateLimitsAndProxyHeaders(t *testing.T) {
	for _, test := range []struct {
		method, path string
		max          int
	}{{"POST", "/user/auth", 10}, {"POST", "/user", 5}, {"PATCH", "/user/password", 5}, {"PUT", "/user/email", 5}, {"DELETE", "/user/delete", 5}, {"GET", "/ws/chats", 10}} {
		t.Run(test.path+test.method, func(t *testing.T) {
			handler := RequestLimits(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
			for i := 0; i <= test.max; i++ {
				r := httptest.NewRequest(test.method, test.path, nil)
				r.RemoteAddr = "192.0.2.1:" + strconv.Itoa(1000+i)
				r.Header.Set("X-Forwarded-For", "203.0.113."+strconv.Itoa(i))
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				expected := 204
				if i == test.max {
					expected = 429
				}
				if w.Code != expected {
					t.Fatalf("attempt %d got %d", i, w.Code)
				}
				if w.Code == 429 && w.Header().Get("Retry-After") == "" {
					t.Fatal("no retry header")
				}
			}
			r := httptest.NewRequest(test.method, test.path, nil)
			r.RemoteAddr = "192.0.2.2:1000"
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != 204 {
				t.Fatal("other IP blocked")
			}
		})
	}
}
func TestRequestLimiterConcurrencyExpiryAndCapacity(t *testing.T) {
	limiter := newRequestLimiter()
	var group sync.WaitGroup
	var successes atomic.Int32
	for i := 0; i < 100; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if ok, _ := limiter.allow("same", 10, time.Minute); ok {
				successes.Add(1)
			}
		}()
	}
	group.Wait()
	if successes.Load() != 10 {
		t.Fatalf("successes=%d", successes.Load())
	}
	now := time.Now()
	limiter = newRequestLimiter()
	limiter.now = func() time.Time { return now }
	limiter.allow("same", 1, time.Minute)
	if ok, _ := limiter.allow("same", 1, time.Minute); ok {
		t.Fatal("limit ignored")
	}
	now = now.Add(time.Minute)
	if ok, _ := limiter.allow("same", 1, time.Minute); !ok {
		t.Fatal("expiry ignored")
	}
	for i := 0; i < maxRateEntries; i++ {
		limiter.allow(strconv.Itoa(i), 1, time.Minute)
	}
	if len(limiter.entries) != maxRateEntries {
		t.Fatal("unbounded storage")
	}
	if ok, _ := limiter.allow("new", 1, time.Minute); ok {
		t.Fatal("capacity bypass")
	}
	now = now.Add(2 * time.Minute)
	if ok, _ := limiter.allow("new", 1, time.Minute); !ok || len(limiter.entries) != 1 {
		t.Fatal("cleanup failed")
	}
}
func TestHTTPServerTimeoutsAndCORS(t *testing.T) {
	server := NewHTTPServer("127.0.0.1:0", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201) }))
	if server.ReadHeaderTimeout != 5*time.Second || server.ReadTimeout != 15*time.Second || server.WriteTimeout != 30*time.Second || server.IdleTimeout != time.Minute || server.MaxHeaderBytes != 16*1024 {
		t.Fatal("missing server limits")
	}
	w := httptest.NewRecorder()
	server.Handler.ServeHTTP(w, httptest.NewRequest("OPTIONS", "/user/auth", nil))
	if w.Code != 200 || w.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("preflight broken")
	}
	server.ReadHeaderTimeout = 50 * time.Millisecond
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	go server.Serve(listener)
	conn, err := net.Dial("tcp", listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(2 * time.Second))
	io.WriteString(conn, "GET / HTTP/1.1\r\nHost: localhost\r\n")
	response, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err == nil {
		response.Body.Close()
		if response.StatusCode == 201 {
			t.Fatal("incomplete headers reached handler")
		}
	}
	if timeout, ok := err.(net.Error); ok && timeout.Timeout() {
		t.Fatal("slow connection not closed")
	}
}
