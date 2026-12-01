package project

import (
	"HOTA/internal/models"
	"fmt"
)

// Участник — выбранный кандидат или приглашённый разработчик с активной заявкой.
// Два параметра SQL — ID текущего пользователя. Внешняя таблица — projects.
const ProjectParticipantSQL = `EXISTS (
 SELECT 1 FROM slots access_slot
 WHERE access_slot.project_id = projects.id AND (
  (access_slot.user_id = ? AND access_slot.status IN ('review', 'close', 'done'))
  OR EXISTS (
   SELECT 1 FROM applicationsSlot access_app
   JOIN invites access_invite ON access_invite.slot_id = access_app.slot_id
    AND access_invite.user_id = access_app.user_id
   WHERE access_app.slot_id = access_slot.id AND access_app.user_id = ?
    AND access_app.status = 'pending' AND access_invite.status = 'accepted'
    AND access_slot.status IN ('open', 'review')
  )
 )
)`

// Проверяем доступ заново: старое принятое приглашение само по себе прав не даёт.
func CanViewProject(projectID, userID int) (bool, error) {
	var allowed bool
	err := models.UserDB.QueryRow(`SELECT EXISTS (
  SELECT 1 FROM projects WHERE id = ? AND
   (privacy = 'public' OR owner_id = ? OR `+ProjectParticipantSQL+`)
 )`, projectID, userID, userID, userID).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("проверка доступа к проекту: %w", err)
	}
	return allowed, nil
}
