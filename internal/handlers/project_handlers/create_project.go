package project

import (
	"HOTA/internal/models"
	"HOTA/internal/repositories/project"
	"HOTA/internal/service"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

func CreatProject(w http.ResponseWriter, r *http.Request) {

	//берём их контекса + валидация айдишника
	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	// Не даём обходить квоту частоты созданием запросов с разных адресов.
	if !service.AllowUserAction(w, userID, "project-create", 5, time.Hour) {
		return
	}

	//запрос
	var creat models.DTOProject

	//парсим
	if err := json.NewDecoder(r.Body).Decode(&creat); err != nil {
		http.Error(w, "Неверные данные", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Состояние назначает сервер, остальные поля проверяем общими правилами.
	creat.Status = "draft"
	creat.Name = strings.TrimSpace(creat.Name)
	creat.Description = strings.TrimSpace(creat.Description)
	if err := service.ValidateProlectStruct(creat); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// каждый слот: название, роль из каталога, стек
	for _, slot := range creat.Slots {
		if err := service.ValidateSlotStruct(slot); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}

	//комната
	roomModel := &models.Project{
		Name:        creat.Name,
		Description: creat.Description,
		OwnerID:     userID,
		Privacy:     creat.Privacy,
		Status:      "draft",
	}

	// слоты проекта: новый слот всегда открыт
	creatSlot := make([]models.Slot, 0, len(creat.Slots))
	for _, slot := range creat.Slots {
		creatSlot = append(creatSlot, models.Slot{
			Name:        slot.Name,
			Description: slot.Description,
			Rolle:       slot.Rolle,
			StackID:     slot.StackID,
			Status:      "open",
		})
	}

	// проект и слоты сохраняются одной транзакцией: при ошибке не остаётся ничего
	if err = project.CreateProjectWithSlots(roomModel, creatSlot); err != nil {
		if errors.Is(err, project.ErrProjectQuota) {
			http.Error(w, err.Error(), 409)
			return
		}
		fmt.Printf("Ошибка создания проекта %v\n", err)
		http.Error(w, "Ошибка создания проекта", http.StatusInternalServerError)
		return
	}

	//ответ
	res := models.ProjectSlotOut{
		Project: *roomModel,
		Slots:   creatSlot,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(res)

}
