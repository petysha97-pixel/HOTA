package project

import (
	"HOTA/internal/models"
	"HOTA/internal/textguard"
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Шесть запросов на страницу независимо от числа проектов, без загрузки закрытых полей.
// Транзакция даёт согласованный снимок публичности и всех связанных данных.
func PublicProjects(ctx context.Context, filter models.ProjectFilter, projectID int) ([]models.PublicProject, error) {
	tx, err := models.UserDB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	query := `SELECT p.id,p.name,p.description,p.status,p.privacy,p.created_at,p.owner_id,u.Nickname
 FROM projects p JOIN users u ON u.id=p.owner_id WHERE p.privacy='public'`
	args := []any{}
	if projectID > 0 {
		query += " AND p.id=?"
		args = append(args, projectID)
	} else {
		if filter.Status != "" {
			query += " AND p.status=?"
			args = append(args, filter.Status)
		}
		if filter.Query != "" {
			query += ` AND nota_contains(p.name||' '||p.description||' '||u.Nickname||' '||COALESCE((SELECT group_concat(s.rolle,' ') FROM slots s WHERE s.project_id=p.id),''),?)=1`
			args = append(args, filter.Query)
		}
		limit, offset := filter.SearchPage.Bounds()
		query += " ORDER BY julianday(p.created_at) DESC,p.id DESC LIMIT ? OFFSET ?"
		args = append(args, limit+1, offset)
	}
	// Закрываем rows до следующего запроса, включая случаи ошибок.
	read := func(q string, params []any, scan func(*sql.Rows) error) error {
		rows, e := tx.QueryContext(ctx, q, params...)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			if e = scan(rows); e != nil {
				return e
			}
		}
		return rows.Err()
	}
	out := []models.PublicProject{}
	positions := map[int]int{}
	err = read(query, args, func(rows *sql.Rows) error {
		var p models.PublicProject
		if e := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Status, &p.Privacy, &p.CreatAt, &p.OwnerID, &p.OwnerNickname); e != nil {
			return e
		}
		p.Name = textguard.Display(p.Name, 50, 1)
		p.Description = textguard.Display(p.Description, 300, 6)
		p.OwnerNickname = textguard.Display(p.OwnerNickname, 20, 1)
		p.Slots = []models.PublicProjectSlot{}
		p.Images = []models.ProjectImage{}
		positions[p.ID] = len(out)
		out = append(out, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, tx.Commit()
	}
	ids := []any{}
	marks := []string{}
	for _, p := range out {
		ids = append(ids, p.ID)
		marks = append(marks, "?")
	}
	in := strings.Join(marks, ",")
	type slotPosition struct{ project, slot int }
	slots := map[int]slotPosition{}
	err = read(`SELECT s.project_id,s.id,s.name,s.description,s.rolle,s.status,s.user_id,COALESCE(u.Nickname,'') FROM slots s LEFT JOIN users u ON u.id=s.user_id WHERE s.project_id IN (`+in+`) ORDER BY s.id`, ids, func(rows *sql.Rows) error {
		var projectID int
		var s models.PublicProjectSlot
		var uid sql.NullInt64
		if e := rows.Scan(&projectID, &s.ID, &s.Name, &s.Description, &s.Rolle, &s.Status, &uid, &s.UserNickname); e != nil {
			return e
		}
		s.UserID = UserIDOrNil(uid)
		s.UserStack = []models.UserStackID{}
		s.Stack = []models.UserStackID{}
		s.Name = textguard.Display(s.Name, 50, 1)
		s.Description = textguard.Display(s.Description, 300, 6)
		s.UserNickname = textguard.Display(s.UserNickname, 20, 1)
		pi := positions[projectID]
		slots[s.ID] = slotPosition{pi, len(out[pi].Slots)}
		out[pi].Slots = append(out[pi].Slots, s)
		c := &out[pi].Counts
		c.Total++
		switch s.Status {
		case "open":
			c.Open++
		case "review":
			c.Review++
		case "close":
			c.Close++
		case "done":
			c.Done++
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = read(`SELECT s.id,t.id,t.name FROM slots s JOIN slot_stacks ss ON ss.slot_id=s.id JOIN stacks t ON t.id=ss.stack_id WHERE s.project_id IN (`+in+`) ORDER BY s.id,t.id`, ids, func(rows *sql.Rows) error {
		var sid int
		var t models.UserStackID
		if e := rows.Scan(&sid, &t.ID, &t.Name); e != nil {
			return e
		}
		pos := slots[sid]
		out[pos.project].Slots[pos.slot].Stack = append(out[pos.project].Slots[pos.slot].Stack, t)
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = read(`SELECT s.id,t.id,t.name FROM slots s JOIN user_stacks us ON us.user_id=s.user_id JOIN stacks t ON t.id=us.stack_id WHERE s.project_id IN (`+in+`) ORDER BY s.id,t.id`, ids, func(rows *sql.Rows) error {
		var sid int
		var t models.UserStackID
		if e := rows.Scan(&sid, &t.ID, &t.Name); e != nil {
			return e
		}
		pos := slots[sid]
		out[pos.project].Slots[pos.slot].UserStack = append(out[pos.project].Slots[pos.slot].UserStack, t)
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = read("SELECT project_id,id,width,height FROM project_images WHERE project_id IN ("+in+") ORDER BY id", ids, func(rows *sql.Rows) error {
		var pid int
		var im models.ProjectImage
		if e := rows.Scan(&pid, &im.ID, &im.Width, &im.Height); e != nil {
			return e
		}
		im.URL = fmt.Sprintf("/public/project/%d/images/%d", pid, im.ID)
		pi := positions[pid]
		out[pi].Images = append(out[pi].Images, im)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// Группируем существующие комментарии и реакции сразу для всей выбранной страницы.
	countArgs := append(append([]any{}, ids...), ids...)
	err = read(`SELECT project_id,sum(comments),sum(reactions) FROM (
 SELECT project_id,count(*) AS comments,0 AS reactions FROM project_comments WHERE project_id IN (`+in+`) GROUP BY project_id
 UNION ALL SELECT project_id,0,count(*) FROM project_reactions WHERE project_id IN (`+in+`) GROUP BY project_id
 ) GROUP BY project_id`, countArgs, func(rows *sql.Rows) error {
		var pid, c, r int
		if e := rows.Scan(&pid, &c, &r); e != nil {
			return e
		}
		out[positions[pid]].Activity = models.ProjectActivity{Comments: c, Reactions: r, Reacted: false}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, tx.Commit()
}

// Публичность проверяем в том же SELECT, который читает файл. URL не даёт прав.
func PublicProjectImage(ctx context.Context, projectID int, imageID int64) ([]byte, error) {
	var data []byte
	err := models.UserDB.QueryRowContext(ctx, `SELECT i.data FROM project_images i JOIN projects p ON p.id=i.project_id WHERE i.id=? AND i.project_id=? AND p.privacy='public'`, imageID, projectID).Scan(&data)
	return data, err
}
