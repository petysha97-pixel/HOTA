package handlers

import (
	"HOTA/internal/models"
	"HOTA/internal/repositories"
	"HOTA/internal/service"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
)

// registrationJSON принимает ровно один JSON-объект.
func registrationJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		http.Error(w, "Неверные данные", 400)
		return false
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Ожидается один JSON-объект", 400)
		return false
	}
	return true
}

// NewUser создаёт аккаунт и стек одной транзакцией и сразу выдаёт JWT для тестового запуска.
func NewUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	// Повтор пароля нужен только при регистрации: в модель БД его не добавляем.
	var request struct {
		models.User
		PasswordConfirm string `json:"passwordConfirm"`
	}
	if !registrationJSON(w, r, &request) {
		return
	}
	defer r.Body.Close()
	// Не создаём аккаунт, если повторный пароль пустой или не совпадает.
	if request.PasswordConfirm == "" || request.PasswordConfirm != request.Password {
		http.Error(w, "Пароли не совпадают", http.StatusBadRequest)
		return
	}
	user := request.User
	user.Email = strings.TrimSpace(user.Email)
	if err := service.ValidateStruct(user); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(models.RegistrationResponseError{StatusGlobal: "Регистрация не успешна", Error: err})
		return
	}
	hash, err := service.Hash_password(user.Password)
	if err != nil {
		http.Error(w, "Ошибка регистрации", 500)
		return
	}
	user.Password = hash
	// Почта не подтверждается, но повторную регистрацию существующего адреса запрещаем.
	user, err = repositories.AppendUser(user)
	if errors.Is(err, repositories.ErrUserConflict) {
		http.Error(w, "Не удалось зарегистрироваться. Проверьте данные или попробуйте войти", 409)
		return
	}
	if err != nil {
		log.Print("Не удалось создать аккаунт")
		http.Error(w, "Ошибка регистрации", 500)
		return
	}
	token, err := service.CreatJWT(user.ID)
	if err != nil {
		http.Error(w, "Аккаунт создан. Войдите с почтой и паролем", 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(token)
}
