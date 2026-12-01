package repositories

import "database/sql"

// Дополняем базу таблицами обсуждения и реакций, сохраняя существующие данные.
func EnsureProjectActivity(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS project_comments (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 user_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
 text TEXT NOT NULL CHECK(length(text) BETWEEN 1 AND 500),
 created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE INDEX IF NOT EXISTS project_comments_page ON project_comments(project_id,id);
CREATE TABLE IF NOT EXISTS project_reactions (
 project_id INTEGER NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
 user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 PRIMARY KEY(project_id,user_id)
);
`)
	return err
}
