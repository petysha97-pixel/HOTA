package handlers

import (
	"HOTA/internal/models"
	"HOTA/internal/service"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Для отсутствующего аккаунта тоже выполняем bcrypt: быстрый отказ не раскрывает существование email.
var missingUserHash = func() string {
	hash, err := service.Hash_password("Missing-Account1!")
	if err != nil {
		panic(err)
	}
	return hash
}()

func Auth(w http.ResponseWriter, r *http.Request) {
	var authDTO models.AuotIn

	//парсим
	if !registrationJSON(w, r, &authDTO) {
		return
	}
	defer r.Body.Close()

	authDTO.Email = strings.TrimSpace(authDTO.Email)
	if authDTO.Email == "" || len(authDTO.Email) > 254 || len(authDTO.Password) > 72 {
		http.Error(w, "Неверная почта или пароль", 401)
		return
	}

	//Получаем текущий email и хеш пароля из БД
	var Email string
	var Hashpass string
	var id int

	query := "SELECT id, Email, Password FROM users WHERE Email = ?"
	if err := models.UserDB.QueryRow(query, authDTO.Email).Scan(&id, &Email, &Hashpass); err != nil {
		_ = service.CheckPassword(missingUserHash, authDTO.Password)
		http.Error(w, "Неверная почта или пароль", http.StatusUnauthorized)
		return
	}

	//сравниванием пароли
	if err := service.CheckPassword(Hashpass, authDTO.Password); err != nil {
		http.Error(w, "Неверная почта или пароль", http.StatusUnauthorized)
		return
	}

	jwtDTO, err := service.CreatJWTForPassword(id, Hashpass)
	if errors.Is(err, service.ErrCredentialsChanged) {
		http.Error(w, "Данные входа изменились, войдите заново", http.StatusUnauthorized)
		return
	}
	if err != nil {
		fmt.Printf("Ошибка создания токена %v\n", err)
		http.Error(w, "Ошибка создания токена", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(jwtDTO)

}
