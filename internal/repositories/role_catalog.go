package repositories

import (
	"database/sql"
	"fmt"
)

// EnsureRoleCatalog добавляет роль системного программирования в существующую базу.
// Старые ID и назначения сохраняются; повторный запуск не создаёт дубликат.
func EnsureRoleCatalog(db *sql.DB) error {
	const name = "Systems Programming"
	_, err := db.Exec("INSERT INTO roles(name) SELECT ? WHERE NOT EXISTS (SELECT 1 FROM roles WHERE name = ? COLLATE NOCASE)", name, name)
	if err != nil {
		return fmt.Errorf("добавление роли системного программирования: %w", err)
	}
	return nil
}
