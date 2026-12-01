package project

import (
	"HOTA/internal/models"
	"HOTA/internal/repositories"
	projectRepo "HOTA/internal/repositories/project"
	"HOTA/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// вкладка «Проекты»: список и поиск
// GET /projects?filter=all&status=draft&query=шлюз
// все параметры необязательные
func SearchProjects(w http.ResponseWriter, r *http.Request) {

	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	// собираем фильтры из адресной строки
	filter := models.ProjectFilter{
		Filter: r.URL.Query().Get("filter"),
		Status: r.URL.Query().Get("status"),
		Query:  strings.TrimSpace(r.URL.Query().Get("query")),
	}
	if filter.Filter == "" {
		filter.Filter = "all" // по умолчанию — «Все»
	}

	// проверяем параметры
	if filter.Filter != "all" && filter.Filter != "mine" && filter.Filter != "role" {
		http.Error(w, "filter: all, mine или role", http.StatusBadRequest)
		return
	}
	if filter.Status != "" && filter.Status != "draft" && filter.Status != "working" && filter.Status != "finished" {
		http.Error(w, "status: draft, working или finished", http.StatusBadRequest)
		return
	}
	if utf8.RuneCountInString(filter.Query) > 50 {
		http.Error(w, "текст поиска не должен быть больше 50 символов", http.StatusBadRequest)
		return
	}

	page, err := service.ParseSearchPage(r)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	filter.SearchPage = page
	if !service.AllowUserAction(w, userID, "search", 60, time.Minute) {
		return
	}

	// Роль нужна только для отбора «Моя роль». Список сортируется по дате создания.
	if filter.Filter == "role" {
		me := repositories.Get_userdb(userID)
		filter.Rolle = me.Rolle
	}

	projects, err := projectRepo.SearchProjects(filter, userID)
	if err != nil {
		fmt.Printf("Ошибка получения проектов %v\n", err)
		http.Error(w, "Ошибка получения проектов", http.StatusInternalServerError)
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
