package repositories

import (
	"database/sql"
	_ "embed"
	"fmt"
)

//go:embed schema/clean.sql
var cleanSchema string

// CreateCleanSchema создаёт базовую схему и справочники. Существующую базу не изменяет.
func CreateCleanSchema(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var count int
	if err = tx.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'").Scan(&count); err != nil {
		return err
	}
	if count != 0 {
		return fmt.Errorf("инициализация разрешена только для пустой базы")
	}
	if _, err = tx.Exec(cleanSchema); err != nil {
		return fmt.Errorf("создание схемы: %w", err)
	}
	return tx.Commit()
}

// ValidateBaseSchema предотвращает запуск с пустой SQLite или случайно выбранным файлом.
func ValidateBaseSchema(db *sql.DB) error {
	for _, name := range []string{"roles", "stacks", "users", "user_stacks", "projects", "slots", "slot_stacks", "applicationsSlot", "invites", "notifications"} {
		var present bool
		if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name=?)", name).Scan(&present); err != nil {
			return err
		}
		if !present {
			return fmt.Errorf("нет таблицы %s; для новой базы запустите --init-db", name)
		}
	}
	return nil
}
