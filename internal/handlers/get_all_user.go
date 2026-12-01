package handlers

import (
	"HOTA/internal/models"
	"HOTA/internal/repositories"
	"HOTA/internal/service"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// вкладка «Разработчики»: список и поиск
// GET /users?query=go&rolle=Backend&grade=Middle&stackID=1,5
// все параметры необязательные, без них — все разработчики (кроме меня)
func GetUsers(w http.ResponseWriter, r *http.Request) {

	userID, err := service.ContextUserIDValid(r)
	if err != nil {
		http.Error(w, "Не авторизован", http.StatusUnauthorized)
		return
	}

	// собираем фильтры из адресной строки
	filter := models.UserFilter{
		Query: strings.TrimSpace(r.URL.Query().Get("query")),
		Rolle: r.URL.Query().Get("rolle"),
		Grade: r.URL.Query().Get("grade"),
	}

	// stackID приходит строкой "1,5,7" — переводим в список чисел
	stackText := r.URL.Query().Get("stackID")
	if stackText != "" {
		for _, part := range strings.Split(stackText, ",") {
			id, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil {
				http.Error(w, "stackID — это id технологий через запятую", http.StatusBadRequest)
				return
			}
			filter.StackID = append(filter.StackID, id)
		}
	}

	if err := service.ValidateUserFilter(filter); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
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
	users, err := repositories.GetUsers(filter, userID)
	if err != nil {
		fmt.Printf("Ошибка получения разработчиков %v\n", err)
		http.Error(w, "Ошибка получения разработчиков", http.StatusInternalServerError)
		return
	}

	more := len(users) > page.Limit
	if more {
		users = users[:page.Limit]
	}
	service.SearchPageHeaders(w, page, more)
	usersDTO := []models.UserResponse{}
	for _, user := range users {
		// берём стек вместе с описанием опыта (нужен для карточки разработчика)
		stack, err := repositories.GetStacksByUserID(user.ID)
		if err != nil {
			fmt.Printf("Ошибка получения стека разработчика %v\n", err)
			http.Error(w, "Ошибка получения стека разработчика", http.StatusInternalServerError)
			return
		}

		usersDTO = append(usersDTO, models.UserResponse{
			ID:       user.ID,
			Nickname: user.Nickname,
			Name:     user.Name,
			Rolle:    user.Rolle,
			Grade:    user.Grade,
			About:    user.About,
			Stack:    stack,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(usersDTO)
}
