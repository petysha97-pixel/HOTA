package repositories

import "database/sql"

// Создаём хранилище изображений, сохраняя проекты и существующие данные.
func EnsureProjectImages(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS project_images (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 data BLOB NOT NULL CHECK(length(data) <= 2097152),
 width INTEGER NOT NULL, height INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS project_images_project ON project_images(project_id,id);
`)
	return err
}
