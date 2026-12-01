package repositories

import (
	"database/sql"
	"fmt"
)

// Добавляем поле ссылки при запуске сервера, сохраняя существующие проекты.
func EnsureProjectRepo(db *sql.DB) error {
	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('projects') WHERE name='repo'").Scan(&count); err != nil {
		return fmt.Errorf("проверка поля репозитория: %w", err)
	}
	if count > 0 {
		return nil
	}
	if _, err := db.Exec("ALTER TABLE projects ADD COLUMN repo TEXT NOT NULL DEFAULT ''"); err != nil {
		return fmt.Errorf("добавление поля репозитория: %w", err)
	}
	return nil
}
