package chat

import (
	"database/sql"
	"fmt"
)

// Создаём таблицы чатов при запуске. Существующие данные не удаляем.
func EnsureSchema(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`
 CREATE TABLE IF NOT EXISTS chat_threads (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  first_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  second_user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  CHECK(first_user_id<second_user_id), UNIQUE(first_user_id,second_user_id)
 );
 CREATE TABLE IF NOT EXISTS chat_messages (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  thread_id INTEGER REFERENCES chat_threads(id) ON DELETE CASCADE,
  project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
  sender_id INTEGER REFERENCES users(id) ON DELETE SET NULL,
  client_id TEXT NOT NULL CHECK(length(client_id) BETWEEN 16 AND 80),
  text TEXT NOT NULL CHECK(length(text) BETWEEN 1 AND 2000),
  created_at TEXT NOT NULL DEFAULT(strftime('%Y-%m-%dT%H:%M:%fZ','now')),
  CHECK((thread_id IS NULL)!=(project_id IS NULL)), UNIQUE(sender_id,client_id)
 );
 CREATE INDEX IF NOT EXISTS chat_messages_thread ON chat_messages(thread_id,id);
 CREATE INDEX IF NOT EXISTS chat_messages_project ON chat_messages(project_id,id);
 CREATE INDEX IF NOT EXISTS chat_messages_sender_time ON chat_messages(sender_id,created_at);
 CREATE INDEX IF NOT EXISTS chat_threads_second ON chat_threads(second_user_id,id);
 CREATE TABLE IF NOT EXISTS chat_read_marks (
  thread_id INTEGER REFERENCES chat_threads(id) ON DELETE CASCADE,
  project_id INTEGER REFERENCES projects(id) ON DELETE CASCADE,
  user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  last_id INTEGER NOT NULL DEFAULT 0 CHECK(last_id>=0),
  CHECK((thread_id IS NULL)!=(project_id IS NULL)),
  UNIQUE(thread_id,user_id), UNIQUE(project_id,user_id)
 );`)
	if err != nil {
		return fmt.Errorf("создание таблиц чатов: %w", err)
	}
	return tx.Commit()
}
