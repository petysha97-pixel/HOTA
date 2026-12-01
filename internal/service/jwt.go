package service

import (
	"HOTA/internal/models"
	"errors"
	"fmt"
	"github.com/golang-jwt/jwt/v5"
	"os"
	"strconv"
	"time"
)

// Версия связывает токен с текущими сессиями пользователя.
type sessionClaims struct {
	TokenVersion int `json:"token_version"`
	jwt.RegisteredClaims
}

var ErrCredentialsChanged = errors.New("данные входа изменились, войдите заново")

// Создаём токен после регистрации или для уже проверенного пользователя.
func CreatJWT(id int) (*models.AuotOut, error) { return createJWT(id, "") }

// При входе выдаём токен только для того хеша, который проверили по паролю.
func CreatJWTForPassword(id int, checkedHash string) (*models.AuotOut, error) {
	return createJWT(id, checkedHash)
}
func createJWT(id int, checkedHash string) (*models.AuotOut, error) {
	secret := os.Getenv("SECRET_JWT")
	if secret == "" {
		return nil, fmt.Errorf("SECRET_JWT не задан")
	}
	var version int
	var currentHash string
	err := models.UserDB.QueryRow("SELECT token_version, Password FROM users WHERE id = ?", id).Scan(&version, &currentHash)
	if err != nil {
		return nil, fmt.Errorf("получение версии сессий: %w", err)
	}
	if checkedHash != "" && checkedHash != currentHash {
		return nil, ErrCredentialsChanged
	}
	claims := &sessionClaims{TokenVersion: version, RegisteredClaims: jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()), Issuer: "balance", Subject: strconv.Itoa(id),
	}}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, fmt.Errorf("создание токена: %w", err)
	}
	return &models.AuotOut{Token: signed}, nil
}

// Проверяем подпись, срок, издателя и актуальную версию сессий в БД.
func ValidateToken(tokenString string) (string, error) {
	secret := os.Getenv("SECRET_JWT")
	if secret == "" {
		return "", fmt.Errorf("SECRET_JWT не задан")
	}
	claims := &sessionClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) { return []byte(secret), nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuer("balance"))
	if err != nil || !token.Valid {
		return "", fmt.Errorf("токен невалиден: %w", err)
	}
	id, err := strconv.Atoi(claims.Subject)
	if err != nil || id <= 0 || claims.TokenVersion < 1 {
		return "", errors.New("неверные данные сессии")
	}
	var version int
	if err := models.UserDB.QueryRow("SELECT token_version FROM users WHERE id = ?", id).Scan(&version); err != nil {
		return "", fmt.Errorf("проверка сессии: %w", err)
	}
	if claims.TokenVersion != version {
		return "", errors.New("сессия завершена, войдите заново")
	}
	return claims.Subject, nil
}
