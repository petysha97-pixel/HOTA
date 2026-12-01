package models

import (
	"database/sql/driver"
	"modernc.org/sqlite"
	"strings"
)

// SQLite LOWER не умеет русский алфавит. Эта функция переносит поиск в SQL без потери кириллицы.
func init() {
	sqlite.MustRegisterDeterministicScalarFunction("nota_contains", 2, func(_ *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
		text, _ := args[0].(string)
		query, _ := args[1].(string)
		if strings.Contains(strings.ToLower(text), strings.ToLower(query)) {
			return int64(1), nil
		}
		return int64(0), nil
	})
}
