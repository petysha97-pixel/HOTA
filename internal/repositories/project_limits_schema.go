package repositories

import "database/sql"

// EnsureProjectLimitsSchema ускоряет проверку количества проектов владельца.
func EnsureProjectLimitsSchema(db *sql.DB) error {
	_, err := db.Exec("CREATE INDEX IF NOT EXISTS idx_project_owner_status ON projects(owner_id,status)")
	return err
}
