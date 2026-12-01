package project

import (
	"HOTA/internal/models"
	"errors"
	"fmt"
)

// обновить статус проекта
func UpdateProjectStatus(roomID int, status string) error {
	query := `UPDATE projects SET status = ? WHERE id = ?`
	_, err := models.UserDB.Exec(query, status, roomID)
	if err != nil {
		return fmt.Errorf("ошибка обновления статуса: %w", err)
	}
	return nil
}

// количество слотов проекта по статусам
type SlotCounts struct {
	Total  int
	Open   int
	Review int
	Close  int
	Done   int
}

// считаем количество слотов в стататусах в проекте
func CountSlotStatus(IDproject int) (SlotCounts, error) {

	query := `SELECT
	COUNT(*) AS total_slots,
	COALESCE(SUM(CASE WHEN status = 'open' THEN 1 ELSE 0 END), 0) AS open_slots,
	COALESCE(SUM(CASE WHEN status = 'review' THEN 1 ELSE 0 END), 0) AS review_slots,
	COALESCE(SUM(CASE WHEN status = 'close' THEN 1 ELSE 0 END), 0) AS close_slots,
	COALESCE(SUM(CASE WHEN status = 'done' THEN 1 ELSE 0 END), 0) AS done_slots
	FROM slots
	WHERE project_id = ?`

	var c SlotCounts
	err := models.UserDB.QueryRow(query, IDproject).Scan(&c.Total, &c.Open, &c.Review, &c.Close, &c.Done)
	if err != nil {
		return SlotCounts{}, fmt.Errorf("ошибка подсчёта слотов: %w", err)
	}

	return c, nil
}

// обновляем статус приватности проекта
func UpdateProjectPrivacy(ProjectID int, privacy string) error {
	query := `UPDATE projects SET privacy = ? WHERE id = ?`
	_, err := models.UserDB.Exec(query, privacy, ProjectID)
	if err != nil {
		return fmt.Errorf("ошибка обновления приватности: %w", err)
	}
	return nil

}

var ErrProjectUpdateConflict = errors.New("проект изменился или завершён")

// Непереданные поля сохраняем в SQL, чтобы параллельные правки не затирали друг друга.
func UpdateProjectInfo(projectID int, name, description *string, ownerID int) error {
	result, err := models.UserDB.Exec(`UPDATE projects SET name=COALESCE(?,name),description=COALESCE(?,description)
  WHERE id=? AND owner_id=? AND status!='finished'`, name, description, projectID, ownerID)
	if err != nil {
		return fmt.Errorf("обновление проекта: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("проверка обновления проекта: %w", err)
	}
	if count != 1 {
		return ErrProjectUpdateConflict
	}
	return nil
}
