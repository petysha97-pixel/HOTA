package slot

import (
	"HOTA/internal/models"
	"errors"
	"fmt"
)

var ErrWithdrawConflict = errors.New("можно отозвать только свой отклик из очереди; заявка или слот уже изменились")

// Отзываем свой отклик из очереди и уведомляем владельца проекта.
func WithdrawApplication(slotID, userID int) error {
	// Сохраняем отзыв и уведомление вместе: при ошибке всё откатится.
	tx, err := models.UserDB.Begin()
	if err != nil {
		return fmt.Errorf("начало отзыва отклика: %w", err)
	}
	defer tx.Rollback()
	// На знакомстве или после утверждения нужен отдельный выход со слота.
	result, err := tx.Exec(`
  UPDATE applicationsSlot
  SET status = 'removed', updated_at = CURRENT_TIMESTAMP
  WHERE slot_id = ? AND user_id = ? AND status = 'pending'
    AND EXISTS (
      SELECT 1 FROM slots s
      JOIN projects p ON p.id = s.project_id
      WHERE s.id = applicationsSlot.slot_id
        AND s.status IN ('open', 'review')
        AND (s.user_id IS NULL OR s.user_id != ?)
        AND p.status != 'finished'
        AND p.owner_id != ?
    )
 `, slotID, userID, userID, userID)
	if err != nil {
		return fmt.Errorf("отзыв отклика: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("проверка отзыва отклика: %w", err)
	}
	if count != 1 {
		return ErrWithdrawConflict
	}
	// Сообщаем владельцу, кто покинул очередь на слот.
	_, err = tx.Exec(`
  INSERT INTO notifications(user_id, text, project_id)
  SELECT p.owner_id,
    'Разработчик @' || u.Nickname || ' отозвал отклик на слот «' || s.name || '» в проекте «' || p.name || '».',
    p.id
  FROM slots s
  JOIN projects p ON p.id = s.project_id
  JOIN users u ON u.id = ?
  WHERE s.id = ?
 `, userID, slotID)
	if err != nil {
		return fmt.Errorf("уведомление об отзыве отклика: %w", err)
	}
	return tx.Commit()
}
