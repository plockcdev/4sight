package init

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"time"
)

// recordMigration retains compatibility with the original tracking schema until
// its digest column is installed.
func (s doltBootstrap) recordMigration(table, id string, body []byte, at time.Time) error {
	rows, err := s.queryCSV("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema = '4sight_migration' AND table_name = '" + table + "' AND column_name = 'sha256'")
	if err != nil || len(rows) != 1 || len(rows[0]) != 1 {
		return fmt.Errorf("inspect digest storage for %s: %v", table, err)
	}
	if rows[0][0] == "0" {
		return s.recordApplied(table, id, at)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(body))
	return s.run("sql", "-q", fmt.Sprintf("INSERT INTO 4sight_migration.%s (id, time, sha256) VALUES ('%s', '%s', '%s')", table, id, at.Format("2006-01-02 15:04:05"), digest))
}

// backfillInternal validates each existing digest and fills only missing values.
// IDs must already have been checked as a complete prefix by the caller.
func (s doltBootstrap) backfillInternal(source fs.FS, table string, chain []embeddedMigration) error {
	rows, err := s.queryCSV("SELECT id, COALESCE(sha256, '') FROM 4sight_migration." + table)
	if err != nil {
		return fmt.Errorf("read %s digest history: %w", table, err)
	}
	recorded := make(map[string]string, len(rows))
	for _, row := range rows {
		if len(row) != 2 {
			return fmt.Errorf("malformed %s history", table)
		}
		recorded[row[0]] = row[1]
	}
	for _, migration := range chain {
		existing, ok := recorded[migration.id]
		if !ok {
			continue
		}
		body, err := fs.ReadFile(source, "migrations/dolt_"+table+"/"+migration.name)
		if err != nil {
			return err
		}
		digest := fmt.Sprintf("%x", sha256.Sum256(body))
		if existing != "" && existing != digest {
			return fmt.Errorf("%s migration %s digest differs; reconcile history", table, migration.id)
		}
		if existing == "" {
			if err := s.run("sql", "-q", fmt.Sprintf("UPDATE 4sight_migration.%s SET sha256 = '%s' WHERE id = '%s' AND sha256 IS NULL", table, digest, migration.id)); err != nil {
				return err
			}
		}
	}
	rows, err = s.queryCSV("SELECT COUNT(*) FROM 4sight_migration." + table + " WHERE sha256 IS NULL OR sha256 = ''")
	if err != nil || len(rows) != 1 || len(rows[0]) != 1 || rows[0][0] != "0" {
		return fmt.Errorf("incomplete %s digest backfill; reconcile history", table)
	}
	return s.run("sql", "-q", "ALTER TABLE 4sight_migration."+table+" MODIFY COLUMN sha256 CHAR(64) NOT NULL")
}
