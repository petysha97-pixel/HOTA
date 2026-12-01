package project

import (
	projectRepo "HOTA/internal/repositories/project"
	"HOTA/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// страница проекта: проект, ник автора и слоты со стеком
// GET /project/{id}
// Приватный проект видят создатель, участники и приглашённые кандидаты в очереди.
func GetProject(w http.ResponseWriter, r *http.Request) {

	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	// вытаскиваем ID из пути /project/123
	projectID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Неверный ID проекта", http.StatusBadRequest)
		return
	}

	project, err := projectRepo.GetProjectCard(projectID, userID)
	if err != nil {
		fmt.Printf("Ошибка получения проекта %v\n", err)
		http.Error(w, "Проект не найден", http.StatusNotFound)
		return
	}

	// После принятия приглашения очередь тоже даёт доступ к приватному проекту.
	allowed, err := projectRepo.CanViewProject(projectID, userID)
	if err != nil {
		fmt.Printf("Ошибка проверки доступа к проекту: %v\n", err)
		http.Error(w, "Ошибка проверки доступа", http.StatusInternalServerError)
		return
	}
	if !allowed {
		http.Error(w, "Доступ запрещён", http.StatusForbidden)
		return
	}

	// Ссылка зависит от пользователя: запрещаем хранить ответ в общем кеше.
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(project)
}
