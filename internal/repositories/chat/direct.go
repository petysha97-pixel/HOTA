package chat

import (
	"HOTA/internal/models"
	"database/sql"
	"errors"
)

func pair(me, peer int) (int, int) {
	if me < peer {
		return me, peer
	}
	return peer, me
}
func checkPeer(me, peer int) error {
	if me <= 0 || peer <= 0 || me == peer {
		return ErrNotFound
	}
	var exists bool
	if err := models.UserDB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE id=?)", peer).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return ErrNotFound
	}
	return nil
}

// DirectPeer возвращает только краткие публичные данные собеседника, даже до первого сообщения.
// Ни профиль, ни история участия в проектах здесь не загружаются.
func DirectPeer(me, peer int) (models.ChatAuthor, error) {
	if err := checkPeer(me, peer); err != nil {
		return models.ChatAuthor{}, err
	}
	author, err := Author(peer)
	if err != nil {
		return models.ChatAuthor{}, err
	}
	if author.Deleted {
		return models.ChatAuthor{}, ErrNotFound
	}
	return author, nil
}

// Переписку определяет пара пользователей: чужой threadID клиент передать не может.
func DirectHistory(me, peer int, q HistoryQuery) (models.ChatPage, error) {
	empty := models.ChatPage{Messages: []models.ChatMessage{}}
	if err := checkPeer(me, peer); err != nil {
		return empty, err
	}
	first, second := pair(me, peer)
	return history("m.thread_id IN (SELECT id FROM chat_threads WHERE first_user_id=? AND second_user_id=?)", []any{first, second}, "direct", peer, q, false)
}

// Создание переписки и сообщения — одна транзакция. INSERT первым получает блокировку записи SQLite.
func SendDirect(me, peer int, text, clientID string) (models.ChatMessage, bool, error) {
	var empty models.ChatMessage
	if me <= 0 || peer <= 0 || me == peer {
		return empty, false, ErrNotFound
	}
	first, second := pair(me, peer)
	tx, err := models.UserDB.Begin()
	if err != nil {
		return empty, false, err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`INSERT INTO chat_threads(first_user_id,second_user_id)
  SELECT ?,? WHERE EXISTS(SELECT 1 FROM users WHERE id=?) AND EXISTS(SELECT 1 FROM users WHERE id=?)
  ON CONFLICT(first_user_id,second_user_id) DO NOTHING`, first, second, me, peer)
	if err != nil {
		return empty, false, err
	}
	var threadID int
	err = tx.QueryRow("SELECT id FROM chat_threads WHERE first_user_id=? AND second_user_id=?", first, second).Scan(&threadID)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, false, ErrNotFound
	}
	if err != nil {
		return empty, false, err
	}
	old, exists, err := previous(tx, me, clientID, "direct", threadID, text)
	if err != nil {
		return empty, false, err
	}
	if exists {
		return finishSend(tx, old, "direct", peer, true)
	}
	row := tx.QueryRow(`INSERT INTO chat_messages(thread_id,sender_id,text,client_id)
  SELECT ?,?,?,? WHERE `+sendLimitSQL+` RETURNING id,COALESCE(sender_id,0),text,client_id,created_at`, threadID, me, text, clientID, me)
	m, err := scanMessage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return empty, false, ErrRateLimit
	}
	if err != nil {
		return empty, false, err
	}
	return finishSend(tx, m, "direct", peer, false)
}

// Список переписок ограничен страницей, непрочитанные считаем относительно личной отметки.
func ListDirect(me, limit, offset int) ([]models.DirectChat, bool, error) {
	out := []models.DirectChat{}
	rows, err := models.UserDB.Query(`SELECT CASE WHEN t.first_user_id=? THEN t.second_user_id ELSE t.first_user_id END,
  COALESCE((SELECT text FROM chat_messages WHERE thread_id=t.id ORDER BY id DESC LIMIT 1),''),
  COALESCE((SELECT created_at FROM chat_messages WHERE thread_id=t.id ORDER BY id DESC LIMIT 1),''),
  COALESCE((SELECT MAX(id) FROM chat_messages WHERE thread_id=t.id),0),
  (SELECT COUNT(*) FROM chat_messages m WHERE m.thread_id=t.id AND COALESCE(m.sender_id,0)!=?
   AND m.id>COALESCE((SELECT last_id FROM chat_read_marks WHERE thread_id=t.id AND user_id=?),0))
  FROM chat_threads t WHERE t.first_user_id=? OR t.second_user_id=?
  ORDER BY 4 DESC,t.id DESC LIMIT ? OFFSET ?`, me, me, me, me, me, limit+1, offset)
	if err != nil {
		return out, false, err
	}
	for rows.Next() {
		var c models.DirectChat
		if err := rows.Scan(&c.UserID, &c.Last, &c.LastAt, &c.LastID, &c.Unread); err != nil {
			rows.Close()
			return out, false, err
		}
		out = append(out, c)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return out, false, err
	}
	more := len(out) > limit
	if more {
		out = out[:limit]
	}
	for i := range out {
		out[i].Peer, err = Author(out[i].UserID)
		if err != nil {
			return out, false, err
		}
	}
	return out, more, nil
}
