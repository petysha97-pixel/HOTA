package project

import (
	"HOTA/internal/models"
	"HOTA/internal/textguard"
	"database/sql"
	"errors"
)

var ErrActivityAccess = errors.New("проект или комментарий недоступен")

// Условия доступа совпадают с просмотром проекта; три аргумента — ID пользователя.
const activityVisibility = `(projects.privacy='public' OR projects.owner_id=? OR ` + ProjectParticipantSQL + `)`

func ActivityStats(projectID, userID int) (models.ProjectActivity, error) {
	var s models.ProjectActivity
	err := models.UserDB.QueryRow(`SELECT
 (SELECT count(*) FROM project_comments WHERE project_id=?),
 (SELECT count(*) FROM project_reactions WHERE project_id=?),
 EXISTS(SELECT 1 FROM project_reactions WHERE project_id=? AND user_id=?)`, projectID, projectID, projectID, userID).Scan(&s.Comments, &s.Reactions, &s.Reacted)
	return s, err
}

// Права повторно проверяются внутри INSERT, включая изменение приватности.
func AddComment(projectID, userID int, text string) (int64, error) {
	result, err := models.UserDB.Exec(`INSERT INTO project_comments(project_id,user_id,text)
 SELECT projects.id,?,? FROM projects WHERE projects.id=? AND `+activityVisibility, userID, text, projectID, userID, userID, userID)
	if err != nil {
		return 0, err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return 0, ErrActivityAccess
	}
	return result.LastInsertId()
}

// Каждый пользователь может поставить одну реакцию; повтор PUT безопасен.
func SetReaction(projectID, userID int, on bool) error {
	query := `INSERT INTO project_reactions(project_id,user_id) SELECT projects.id,? FROM projects WHERE projects.id=? AND ` + activityVisibility + ` ON CONFLICT(project_id,user_id) DO NOTHING`
	args := []any{userID, projectID, userID, userID, userID}
	if !on {
		query = `DELETE FROM project_reactions WHERE user_id=? AND project_id=? AND EXISTS(SELECT 1 FROM projects WHERE projects.id=project_reactions.project_id AND ` + activityVisibility + `)`
	}
	_, err := models.UserDB.Exec(query, args...)
	return err
}

// Автор удаляет свой комментарий, владелец проекта — любой комментарий в проекте.
func DeleteComment(projectID, userID int, commentID int64) error {
	result, err := models.UserDB.Exec(`DELETE FROM project_comments WHERE id=? AND project_id=?
 AND EXISTS(SELECT 1 FROM projects WHERE projects.id=project_comments.project_id
 AND (project_comments.user_id=? OR projects.owner_id=?) AND `+activityVisibility+`)`, commentID, projectID, userID, userID, userID, userID, userID)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrActivityAccess
	}
	return nil
}

// Список выдаётся страницами: новые сверху, before — ID последнего загруженного комментария.
func Comments(projectID, userID, limit int, before int64) (models.ProjectCommentsPage, error) {
	page := models.ProjectCommentsPage{Comments: []models.ProjectComment{}}
	rows, err := models.UserDB.Query(`SELECT c.id,c.user_id,COALESCE(u.Nickname,''),c.text,c.created_at,
 (c.user_id=? OR projects.owner_id=?) FROM project_comments c
 JOIN projects ON projects.id=c.project_id LEFT JOIN users u ON u.id=c.user_id
 WHERE c.project_id=? AND (?=0 OR c.id<?) AND `+activityVisibility+` ORDER BY c.id DESC LIMIT ?`, userID, userID, projectID, before, before, userID, userID, userID, limit+1)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		var c models.ProjectComment
		var user sql.NullInt64
		var canDelete sql.NullBool
		if err = rows.Scan(&c.ID, &user, &c.Nickname, &c.Text, &c.CreatedAt, &canDelete); err != nil {
			return page, err
		}
		if user.Valid {
			id := int(user.Int64)
			c.UserID = &id
		}
		c.CanDelete = canDelete.Valid && canDelete.Bool
		c.Nickname = textguard.Display(c.Nickname, 20, 1)
		if c.UserID == nil {
			c.Nickname = "Удалённый пользователь"
		}
		page.Comments = append(page.Comments, c)
	}
	if err = rows.Err(); err != nil {
		return page, err
	}
	if len(page.Comments) > limit {
		page.HasMore = true
		page.Comments = page.Comments[:limit]
	}
	if len(page.Comments) > 0 {
		page.NextBefore = page.Comments[len(page.Comments)-1].ID
	}
	return page, nil
}
