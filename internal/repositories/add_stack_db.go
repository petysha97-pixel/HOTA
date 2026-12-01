package repositories

import (
	"HOTA/internal/models"
	"errors"
	"fmt"
)

// ошибки стека пользователя, хендлер по ним выбирает ответ
var ErrStackNotFound = errors.New("стек не найден")
var ErrStackAlreadyAdded = errors.New("эта технология уже есть в стеке")
var ErrStackLimit = errors.New("в стеке уже 6 технологий")
var ErrStackLast = errors.New("в стеке должна остаться хотя бы одна технология")

// сколько технологий в стеке у пользователя
func CountUserStacks(userID int) (int, error) {
	var count int
	err := models.UserDB.QueryRow(`SELECT COUNT(*) FROM user_stacks WHERE user_id = ?`, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("ошибка подсчёта стеков пользователя: %w", err)
	}
	return count, nil
}

// добавляем одну технологию в стек пользователя (не больше 6)
// Количество проверяем в момент вставки, чтобы параллельные запросы не превысили лимит.
func AddStackUser(userID, stackID int, description string) error {
	result, err := models.UserDB.Exec(`INSERT INTO user_stacks(user_id,stack_id,description)
  SELECT ?,?,? WHERE EXISTS(SELECT 1 FROM stacks WHERE id=?)
   AND NOT EXISTS(SELECT 1 FROM user_stacks WHERE user_id=? AND stack_id=?)
   AND (SELECT COUNT(*) FROM user_stacks WHERE user_id=?)<6
  ON CONFLICT(user_id,stack_id) DO NOTHING`, userID, stackID, description, stackID, userID, stackID, userID)
	if err != nil {
		return fmt.Errorf("добавление технологии: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("проверка добавления технологии: %w", err)
	}
	if count == 1 {
		return nil
	}
	var exists, already bool
	if err := models.UserDB.QueryRow(`SELECT EXISTS(SELECT 1 FROM stacks WHERE id=?),
  EXISTS(SELECT 1 FROM user_stacks WHERE user_id=? AND stack_id=?)`, stackID, userID, stackID).Scan(&exists, &already); err != nil {
		return fmt.Errorf("проверка технологии: %w", err)
	}
	if !exists {
		return ErrStackNotFound
	}
	if already {
		return ErrStackAlreadyAdded
	}
	return ErrStackLimit
}

// меняем описание опыта у одной технологии пользователя
func UpdateStackInfo(userID, stackID int, description string) error {

	query := `UPDATE user_stacks SET description = ? WHERE user_id = ? AND stack_id = ?`
	result, err := models.UserDB.Exec(query, description, userID, stackID)
	if err != nil {
		return fmt.Errorf("ошибка изменения стека пользователя: %w", err)
	}

	// 0 строк — такой технологии нет в стеке пользователя
	count, _ := result.RowsAffected()
	if count == 0 {
		return ErrStackNotFound
	}

	return nil
}
