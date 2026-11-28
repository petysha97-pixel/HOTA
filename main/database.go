package main

import (
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// openDatabase не перезаписывает файлы. Инициализация резервирует новый путь через O_EXCL.
func openDatabase(filename string, initialize bool) (*sql.DB, error) {
	if initialize {
		for _, candidate := range []string{filename, filename + "-wal", filename + "-shm"} {
			if _, err := os.Lstat(candidate); err == nil {
				return nil, fmt.Errorf("файл уже существует: %s; выберите новый SQLITE_PATH", candidate)
			} else if !os.IsNotExist(err) {
				return nil, err
			}
		}
		file, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return nil, fmt.Errorf("создание нового файла БД: %w", err)
		}
		if err = file.Close(); err != nil {
			return nil, err
		}
	}
	// mode=rw запрещает SQLite молча создавать базу при опечатке в пути обычного запуска.
	uriPath := filepath.ToSlash(filename)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	value := url.URL{Scheme: "file", Path: uriPath}
	query := url.Values{"mode": []string{"rw"}, "_pragma": []string{"busy_timeout(10000)", "foreign_keys(ON)", "journal_mode(WAL)", "synchronous(NORMAL)", "temp_store(MEMORY)"}}
	value.RawQuery = query.Encode()
	db, err := sql.Open("sqlite", value.String())
	if err != nil {
		return nil, err
	}
	if err = db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("открытие SQLite: %w", err)
	}
	return db, nil
}
