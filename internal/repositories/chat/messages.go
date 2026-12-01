package chat

import (
	"HOTA/internal/models"
	"database/sql"
	"errors"
	"fmt"
)

var ErrForbidden = errors.New("нет доступа к этому чату")
var ErrNotFound = errors.New("собеседник не найден")
var ErrReadOnly = errors.New("проект завершён, чат доступен только для чтения")
var ErrRateLimit = errors.New("не больше 30 новых сообщений в минуту")
var ErrConflict = errors.New("clientID уже использован для другого сообщения")
var ErrCursor = errors.New("указанное сообщение не принадлежит этому чату")

// p — проект во внешнем SQL. Два параметра — ID пользователя.
// Чат доступен владельцу, выбранному кандидату review/pending и участникам close/done с approved.
// Обычная очередь и одно принятое приглашение доступа не дают.
const TeamSQL = `(p.owner_id=? OR EXISTS (
 SELECT 1 FROM slots s JOIN applicationsSlot a ON a.slot_id=s.id AND a.user_id=s.user_id
 WHERE s.project_id=p.id AND s.user_id=? AND (
  (s.status='review' AND a.status='pending')
  OR (s.status IN ('close','done') AND a.status='approved')
 )
))`
const sendLimitSQL = `(SELECT COUNT(*) FROM chat_messages WHERE sender_id=? AND created_at>=strftime('%Y-%m-%dT%H:%M:%fZ','now','-1 minute'))<30`

type HistoryQuery struct {
	After, Before int64
	Limit         int
}
type scanner interface{ Scan(...any) error }

func scanMessage(row scanner) (models.ChatMessage, error) {
	var m models.ChatMessage
	err := row.Scan(&m.ID, &m.UserID, &m.Text, &m.ClientID, &m.CreatedAt)
	return m, err
}

// История ограничена страницей. Новые сообщения читаем вперёд, старую историю — назад.
func history(where string, args []any, kind string, chatID int, q HistoryQuery, readOnly bool) (models.ChatPage, error) {
	page := models.ChatPage{Messages: []models.ChatMessage{}, ReadOnly: readOnly}
	if q.Limit < 1 || q.Limit > 100 || q.After < 0 || q.Before < 0 || (q.After > 0 && q.Before > 0) {
		return page, ErrCursor
	}
	order := "DESC"
	if q.After > 0 {
		where += " AND m.id>?"
		args = append(args, q.After)
		order = "ASC"
	}
	if q.Before > 0 {
		where += " AND m.id<?"
		args = append(args, q.Before)
	}
	args = append(args, q.Limit+1)
	rows, err := models.UserDB.Query("SELECT m.id,COALESCE(m.sender_id,0),m.text,m.client_id,m.created_at FROM chat_messages m WHERE "+where+" ORDER BY m.id "+order+" LIMIT ?", args...)
	if err != nil {
		return page, err
	}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			rows.Close()
			return page, err
		}
		m.ChatType = kind
		m.ChatID = chatID
		page.Messages = append(page.Messages, m)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return page, err
	}
	if len(page.Messages) > q.Limit {
		page.HasMore = true
		page.Messages = page.Messages[:q.Limit]
	}
	if order == "DESC" {
		for i, j := 0, len(page.Messages)-1; i < j; i, j = i+1, j-1 {
			page.Messages[i], page.Messages[j] = page.Messages[j], page.Messages[i]
		}
	}
	if len(page.Messages) > 0 {
		page.NextBefore = page.Messages[0].ID
		page.NextAfter = page.Messages[len(page.Messages)-1].ID
	}
	return page, addAuthors(page.Messages)
}

// Повтор с тем же clientID возвращает прежнюю запись вместо второго сообщения.
func previous(tx *sql.Tx, userID int, clientID, kind string, scope int, text string) (models.ChatMessage, bool, error) {
	var threadID, projectID sql.NullInt64
	row := tx.QueryRow("SELECT id,COALESCE(sender_id,0),text,client_id,created_at,thread_id,project_id FROM chat_messages WHERE sender_id=? AND client_id=?", userID, clientID)
	var m models.ChatMessage
	err := row.Scan(&m.ID, &m.UserID, &m.Text, &m.ClientID, &m.CreatedAt, &threadID, &projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return m, false, nil
	}
	if err != nil {
		return m, false, err
	}
	same := (kind == "direct" && threadID.Valid && threadID.Int64 == int64(scope)) || (kind == "project" && projectID.Valid && projectID.Int64 == int64(scope))
	if !same || m.Text != text {
		return m, false, ErrConflict
	}
	m.ChatType = kind
	return m, true, nil
}
func finishSend(tx *sql.Tx, m models.ChatMessage, kind string, chatID int, duplicate bool) (models.ChatMessage, bool, error) {
	if err := tx.Commit(); err != nil {
		return m, false, fmt.Errorf("сохранение сообщения: %w", err)
	}
	m.ChatType = kind
	m.ChatID = chatID
	author, err := Author(m.UserID)
	m.Author = author
	return m, duplicate, err
}
