package project

import (
	"HOTA/internal/models"
	"fmt"
)

// В карточках передаём только метаданные и защищённый адрес, без самих файлов.
func ProjectImages(id int) ([]models.ProjectImage, error) {
	out := []models.ProjectImage{}
	rows, err := models.UserDB.Query("SELECT id,width,height FROM project_images WHERE project_id=? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p models.ProjectImage
		if err = rows.Scan(&p.ID, &p.Width, &p.Height); err != nil {
			return nil, err
		}
		p.URL = fmt.Sprintf("/project/%d/images/%d", id, p.ID)
		out = append(out, p)
	}
	return out, rows.Err()
}
