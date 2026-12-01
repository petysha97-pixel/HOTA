package slot

import (
	"HOTA/internal/models"
	slotRepo "HOTA/internal/repositories/project/slot"
	"HOTA/internal/service"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

// Разработчик отзывает только свой отклик из очереди.
func WithdrawApplication(w http.ResponseWriter, r *http.Request) {
	// Берём пользователя из токена
	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}
	slotID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || slotID <= 0 {
		http.Error(w, "Неверный ID слота", http.StatusBadRequest)
		return
	}
	// провер4ка слота на существование и принадлежность к проекту, чтобы не отзывать отклик из чужого слота
	_, err = slotRepo.GetSlotByID(slotID)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Слот не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("Ошибка поиска слота для отзыва: %v", err)
		http.Error(w, "Ошибка проверки слота", http.StatusInternalServerError)
		return
	}
	// Повторно проверяем очередь внутри SQL, чтобы учесть одновременное знакомство.
	err = slotRepo.WithdrawApplication(slotID, userID)
	if errors.Is(err, slotRepo.ErrWithdrawConflict) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("Ошибка отзыва отклика: %v", err)
		http.Error(w, "Ошибка отзыва отклика", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.ApplicationResponse{Message: "Отклик отозван"})
}
