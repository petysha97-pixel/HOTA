package service

import (
	"errors"
	"fmt"
	"github.com/joho/godotenv"
	"os"
	"path/filepath"
	"strings"
)

// LoadEnvironment использует окружение systemd; явный NOTA_ENV_FILE нужен для ручного запуска.
// Старый ../.env сохраняем только как необязательный вариант локальной разработки.
func LoadEnvironment() error {
	filename := strings.TrimSpace(os.Getenv("NOTA_ENV_FILE"))
	if filename != "" {
		if err := godotenv.Load(filename); err != nil {
			return fmt.Errorf("не удалось загрузить NOTA_ENV_FILE")
		}
		return nil
	}
	if os.Getenv("APP_ENV") == "production" {
		return nil
	}
	if err := godotenv.Load("../.env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("не удалось загрузить ../.env")
	}
	return nil
}

// SQLitePath делает путь к данным независимым от рабочей папки production-сервиса.
func SQLitePath() (string, error) {
	filename := strings.TrimSpace(os.Getenv("SQLITE_PATH"))
	if filename == "" {
		filename = "../db.db"
	}
	if os.Getenv("APP_ENV") == "production" && !filepath.IsAbs(filename) {
		return "", fmt.Errorf("production: SQLITE_PATH должен быть абсолютным")
	}
	return filepath.Abs(filename)
}
