package slot

import (
	"HOTA/internal/models"
	"errors"
	"fmt"
)

var ErrApprovalConflict = errors.New("слот занят или заявка уже изменилась")

// Утверждаем кандидата и закрываем слот.
// Остальные заявки в очереди отклоняем.
func ApproveSlotApplication(slotID, applicantID, ownerID int) error {
	tx, err := models.UserDB.Begin()
	if err != nil {
		return fmt.Errorf("начало транзакции: %w", err)
	}
	defer tx.Rollback()

	// Утверждаем только текущего кандидата на знакомстве.
	// Повторно проверяем владельца и состояние проекта.
	res, err := tx.Exec(`
	UPDATE slots
	SET user_id = ?,
    status = 'close'
	WHERE id = ?
	  AND status = 'review' AND user_id = ?
	  AND EXISTS (
	      SELECT 1 FROM projects
	      WHERE id = slots.project_id
	        AND owner_id = ?
	        AND status != 'finished'
	  )
`, applicantID, slotID, applicantID, ownerID)
	if err != nil {
		return fmt.Errorf("назначение исполнителя: %w", err)
	}

	changed, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("подсчёт изменённых слотов: %w", err)
	}
	if changed != 1 {
		return ErrApprovalConflict
	}

	// Утверждаем только заявку, которая ещё ждёт решения.
	res, err = tx.Exec(`
		UPDATE applicationsSlot
		SET status = 'approved', updated_at = CURRENT_TIMESTAMP
		WHERE slot_id = ? AND user_id = ? AND status = 'pending'
	`, slotID, applicantID)
	if err != nil {
		return fmt.Errorf("утверждение заявки: %w", err)
	}

	changed, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("подсчёт изменённых заявок: %w", err)
	}
	if changed != 1 {
		return ErrApprovalConflict
	}

	// Уведомляем выбранного кандидата и остальных людей в очереди.
	_, err = tx.Exec(`
  INSERT INTO notifications(user_id, text, project_id)
  SELECT a.user_id,
      CASE WHEN a.user_id = ?
          THEN 'Вы приняты в команду.'
          ELSE 'Ваш отклик отклонён: на слот выбран другой разработчик.'
      END || ' Слот «' || s.name || '», проект «' || p.name || '».',
      p.id
  FROM applicationsSlot a
  JOIN slots s ON s.id = a.slot_id
  JOIN projects p ON p.id = s.project_id
  WHERE a.slot_id = ?
    AND (a.status = 'pending' OR (a.status = 'approved' AND a.user_id = ?))
 `, applicantID, slotID, applicantID)
	if err != nil {
		return fmt.Errorf("уведомление о решении по заявкам: %w", err)
	}

	// Приглашённым без отклика сообщаем, что набор уже закрыт.
	// Кандидатам из очереди выше уже отправлено сообщение об отказе.
	_, err = tx.Exec(`
  INSERT INTO notifications(user_id, text, project_id)
  SELECT DISTINCT i.user_id,
      'Приглашение отменено: набор на слот «' || s.name ||
      '» в проекте «' || p.name || '» закрыт.',
      p.id
  FROM invites i
  JOIN slots s ON s.id = i.slot_id
  JOIN projects p ON p.id = s.project_id
  WHERE i.slot_id = ? AND i.status = 'pending'
    AND NOT EXISTS (
        SELECT 1 FROM applicationsSlot a
        WHERE a.slot_id = i.slot_id AND a.user_id = i.user_id
          AND a.status IN ('pending', 'approved')
    )
 `, slotID)
	if err != nil {
		return fmt.Errorf("уведомление об отмене приглашений: %w", err)
	}

	// Отклоняем оставшиеся заявки, которые ещё ждут решения.
	_, err = tx.Exec(`
		UPDATE applicationsSlot
		SET status = 'rejected', updated_at = CURRENT_TIMESTAMP
		WHERE slot_id = ? AND status = 'pending'
	`, slotID)
	if err != nil {
		return fmt.Errorf("отклонение остальных заявок: %w", err)
	}

	// Закрываем оставшиеся приглашения, чтобы они не ожили при переоткрытии слота.
	_, err = tx.Exec(`UPDATE invites SET status = 'cancelled' WHERE slot_id = ? AND status = 'pending'`, slotID)
	if err != nil {
		return fmt.Errorf("отмена оставшихся приглашений: %w", err)
	}

	return tx.Commit()
}

// Проверяем, есть ли утверждённый разработчик на слоте.
func ApprovedAplecation(slotID int) (bool, error) {
	query := `SELECT COUNT(*) FROM applicationsSlot
	WHERE slot_id = ?
	AND status = 'approved'`

	var count int

	err := models.UserDB.QueryRow(query, slotID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("ошибка проверки утверждённого разработчика на слот: %w", err)
	}

	return count > 0, nil
}

// Отклоняем остальные ожидающие заявки на слот.
func RejectOtherApplications(slotID, excludeAppID int) error {
	query := `UPDATE applicationsSlot SET status = 'rejected', updated_at = CURRENT_TIMESTAMP WHERE slot_id = ? AND id != ? AND status = 'pending'`
	_, err := models.UserDB.Exec(query, slotID, excludeAppID)
	if err != nil {
		return fmt.Errorf("ошибка отклонения заявок: %w", err)
	}
	return nil
}
