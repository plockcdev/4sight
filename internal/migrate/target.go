package migrate

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AgentTarget records a validated target. The caller holds the project lock and
// checks implementation readiness before entering this function.
func AgentTarget(cwd, kind, name, id string) error {
	root, err := findMetadataRoot(cwd)
	if err != nil {
		return err
	}
	if kind != "dolt" || ident(name) != nil || !migrationIDRe.MatchString(id) {
		return fmt.Errorf("invalid database type, name, or migration ID")
	}
	db := database{kind, name}
	st := newDoltStore(filepath.Join(root, "db"))
	files, children, err := listMigrationFiles(filepath.Join(root, "migrations", db.key()))
	if err != nil {
		return err
	}
	target := files[id]
	if target == nil {
		return fmt.Errorf("%s: target %s is missing", db.key(), id)
	}
	if err := validateSubmittedToCurrent(files, children, target, nil); err != nil {
		return err
	}
	if first := files[initialID]; first == nil || first.name != initialMigrationFile {
		return fmt.Errorf("%s: invalid initial migration", db.key())
	}
	for _, siblings := range children {
		if len(siblings) > 1 {
			return fmt.Errorf("%s: migration chain has a fork", db.key())
		}
	}
	if strings.HasSuffix(target.name, ".delete") && len(children[id]) != 0 {
		return fmt.Errorf("%s: retirement target must be final", db.key())
	}
	chain := []*migrationFile{}
	for item := target; ; item = files[item.parentID] {
		chain = append(chain, item)
		if item.id == initialID {
			break
		}
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	tracked, err := st.trackingTableExists(name)
	if err != nil {
		return err
	}
	if tracked {
		rows, err := st.queryCSV("SELECT id, sha256 FROM 4sight_migration.`" + name + "`")
		if err != nil {
			return fmt.Errorf("%s: read digest history: %w", db.key(), err)
		}
		history := map[string]string{}
		for _, row := range rows {
			if len(row) != 2 {
				return fmt.Errorf("%s: malformed history", db.key())
			}
			history[row[0]] = row[1]
		}
		for _, item := range chain {
			if strings.HasSuffix(item.name, ".delete") {
				break
			}
			digest, ok := history[item.id]
			if !ok {
				break
			}
			body, err := os.ReadFile(item.path)
			if err != nil {
				return err
			}
			if fmt.Sprintf("%x", sha256.Sum256(body)) != digest {
				return fmt.Errorf("%s: digest mismatch for %s", db.key(), item.id)
			}
			delete(history, item.id)
		}
		if len(history) > 0 {
			return fmt.Errorf("%s: target is before or diverges from applied history", db.key())
		}
	} else {
		exists, err := st.databaseExists(name)
		if err != nil {
			return err
		}
		if exists {
			return fmt.Errorf("%s: existing database has no trustworthy history", db.key())
		}
	}
	rows, err := st.queryCSV("SELECT submitted_change_id, workspace_change_id, implemented_change_id FROM spec.current_changes WHERE singleton=1")
	if err != nil || len(rows) != 1 || len(rows[0]) != 3 {
		return fmt.Errorf("read change pointers: %v", err)
	}
	change := rows[0][0]
	if change == rows[0][2] || change != rows[0][1] {
		return fmt.Errorf("a pending submitted change matching workspace is required")
	}
	query := fmt.Sprintf("SELECT migration_id FROM spec.migration_targets WHERE change_id='%s' AND database_type='%s' AND database_name='%s'", change, kind, name)
	existing, err := st.queryCSV(query)
	if err != nil {
		return err
	}
	if len(existing) > 1 {
		return fmt.Errorf("ambiguous existing target")
	}
	if len(existing) == 1 {
		old := existing[0][0]
		if old == id {
			return nil
		}
		if tracked {
			applied, err := st.queryCSV("SELECT id FROM 4sight_migration.`" + name + "` WHERE id='" + old + "'")
			if err != nil {
				return err
			}
			if len(applied) > 0 {
				return fmt.Errorf("previous target %s is already applied", old)
			}
		}
		retired, err := st.queryCSV(fmt.Sprintf("SELECT migration_id FROM 4sight_migration.database_deletions WHERE database_type='%s' AND original_name='%s' AND migration_id='%s'", kind, name, old))
		if err != nil {
			return err
		}
		if len(retired) > 0 {
			return fmt.Errorf("previous retirement target %s is already recorded", old)
		}
		return st.run("sql", "-q", fmt.Sprintf("UPDATE spec.migration_targets SET migration_id='%s' WHERE change_id='%s' AND database_type='%s' AND database_name='%s'", id, change, kind, name))
	}
	return st.run("sql", "-q", fmt.Sprintf("INSERT INTO spec.migration_targets (change_id,database_type,database_name,migration_id) VALUES ('%s','%s','%s','%s')", change, kind, name, id))
}

// submittedTarget resolves the nearest target in the submitted change ancestry.
func submittedTarget(st *doltStore, db database, files map[string]*migrationFile) (string, error) {
	rows, err := st.queryCSV(fmt.Sprintf("SELECT t.migration_id FROM spec.migration_targets t JOIN spec.current_changes c ON c.singleton=1 JOIN spec.changes_closure a ON a.child_id=c.submitted_change_id AND a.parent_id=t.change_id WHERE t.database_type='%s' AND t.database_name='%s' ORDER BY a.depth ASC LIMIT 1", db.dbType, db.name))
	if err != nil {
		return "", err
	}
	if len(rows) != 1 || len(rows[0]) != 1 {
		return "", fmt.Errorf("%s: missing submitted target", db.key())
	}
	item := files[rows[0][0]]
	if item == nil {
		return "", fmt.Errorf("%s: submitted target %s is missing", db.key(), rows[0][0])
	}
	return item.name, nil
}

// CheckInternalTarget verifies that a self-hosted chain ends at the recorded
// target. During the one-time bootstrap the target table does not yet exist.
func CheckInternalTarget(cwd, name, expected string) error {
	root, err := findMetadataRoot(cwd)
	if err != nil {
		return err
	}
	st := newDoltStore(filepath.Join(root, "db"))
	rows, err := st.queryCSV("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='spec' AND table_name='migration_targets'")
	if err != nil {
		return err
	}
	if len(rows) != 1 || len(rows[0]) != 1 {
		return fmt.Errorf("cannot inspect migration target table")
	}
	if rows[0][0] == "0" {
		return nil
	}
	db := database{"dolt", name}
	files, _, err := listMigrationFiles(filepath.Join(root, "migrations", db.key()))
	if err != nil {
		return err
	}
	target, err := submittedTarget(st, db, files)
	if err != nil {
		return err
	}
	item, ok := fileByName(files, target)
	if !ok || item.id != expected {
		return fmt.Errorf("%s: submitted target does not match embedded chain %s", db.key(), expected)
	}
	return nil
}
