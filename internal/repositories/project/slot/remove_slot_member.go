package slot

import (
	"HOTA/internal/models"
	"database/sql"
	"errors"
	"fmt"
)

var ErrRemoveMemberConflict = errors.New("нет выбранного кандидата либо слот уже изменился")

// Снимаем выбранного кандидата, освобождаем слот и уведомляем его одной транзакцией.
func RemoveSlotCandidate(slotID, ownerID int) error {
	tx, err := models.UserDB.Begin()
	if err != nil {
		return fmt.Errorf("начало снятия кандидата: %w", err)
	}
	defer tx.Rollback()
	var applicantID int
	// На знакомстве заявка pending. Другие ожидающие заявки не меняем.
	err = tx.QueryRow(`UPDATE applicationsSlot SET status='removed',updated_at=CURRENT_TIMESTAMP
  WHERE slot_id=? AND status IN ('pending','approved') AND EXISTS (
   SELECT 1 FROM slots s JOIN projects p ON p.id=s.project_id
   WHERE s.id=applicationsSlot.slot_id AND s.user_id=applicationsSlot.user_id
    AND s.status IN ('open','review') AND p.owner_id=? AND p.status!='finished'
  ) RETURNING user_id`, slotID, ownerID).Scan(&applicantID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrRemoveMemberConflict
	}
	if err != nil {
		return fmt.Errorf("снятие заявки: %w", err)
	}
	result, err := tx.Exec("UPDATE slots SET user_id=NULL,status='open' WHERE id=? AND user_id=? AND status IN ('open','review')", slotID, applicantID)
	if err != nil {
		return fmt.Errorf("освобождение слота: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return ErrRemoveMemberConflict
	}
	_, err = tx.Exec(`INSERT INTO notifications(user_id,text,project_id)
  SELECT ?,'Вы сняты со слота «'||s.name||'» в проекте «'||p.name||'».',p.id
  FROM slots s JOIN projects p ON p.id=s.project_id WHERE s.id=?`, applicantID, slotID)
	if err != nil {
		return fmt.Errorf("уведомление о снятии: %w", err)
	}
	return tx.Commit()
}
