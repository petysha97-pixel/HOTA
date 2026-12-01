package project

import (
	"HOTA/internal/models"
	"database/sql"
	"errors"
	"fmt"
)

// Квоты проверяются самим INSERT, поэтому параллельные запросы не могут их обойти.
const MaxActiveProjects = 20
const MaxOwnedProjects = 100

var ErrProjectQuota = errors.New("лимит: 20 незавершённых проектов и 100 проектов всего")

// создание проекта вместе со слотами одной транзакцией: либо всё, либо ничего
func CreateProjectWithSlots(room *models.Project, slots []models.Slot) error {
	tx, err := models.UserDB.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback() // откатится, если не закоммитим

	// id и дату создания ставит БД, забираем их через RETURNING
	query := `INSERT INTO projects (name, description, owner_id, privacy, status)
 SELECT ?,?,?,?,? WHERE
  (SELECT COUNT(*) FROM projects WHERE owner_id=? AND status!='finished')<? AND
  (SELECT COUNT(*) FROM projects WHERE owner_id=?)<?
 RETURNING id,created_at`

	err = tx.QueryRow(query, room.Name, room.Description, room.OwnerID, room.Privacy, room.Status, room.OwnerID, MaxActiveProjects, room.OwnerID, MaxOwnedProjects).Scan(&room.ID, &room.CreatAt)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrProjectQuota
	}
	if err != nil {
		return fmt.Errorf("ошибка создание комнаты %w", err)
	}

	for i := range slots {
		slots[i].ProjectID = room.ID
		if err := createSlot(tx, &slots[i]); err != nil {
			return err
		}
	}

	return tx.Commit()
}
