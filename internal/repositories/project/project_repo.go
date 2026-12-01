package project

import (
	"HOTA/internal/models"
	"errors"
	"fmt"
)

var ErrProjectRepoConflict = errors.New("проект изменился или завершён: ссылку сохранить нельзя")

// Менять ссылку может только владелец незавершённого проекта.
func UpdateProjectRepo(projectID, ownerID int, repo string) error {
	result, err := models.UserDB.Exec(`UPDATE projects SET repo=? WHERE id=? AND owner_id=? AND status!='finished'`, repo, projectID, ownerID)
	if err != nil {
		return fmt.Errorf("сохранение репозитория: %w", err)
	}
	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("проверка сохранения репозитория: %w", err)
	}
	if count != 1 {
		return ErrProjectRepoConflict
	}
	return nil
}
