package slot

import (
	"HOTA/internal/models"
	slotRepo "HOTA/internal/repositories/project/slot"
	"HOTA/internal/service"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
)

// Показываем разработчику его входящие.
func GetInbox(w http.ResponseWriter, r *http.Request) {
	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	// Получаем приглашения и уведомления текущего пользователя.
	response, err := slotRepo.GetInbox(userID)
	if err != nil {
		log.Printf("Ошибка входящих: %v", err)
		http.Error(w, "Ошибка получения входящих", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// Помечаем собственные уведомления прочитанными.
func ReadNotifications(w http.ResponseWriter, r *http.Request) {
	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	var ids []int
	if value := r.PathValue("id"); value != "" {
		// При переходе по плашке читаем только уведомление из адреса.
		id, err := strconv.Atoi(value)
		if err != nil || id <= 0 {
			http.Error(w, "Неверный ID уведомления", http.StatusBadRequest)
			return
		}
		ids = []int{id}
	} else {
		// Можно прочитать одну плашку по ID или все уведомления через пустой объект.
		var body struct {
			IDs []int `json:"ids"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
		decoder.DisallowUnknownFields()
		decodeErr := decoder.Decode(&body)
		if decodeErr != nil && !errors.Is(decodeErr, io.EOF) {
			http.Error(w, "Неверные данные уведомлений", http.StatusBadRequest)
			return
		}
		if decodeErr == nil {
			if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
				http.Error(w, "Ожидается один JSON объект", http.StatusBadRequest)
				return
			}
		}
		if len(body.IDs) > 500 {
			http.Error(w, "Слишком много ID уведомлений", http.StatusBadRequest)
			return
		}
		for _, id := range body.IDs {
			if id <= 0 {
				http.Error(w, "Неверный ID уведомления", http.StatusBadRequest)
				return
			}
		}

		ids = body.IDs
	}
	if err = slotRepo.ReadNotifications(userID, ids); err != nil {
		log.Printf("Ошибка прочтения уведомлений: %v", err)
		http.Error(w, "Ошибка прочтения уведомлений", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.ApplicationResponse{Message: "Уведомления прочитаны"})
}
