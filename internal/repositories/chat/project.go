package chat

import (
	"HOTA/internal/models"
	"database/sql"
	"errors"
)

// Чат доступен владельцу, выбранному кандидату на знакомстве и утверждённым участникам.
// Принятое приглашение и простая очередь дают меньше прав, чем review.
func ProjectState(projectID, me int) (string, error) {
	var status string
	err := models.UserDB.QueryRow("SELECT p.status FROM projects p WHERE p.id=? AND "+TeamSQL, projectID, me, me).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrForbidden
	}
	return status, err
}

// Читаем историю проекта и возвращаем признак режима только для чтения.
func ProjectHistory(me, projectID int, q HistoryQuery) (models.ChatPage, error) {
	empty := models.ChatPage{Messages: []models.ChatMessage{}}
	status, err := ProjectState(projectID, me)
	if err != nil {
		return empty, err
	}
	// Проверка включена и в SELECT сообщений, а не только в предварительный запрос.
	return history("m.project_id=? AND EXISTS(SELECT 1 FROM projects p WHERE p.id=? AND "+TeamSQL+")", []any{projectID, projectID, me, me}, "project", projectID, q, status == "finished")
}

// Сохраняем новое сообщение или возвращаем прежнее по повторному clientID.
func SendProject(me, projectID int, text, clientID string) (models.ChatMessage, bool, error) {
	var empty models.ChatMessage
	tx, err := models.UserDB.Begin()
	if err != nil {
		return empty, false, err
	}
	defer tx.Rollback()
	// Первой операцией выполняем условный INSERT: права, статус и квота проверяются под блокировкой записи.
	row := tx.QueryRow(`INSERT INTO chat_messages(project_id,sender_id,text,client_id)
  SELECT p.id,?,?,? FROM projects p WHERE p.id=? AND `+TeamSQL+` AND p.status!='finished' AND `+sendLimitSQL+`
  ON CONFLICT(sender_id,client_id) DO NOTHING
  RETURNING id,COALESCE(sender_id,0),text,client_id,created_at`, me, text, clientID, projectID, me, me, me)
	m, err := scanMessage(row)
	if err == nil {
		return finishSend(tx, m, "project", projectID, false)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return empty, false, err
	}
	// Даже повторный clientID не должен открыть старое сообщение после потери доступа.
	var status string
	err = tx.QueryRow("SELECT p.status FROM projects p WHERE p.id=? AND "+TeamSQL, projectID, me, me).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, false, ErrForbidden
	}
	if err != nil {
		return empty, false, err
	}
	old, exists, err := previous(tx, me, clientID, "project", projectID, text)
	if err != nil {
		return empty, false, err
	}
	if exists {
		return finishSend(tx, old, "project", projectID, true)
	}
	if status == "finished" {
		return empty, false, ErrReadOnly
	}
	return empty, false, ErrRateLimit
}

// Собираем доступные проектные чаты с последними сообщениями и непрочитанными.
func ListProjects(me, limit, offset int) ([]models.ProjectChat, bool, error) {
	out := []models.ProjectChat{}
	rows, err := models.UserDB.Query(`SELECT p.id,p.name,p.status='finished',
  COALESCE((SELECT text FROM chat_messages WHERE project_id=p.id ORDER BY id DESC LIMIT 1),''),
  COALESCE((SELECT created_at FROM chat_messages WHERE project_id=p.id ORDER BY id DESC LIMIT 1),''),
  COALESCE((SELECT MAX(id) FROM chat_messages WHERE project_id=p.id),0),
  (SELECT COUNT(*) FROM chat_messages m WHERE m.project_id=p.id AND COALESCE(m.sender_id,0)!=?
   AND m.id>COALESCE((SELECT last_id FROM chat_read_marks WHERE project_id=p.id AND user_id=?),0))
  FROM projects p WHERE `+TeamSQL+` ORDER BY 6 DESC,p.id DESC LIMIT ? OFFSET ?`, me, me, me, me, limit+1, offset)
	if err != nil {
		return out, false, err
	}
	defer rows.Close()
	for rows.Next() {
		var c models.ProjectChat
		if err := rows.Scan(&c.ProjectID, &c.ProjectName, &c.ReadOnly, &c.Last, &c.LastAt, &c.LastID, &c.Unread); err != nil {
			return out, false, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return out, false, err
	}
	more := len(out) > limit
	if more {
		out = out[:limit]
	}
	return out, more, nil
}
