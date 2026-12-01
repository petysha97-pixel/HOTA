package repositories

import (
	"database/sql"
	"fmt"
)

// EnsureStackCatalog добавляет новые технологии, сохраняя существующие ID и связи.
// Повторный запуск не создаёт дубликаты, включая названия с другим регистром.
func EnsureStackCatalog(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("обновление каталога стеков: %w", err)
	}
	defer tx.Rollback()
	for _, name := range []string{"htmx", "Caddy", "SvelteKit"} {
		_, err = tx.Exec("INSERT INTO stacks(name) SELECT ? WHERE NOT EXISTS (SELECT 1 FROM stacks WHERE name = ? COLLATE NOCASE)", name, name)
		if err != nil {
			return fmt.Errorf("добавление стека %s: %w", name, err)
		}
	}
	return tx.Commit()
}
