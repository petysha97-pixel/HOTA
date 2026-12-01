package project

import (
	repo "HOTA/internal/repositories/project"
	"HOTA/internal/service"
	"HOTA/internal/textguard"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// На каждом запросе проверяем текущий доступ, даже если карточка уже была загружена.
func activityIdentity(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	user, id, ok := imageIdentity(w, r)
	if !ok {
		return 0, 0, false
	}
	allowed, err := repo.CanViewProject(id, user)
	if err != nil {
		http.Error(w, "Ошибка проверки доступа", 500)
		return 0, 0, false
	}
	if !allowed {
		http.Error(w, "Проект не найден", 404)
		return 0, 0, false
	}
	return user, id, true
}
func activityJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
func activityError(w http.ResponseWriter, err error) {
	if errors.Is(err, repo.ErrActivityAccess) {
		http.Error(w, "Проект или комментарий недоступен", 404)
	} else {
		http.Error(w, "Не удалось обновить обсуждение", 500)
	}
}

// В карточке доступны счётчики; сам список комментариев загружаем только при открытии.
func ListProjectComments(w http.ResponseWriter, r *http.Request) {
	user, id, ok := activityIdentity(w, r)
	if !ok {
		return
	}
	if !service.AllowUserAction(w, user, "project-comments-read", 120, time.Minute) {
		return
	}
	limit := 20
	if value := r.URL.Query().Get("limit"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 || n > 50 {
			http.Error(w, "limit: от 1 до 50", 400)
			return
		}
		limit = n
	}
	var before int64
	if value := r.URL.Query().Get("before"); value != "" {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n <= 0 {
			http.Error(w, "before: положительный ID", 400)
			return
		}
		before = n
	}
	page, err := repo.Comments(id, user, limit, before)
	if err != nil {
		activityError(w, err)
		return
	}
	activityJSON(w, 200, page)
}

// Принимаем обычный текст: HTML-код фронт должен показывать как текст.
func AddProjectComment(w http.ResponseWriter, r *http.Request) {
	user, id, ok := activityIdentity(w, r)
	if !ok {
		return
	}
	if !service.AllowUserAction(w, user, "project-comment-create", 10, time.Minute) {
		return
	}
	var body struct {
		Text string `json:"text"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		http.Error(w, "Передайте text", 400)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Ожидается один JSON-объект", 400)
		return
	}
	body.Text = strings.TrimSpace(strings.ReplaceAll(body.Text, "\r\n", "\n"))
	if body.Text == "" {
		http.Error(w, "Комментарий не может быть пустым", 400)
		return
	}
	if err := textguard.Validate(body.Text, 500, 8); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	commentID, err := repo.AddComment(id, user, body.Text)
	if err != nil {
		activityError(w, err)
		return
	}
	activityJSON(w, 201, struct {
		ID int64 `json:"id"`
	}{commentID})
}

// Удаление разрешено автору комментария и владельцу проекта.
func DeleteProjectComment(w http.ResponseWriter, r *http.Request) {
	user, id, ok := activityIdentity(w, r)
	if !ok {
		return
	}
	if !service.AllowUserAction(w, user, "project-comment-delete", 30, time.Minute) {
		return
	}
	commentID, err := strconv.ParseInt(r.PathValue("commentID"), 10, 64)
	if err != nil || commentID <= 0 {
		http.Error(w, "Неверный ID комментария", 400)
		return
	}
	if err = repo.DeleteComment(id, user, commentID); err != nil {
		activityError(w, err)
		return
	}
	w.WriteHeader(204)
}

// PUT ставит огонёк, DELETE убирает. Сервер никогда не принимает чужой userID из тела.
func SetProjectReaction(w http.ResponseWriter, r *http.Request) {
	user, id, ok := activityIdentity(w, r)
	if !ok {
		return
	}
	if !service.AllowUserAction(w, user, "project-reaction", 60, time.Minute) {
		return
	}
	if err := repo.SetReaction(id, user, r.Method == http.MethodPut); err != nil {
		activityError(w, err)
		return
	}
	stats, err := repo.ActivityStats(id, user)
	if err != nil {
		activityError(w, err)
		return
	}
	activityJSON(w, 200, stats)
}
