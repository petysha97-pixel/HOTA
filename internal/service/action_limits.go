package service

import (
	"net/http"
	"strconv"
	"time"
)

var userActions = newRequestLimiter()

// AllowUserAction ограничивает действия пользователя независимо от его IP и числа устройств.
func AllowUserAction(w http.ResponseWriter, userID int, action string, limit int, window time.Duration) bool {
	ok, retry := userActions.allow(action+":"+strconv.Itoa(userID), limit, window)
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retry))
		http.Error(w, "Слишком много запросов. Попробуйте позже", 429)
	}
	return ok
}
