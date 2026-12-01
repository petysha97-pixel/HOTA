package project

import (
	"HOTA/internal/models"
	"database/sql"
	"fmt"
)

// проекты для вкладки «Проекты»
// видимость: публичный проект, или я создатель, или я исполнитель в его слоте
// Фильтры, текстовый поиск и сортировка по дате выполняются в SQL.
func SearchProjects(filter models.ProjectFilter, meID int) ([]models.ProjectCard, error) {

	query := `SELECT projects.id, projects.name, projects.description, projects.status, projects.privacy,
	projects.created_at, projects.owner_id, users.Nickname
	FROM projects
	INNER JOIN users ON users.id = projects.owner_id
	WHERE (projects.privacy = 'public'
		OR projects.owner_id = ?
		OR ` + ProjectParticipantSQL + `)`
	args := []any{meID, meID, meID}

	// Пустой status означает все статусы, включая finished.
	if filter.Status != "" {
		query += ` AND projects.status = ?`
		args = append(args, filter.Status)
	}

	// «Мои»: создал сам или участвую в проекте, даже если свободных слотов уже нет.
	if filter.Filter == "mine" {
		query += ` AND (projects.owner_id = ?
			OR ` + ProjectParticipantSQL + `)`
		args = append(args, meID, meID, meID)
	}

	// «Моя роль»: есть open или review слот моей роли
	if filter.Filter == "role" {
		query += ` AND EXISTS (SELECT 1 FROM slots WHERE slots.project_id = projects.id
			AND slots.rolle = ? AND slots.status IN ('open', 'review'))`
		args = append(args, filter.Rolle)
	}

	// Фильтруем все совпадения до сортировки и разбиения на страницы.
	if filter.Query != "" {
		query += ` AND nota_contains(projects.name || ' ' || projects.description || ' ' || users.Nickname || ' ' ||
   COALESCE((SELECT group_concat(s.rolle,' ') FROM slots s WHERE s.project_id=projects.id),''),?)=1`
		args = append(args, filter.Query)
	}
	// Сначала новые по времени создания; при одинаковой дате — больший ID.
	// julianday корректно сравнивает SQLite-дату и ISO-дату с часовым поясом.
	query += ` ORDER BY julianday(projects.created_at) DESC, projects.id DESC LIMIT ? OFFSET ?`
	limit, offset := filter.SearchPage.Bounds()
	args = append(args, limit+1, offset)

	rows, err := models.UserDB.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("ошибка запроса проектов: %w", err)
	}
	defer rows.Close()

	projects := []models.ProjectCard{}
	for rows.Next() {
		var p models.ProjectCard
		err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Status, &p.Privacy, &p.CreatAt, &p.OwnerID, &p.OwnerNickname)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования проекта: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка чтения проектов: %w", err)
	}

	// слоты каждого проекта и счётчики по статусам
	for i := range projects {
		slots, err := GetSlotsShortByProjectID(projects[i].ID)
		if err != nil {
			return nil, err
		}
		projects[i].Slots = slots
		projects[i].Counts = CountSlots(slots)
		projects[i].Activity, err = ActivityStats(projects[i].ID, meID)
		if err != nil {
			return nil, err
		}
		projects[i].Images, err = ProjectImages(projects[i].ID)
		if err != nil {
			return nil, err
		}
	}

	return projects, nil
}

