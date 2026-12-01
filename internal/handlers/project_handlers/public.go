package project

import (
	"HOTA/internal/models"
	repo "HOTA/internal/repositories/project"
	"HOTA/internal/service"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Публичные ответы не зависят от JWT: всегда только согласованный гостевой DTO.
func publicHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
}
func PublicProjects(w http.ResponseWriter, r *http.Request) {
	publicHeaders(w)
	q := r.URL.Query()
	for _, name := range []string{"filter", "status", "query"} {
		if len(q[name]) > 1 {
			http.Error(w, "Параметры фильтра указываются один раз", 400)
			return
		}
	}
	filter := models.ProjectFilter{Filter: q.Get("filter"), Status: q.Get("status"), Query: strings.TrimSpace(q.Get("query"))}
	if filter.Filter != "" && filter.Filter != "all" {
		http.Error(w, "Гостевой filter: all. Персональные фильтры доступны в /projects после входа", 400)
		return
	}
	if filter.Status != "" && filter.Status != "draft" && filter.Status != "working" && filter.Status != "finished" {
		http.Error(w, "status: draft, working или finished", 400)
		return
	}
	if !utf8.ValidString(filter.Query) || utf8.RuneCountInString(filter.Query) > 50 {
		http.Error(w, "Текст поиска должен быть в UTF-8 и не больше 50 символов", 400)
		return
	}
	page, err := service.ParseSearchPage(r)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	filter.SearchPage = page
	projects, err := repo.PublicProjects(r.Context(), filter, 0)
	if err != nil {
		http.Error(w, "Ошибка получения проектов", 500)
		return
	}
	more := len(projects) > page.Limit
	if more {
		projects = projects[:page.Limit]
	}
	service.SearchPageHeaders(w, page, more)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(projects)
}
func publicProjectID(w http.ResponseWriter, r *http.Request) (int, bool) {
	publicHeaders(w)
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		http.Error(w, "Проект не найден", 404)
		return 0, false
	}
	return id, true
}

// Приватный, удалённый и несуществующий проект выглядят для гостя одинаково.
func PublicProject(w http.ResponseWriter, r *http.Request) {
	id, ok := publicProjectID(w, r)
	if !ok {
		return
	}
	projects, err := repo.PublicProjects(r.Context(), models.ProjectFilter{}, id)
	if err != nil {
		http.Error(w, "Ошибка получения проекта", 500)
		return
	}
	if len(projects) == 0 {
		http.Error(w, "Проект не найден", 404)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(projects[0])
}

// Не используем FileServer и общую папку: каждое чтение сверяется с публичностью.
func PublicProjectImage(w http.ResponseWriter, r *http.Request) {
	id, ok := publicProjectID(w, r)
	if !ok {
		return
	}
	imageID, err := strconv.ParseInt(r.PathValue("imageID"), 10, 64)
	if err != nil || imageID <= 0 {
		http.Error(w, "Изображение не найдено", 404)
		return
	}
	data, err := repo.PublicProjectImage(r.Context(), id, imageID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Изображение не найдено", 404)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка загрузки изображения", 500)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Content-Disposition", "inline; filename=project.jpg")
	w.Write(data)
}
