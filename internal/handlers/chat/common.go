package chat

import (
	"HOTA/internal/models"
	repo "HOTA/internal/repositories/chat"
	"HOTA/internal/service"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Handler struct{ hub *hub }

// Один Handler и один hub обслуживают все чаты этого экземпляра сервера.
func New() *Handler { return &Handler{hub: newHub()} }

var clientIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{16,80}$`)

type sendInput struct {
	Text     string `json:"text"`
	ClientID string `json:"clientID"`
}
type readInput struct {
	LastID *int64 `json:"lastID"`
}

// Сохраняем пробелы и переносы кода, но не принимаем пустое сообщение и нулевой байт.
func validateMessage(text, clientID string) error {
	if strings.TrimSpace(text) == "" || utf8.RuneCountInString(text) > 2000 || strings.ContainsRune(text, 0) {
		return errors.New("сообщение должно содержать от 1 до 2000 символов без нулевого байта")
	}
	if !clientIDPattern.MatchString(clientID) {
		return errors.New("clientID: от 16 до 80 латинских букв, цифр, дефисов или подчёркиваний; используйте UUID")
	}
	return nil
}
func decodeBody(w http.ResponseWriter, r *http.Request, target any) bool {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32*1024))
	if err != nil {
		http.Error(w, "Слишком большой или повреждённый запрос", http.StatusRequestEntityTooLarge)
		return false
	}
	if !utf8.Valid(data) {
		http.Error(w, "Ожидается UTF-8", http.StatusBadRequest)
		return false
	}
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		http.Error(w, "Неверный JSON запроса", http.StatusBadRequest)
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Ожидается один JSON объект", http.StatusBadRequest)
		return false
	}
	return true
}
func identity(w http.ResponseWriter, r *http.Request, pathKey string) (int, int, bool) {
	me, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return 0, 0, false
	}
	id, err := strconv.Atoi(r.PathValue(pathKey))
	if err != nil || id <= 0 {
		http.Error(w, "Неверный ID чата", http.StatusBadRequest)
		return 0, 0, false
	}
	return me, id, true
}
func pageQuery(r *http.Request) (repo.HistoryQuery, error) {
	q := repo.HistoryQuery{Limit: 50}
	var err error
	for _, param := range []string{"after", "before"} {
		if value := r.URL.Query().Get(param); value != "" {
			id, e := strconv.ParseInt(value, 10, 64)
			if e != nil || id <= 0 {
				return q, repo.ErrCursor
			}
			if param == "after" {
				q.After = id
			} else {
				q.Before = id
			}
		}
	}
	if value := r.URL.Query().Get("limit"); value != "" {
		q.Limit, err = strconv.Atoi(value)
		if err != nil || q.Limit < 1 || q.Limit > 100 {
			return q, repo.ErrCursor
		}
	}
	if q.After > 0 && q.Before > 0 {
		return q, repo.ErrCursor
	}
	return q, nil
}
func listQuery(r *http.Request) (int, int, error) {
	limit, offset := 50, 0
	var err error
	if value := r.URL.Query().Get("limit"); value != "" {
		limit, err = strconv.Atoi(value)
		if err != nil {
			return 0, 0, repo.ErrCursor
		}
	}
	if value := r.URL.Query().Get("offset"); value != "" {
		offset, err = strconv.Atoi(value)
		if err != nil {
			return 0, 0, repo.ErrCursor
		}
	}
	if limit < 1 || limit > 100 || offset < 0 || offset > 10000 {
		return 0, 0, repo.ErrCursor
	}
	return limit, offset, nil
}
func errorStatus(err error) (int, string) {
	switch {
	case errors.Is(err, repo.ErrForbidden):
		return 403, err.Error()
	case errors.Is(err, repo.ErrNotFound):
		return 404, err.Error()
	case errors.Is(err, repo.ErrReadOnly), errors.Is(err, repo.ErrConflict):
		return 409, err.Error()
	case errors.Is(err, repo.ErrRateLimit):
		return 429, err.Error()
	case errors.Is(err, repo.ErrCursor):
		return 400, err.Error()
	}
	log.Printf("Ошибка чата: %v", err)
	return 500, "Ошибка обработки чата"
}
func fail(w http.ResponseWriter, err error) {
	status, message := errorStatus(err)
	if status == 429 {
		w.Header().Set("Retry-After", "60")
	}
	http.Error(w, message, status)
}
func jsonReply(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

// Сервер сначала сохраняет сообщение, а затем рассылает его подключённым клиентам.
func (h *Handler) send(me, id int, kind, text, clientID string, origin *socketClient) (models.ChatMessage, bool, error) {
	var m models.ChatMessage
	var duplicate bool
	var err error
	if kind == "direct" {
		m, duplicate, err = repo.SendDirect(me, id, text, clientID)
	} else if kind == "project" {
		m, duplicate, err = repo.SendProject(me, id, text, clientID)
	} else {
		return m, false, repo.ErrCursor
	}
	if err == nil && !duplicate {
		h.hub.publish(m, id, origin)
	}
	return m, duplicate, err
}
func (h *Handler) markRead(me, id int, kind string, lastID int64, origin *socketClient) error {
	var err error
	if lastID < 0 {
		return repo.ErrCursor
	}
	if kind == "direct" {
		err = repo.ReadDirect(me, id, lastID)
	} else if kind == "project" {
		err = repo.ReadProject(me, id, lastID)
	} else {
		return repo.ErrCursor
	}
	if err == nil {
		h.hub.readUpdate(me, kind, id, lastID, origin)
	}
	return err
}
