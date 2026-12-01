package chat

import (
	"HOTA/internal/models"
)

// Прочтение — отдельное действие: загрузка истории не сбрасывает непрочитанные.
func ReadDirect(me, peer int, lastID int64) error {
	if err := checkPeer(me, peer); err != nil {
		return err
	}
	first, second := pair(me, peer)
	result, err := models.UserDB.Exec(`INSERT INTO chat_read_marks(thread_id,user_id,last_id)
  SELECT t.id,?,? FROM chat_threads t WHERE first_user_id=? AND second_user_id=?
   AND (?=0 OR EXISTS(SELECT 1 FROM chat_messages WHERE id=? AND thread_id=t.id))
  ON CONFLICT(thread_id,user_id) DO UPDATE SET last_id=MAX(chat_read_marks.last_id,excluded.last_id)`, me, lastID, first, second, lastID, lastID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		if lastID == 0 {
			return nil
		}
		return ErrCursor
	}
	return nil
}

// Продвигаем отметку проекта только при действующем участии и корректном ID сообщения.
func ReadProject(me, projectID int, lastID int64) error {
	if _, err := ProjectState(projectID, me); err != nil {
		return err
	}
	result, err := models.UserDB.Exec(`INSERT INTO chat_read_marks(project_id,user_id,last_id)
  SELECT p.id,?,? FROM projects p WHERE p.id=? AND `+TeamSQL+`
   AND (?=0 OR EXISTS(SELECT 1 FROM chat_messages WHERE id=? AND project_id=p.id))
  ON CONFLICT(project_id,user_id) DO UPDATE SET last_id=MAX(chat_read_marks.last_id,excluded.last_id)`, me, lastID, projectID, me, me, lastID, lastID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrCursor
	}
	return nil
}

// Считаем непрочитанные личные и доступные проектные сообщения.
func Unread(me int) (models.ChatUnread, error) {
	var out models.ChatUnread
	err := models.UserDB.QueryRow(`SELECT COUNT(*) FROM chat_messages m JOIN chat_threads t ON t.id=m.thread_id
  LEFT JOIN chat_read_marks r ON r.thread_id=t.id AND r.user_id=?
  WHERE (t.first_user_id=? OR t.second_user_id=?) AND COALESCE(m.sender_id,0)!=? AND m.id>COALESCE(r.last_id,0)`, me, me, me, me).Scan(&out.Direct)
	if err != nil {
		return out, err
	}
	err = models.UserDB.QueryRow(`SELECT COUNT(*) FROM chat_messages m JOIN projects p ON p.id=m.project_id
  LEFT JOIN chat_read_marks r ON r.project_id=p.id AND r.user_id=?
  WHERE `+TeamSQL+` AND COALESCE(m.sender_id,0)!=? AND m.id>COALESCE(r.last_id,0)`, me, me, me, me).Scan(&out.Project)
	out.Total = out.Direct + out.Project
	return out, err
}
