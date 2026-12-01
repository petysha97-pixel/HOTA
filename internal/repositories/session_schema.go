package repositories

import (
	"database/sql"
	"fmt"
)

// Добавляем версию сессий при запуске сервера. Повторный запуск данные не меняет.
func EnsureTokenVersion(db *sql.DB) error {
	rows, err := db.Query("PRAGMA table_info(users)")
	if err != nil {
		return fmt.Errorf("проверка таблицы пользователей: %w", err)
	}
	found := false
	for rows.Next() {
		var cid, notNull, pk int
		var name, kind string
		var defaultValue any
		if err := rows.Scan(&cid, &name, &kind, &notNull, &defaultValue, &pk); err != nil {
			rows.Close()
			return err
		}
		if name == "token_version" {
			found = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if found {
		return nil
	}
	// Новый столбец сохраняет всех пользователей и их пароли.
	_, err = db.Exec("ALTER TABLE users ADD COLUMN token_version INTEGER NOT NULL DEFAULT 1 CHECK(token_version >= 1)")
	if err != nil {
		return fmt.Errorf("добавление версии сессий: %w", err)
	}
	return nil
}
