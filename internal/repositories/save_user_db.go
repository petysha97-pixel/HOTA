package repositories

import (
	"HOTA/internal/models"
	"database/sql"
	"errors"
	"fmt"
	"modernc.org/sqlite"
)

var ErrUserConflict = errors.New("email или ник уже используются")

// AppendUser добавляет нового пользователя вместе со стеком одной транзакцией и возвращает его же с ID
func AppendUser(user models.User) (models.User, error) {

	tx, err := models.UserDB.Begin()
	if err != nil {
		return models.User{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() // откатится, если не закоммитим

	saved, err := appendUserTx(tx, user)
	if err != nil {
		return models.User{}, err
	}
	if err := tx.Commit(); err != nil {
		return models.User{}, fmt.Errorf("commit: %w", err)
	}
	return saved, nil
}

// appendUserTx сохраняет пользователя и его стек внутри уже открытой транзакции.
func appendUserTx(tx *sql.Tx, user models.User) (models.User, error) {
	userSQL := `
	INSERT INTO users (
		Email,
		Password,
	    Nickname,
		Name,
		Rolle,
		Grade
	   )
	VALUES (?, ?, ?, ?, ?, ?);
	`

	row, err := tx.Exec(
		userSQL,
		user.Email,
		user.Password,
		user.Nickname,
		user.Name,
		user.Rolle,
		user.Grade,
	)
	if err != nil {
		var constraint *sqlite.Error
		if errors.As(err, &constraint) && constraint.Code() == 2067 {
			return models.User{}, ErrUserConflict
		}
		return models.User{}, fmt.Errorf("ошибка сохранения пользователя: %w", err)
	}

	//достаем id пользователя из БД
	id, err := row.LastInsertId()
	if err != nil {
		return models.User{}, fmt.Errorf("ошибка получения id пользователя: %w", err)
	}
	user.ID = int(id)

	//сохраненния связей многие ко многим
	if err := replaceUserStacks(tx, user.ID, user.StackID); err != nil {
		return models.User{}, err
	}

	return user, nil
}