// один проект для страницы проекта (вместе со слотами и ником автора)
func GetProjectCard(projectID, viewerID int) (*models.ProjectCard, error) {

	query := `SELECT projects.id, projects.name, projects.description, projects.status, projects.privacy,
	projects.created_at, projects.owner_id, users.Nickname,
 CASE WHEN projects.owner_id = ? OR EXISTS (
  SELECT 1 FROM slots repo_slot
  JOIN applicationsSlot repo_app ON repo_app.slot_id = repo_slot.id
   AND repo_app.user_id = repo_slot.user_id AND repo_app.status = 'approved'
  WHERE repo_slot.project_id = projects.id AND repo_slot.user_id = ?
   AND repo_slot.status = 'close'
 ) THEN projects.repo ELSE '' END
	FROM projects
	INNER JOIN users ON users.id = projects.owner_id
	WHERE projects.id = ?`

	var p models.ProjectCard
	err := models.UserDB.QueryRow(query, viewerID, viewerID, projectID).Scan(&p.ID, &p.Name, &p.Description, &p.Status, &p.Privacy, &p.CreatAt, &p.OwnerID, &p.OwnerNickname, &p.Repo)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("проект не найден")
		}
		return nil, fmt.Errorf("ошибка получения проекта: %w", err)
	}

	p.Slots, err = GetSlotsShortByProjectID(p.ID)
	if err != nil {
		return nil, err
	}
	p.Counts = CountSlots(p.Slots)
	p.Activity, err = ActivityStats(p.ID, viewerID)
	if err != nil {
		return nil, err
	}
	p.Images, err = ProjectImages(p.ID)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// слоты проекта со стеком (id и название технологий)
func GetSlotsShortByProjectID(projectID int) ([]models.SlotShort, error) {

	// Ник получаем тем же запросом, без загрузки профилей и истории участников.
	query := `SELECT s.id, s.name, s.description, s.rolle, s.status, s.user_id, COALESCE(u.Nickname, '')
 FROM slots s LEFT JOIN users u ON u.id=s.user_id WHERE s.project_id=? ORDER BY s.id`

	rows, err := models.UserDB.Query(query, projectID)
	if err != nil {
		return nil, fmt.Errorf("ошибка получения слотов: %w", err)
	}
	defer rows.Close()

	slots := []models.SlotShort{}
	for rows.Next() {
		var slot models.SlotShort
		var userID sql.NullInt64 // исполнителя может не быть (NULL)

		err := rows.Scan(&slot.ID, &slot.Name, &slot.Description, &slot.Rolle, &slot.Status, &userID, &slot.UserNickname)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования слота: %w", err)
		}
		slot.UserID = UserIDOrNil(userID)

		slots = append(slots, slot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка чтения слотов: %w", err)
	}

	// Технологии всех назначенных участников проекта читаем одним запросом.
	// Описание опыта и другие поля профиля в этот ответ не включаются.
	userStacks := map[int][]models.UserStackID{}
	techRows, err := models.UserDB.Query(`SELECT DISTINCT us.user_id,t.id,t.name
 FROM slots s JOIN user_stacks us ON us.user_id=s.user_id
 JOIN stacks t ON t.id=us.stack_id WHERE s.project_id=? ORDER BY us.user_id,t.id`, projectID)
	if err != nil {
		return nil, fmt.Errorf("получение технологий участников: %w", err)
	}
	for techRows.Next() {
		var userID int
		var tech models.UserStackID
		if err := techRows.Scan(&userID, &tech.ID, &tech.Name); err != nil {
			techRows.Close()
			return nil, err
		}
		userStacks[userID] = append(userStacks[userID], tech)
	}
	err = techRows.Err()
	techRows.Close()
	if err != nil {
		return nil, err
	}
	for i := range slots {
		slots[i].UserStack = []models.UserStackID{}
		if slots[i].UserID != nil {
			if technologies := userStacks[*slots[i].UserID]; technologies != nil {
				slots[i].UserStack = technologies
			}
		}
	}

	// стек каждого слота
	for i := range slots {
		stack, err := GetStacksBySlotID(slots[i].ID)
		if err != nil {
			return nil, err
		}
		if stack == nil {
			stack = []models.Stack{}
		}
		slots[i].Stack = stack
	}

	return slots, nil
}

// сколько слотов в каждом статусе
func CountSlots(slots []models.SlotShort) models.ProjectCounts {
	var c models.ProjectCounts
	for _, slot := range slots {
		switch slot.Status {
		case "open":
			c.Open++
		case "review":
			c.Review++
		case "close":
			c.Close++
		case "done":
			c.Done++
		}
	}
	c.Total = len(slots)
	return c
}
