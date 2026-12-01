package chat

import (
	"HOTA/internal/models"
	"database/sql"
	"errors"
)

// В чатах всегда используем актуальный @никнейм; ФИО не загружаем.
func Author(userID int) (models.ChatAuthor, error) {
	a := models.ChatAuthor{UserID: userID, Stack: []models.ChatTechnology{}}
	var nickname string
	err := models.UserDB.QueryRow("SELECT Nickname,Rolle FROM users WHERE id=?", userID).Scan(&nickname, &a.Role)
	if errors.Is(err, sql.ErrNoRows) || userID == 0 {
		a.UserID = 0
		a.DisplayName = "Удалённый пользователь"
		a.Deleted = true
		return a, nil
	}
	if err != nil {
		return a, err
	}
	a.DisplayName = "@" + nickname
	rows, err := models.UserDB.Query(`SELECT s.id,s.name FROM user_stacks us JOIN stacks s ON s.id=us.stack_id WHERE us.user_id=? ORDER BY s.id`, userID)
	if err != nil {
		return a, err
	}
	defer rows.Close()
	for rows.Next() {
		var tech models.ChatTechnology
		if err := rows.Scan(&tech.ID, &tech.Name); err != nil {
			return a, err
		}
		a.Stack = append(a.Stack, tech)
	}
	return a, rows.Err()
}

// Один автор читается из БД один раз на страницу, даже если написал много сообщений.
func addAuthors(messages []models.ChatMessage) error {
	cache := make(map[int]models.ChatAuthor)
	for i := range messages {
		id := messages[i].UserID
		a, ok := cache[id]
		if !ok {
			var err error
			a, err = Author(id)
			if err != nil {
				return err
			}
			cache[id] = a
		}
		messages[i].Author = a
		messages[i].UserID = a.UserID
	}
	return nil
}
