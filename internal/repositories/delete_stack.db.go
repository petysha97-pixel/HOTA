package repositories

import (
	"HOTA/internal/models"
	"fmt"
)

// Проверяем остаток и удаляем технологию одним запросом, включая параллельные удаления.
func DeleteStackUser(userID, stackID int) error {
	result, err := models.UserDB.Exec(`DELETE FROM user_stacks WHERE user_id=? AND stack_id=?
  AND (SELECT COUNT(*) FROM user_stacks WHERE user_id=?)>1`, userID, stackID, userID)
	if err != nil {
		return fmt.Errorf("удаление технологии: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("проверка удаления технологии: %w", err)
	}
	if count == 1 {
		return nil
	}
	// Отличаем последнюю технологию от отсутствующей после отказа в удалении.
	var exists bool
	if err := models.UserDB.QueryRow("SELECT EXISTS(SELECT 1 FROM user_stacks WHERE user_id=? AND stack_id=?)", userID, stackID).Scan(&exists); err != nil {
		return fmt.Errorf("проверка технологии: %w", err)
	}
	if !exists {
		return ErrStackNotFound
	}
	return ErrStackLast
}
