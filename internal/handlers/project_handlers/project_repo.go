package project

import (
	projectRepo "HOTA/internal/repositories/project"
	"HOTA/internal/service"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
)

// Владелец сохраняет, заменяет или удаляет ссылку на GitHub.
func UpdateProjectRepo(w http.ResponseWriter, r *http.Request) {
	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}
	projectID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || projectID <= 0 {
		http.Error(w, "Неверный ID проекта", http.StatusBadRequest)
		return
	}
	project, err := projectRepo.GetProjectByID(projectID)
	if err != nil {
		http.Error(w, "Проект не найден", http.StatusNotFound)
		return
	}
	if project.OwnerID != userID {
		http.Error(w, "Только владелец проекта может менять ссылку", http.StatusForbidden)
		return
	}
	if project.Status == "finished" {
		http.Error(w, "Проект завершён, ссылку менять нельзя", http.StatusConflict)
		return
	}
	// Указание поля обязательно: пустая строка удаляет ссылку, отсутствие поля — ошибка.
	var body struct {
		Repo *string `json:"repo"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil || body.Repo == nil {
		http.Error(w, "Передайте поле repo со ссылкой или пустой строкой", http.StatusBadRequest)
		return
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Ожидается один JSON объект", http.StatusBadRequest)
		return
	}
	repo, err := service.ValidateProjectRepo(*body.Repo)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// Права и статус проекта повторно проверяются в самом UPDATE.
	if err := projectRepo.UpdateProjectRepo(projectID, userID, repo); err != nil {
		if errors.Is(err, projectRepo.ErrProjectRepoConflict) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		log.Printf("Ошибка сохранения репозитория: %v", err)
		http.Error(w, "Ошибка сохранения ссылки", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Repo string `json:"repo"`
	}{Repo: repo})
}
