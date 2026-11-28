package init

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var safeHistoryName = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

type historyAdoption struct {
	table      string
	addColumn  bool
	digests    map[string]string
	retirement string
}

// adoptApplicationHistories validates all application histories before writing
// any digest, so an invalid history cannot cause a partial adoption elsewhere.
func adoptApplicationHistories(root string, store doltBootstrap) error {
	tables, err := store.queryCSV("SELECT table_name FROM information_schema.tables WHERE table_schema='4sight_migration'")
	if err != nil {
		return err
	}
	var plans []historyAdoption
	for _, row := range tables {
		if len(row) != 1 {
			return fmt.Errorf("malformed application tracking table list")
		}
		name := row[0]
		if name == "4sight_migration" || name == "spec" || name == "database_deletions" {
			continue
		}
		if !safeHistoryName.MatchString(name) {
			return fmt.Errorf("unsafe tracking table name %q; reconcile history", name)
		}
		dir := filepath.Join(root, ".4sight", "migrations", "dolt_"+name)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return fmt.Errorf("application history %s has no available chain: %w; restore or reconcile it", name, err)
		}
		var deletion string
		for _, entry := range entries {
			if filepath.Ext(entry.Name()) == ".delete" {
				if deletion != "" {
					return fmt.Errorf("application history %s has multiple retirements; reconcile it", name)
				}
				deletion = strings.TrimSuffix(entry.Name(), ".delete")
			}
		}
		chain, err := readEmbeddedMigrations(os.DirFS(dir), ".")
		if err != nil {
			return fmt.Errorf("application history %s: %w", name, err)
		}
		columns, err := store.queryCSV("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema='4sight_migration' AND table_name='" + name + "' AND column_name='sha256'")
		if err != nil || len(columns) != 1 || len(columns[0]) != 1 {
			return fmt.Errorf("inspect digest storage for %s: %v", name, err)
		}
		add := columns[0][0] == "0"
		query := "SELECT id, time FROM 4sight_migration.`" + name + "`"
		if !add {
			query = "SELECT id, time, COALESCE(sha256, '') FROM 4sight_migration.`" + name + "`"
		}
		rows, err := store.queryCSV(query)
		if err != nil {
			return fmt.Errorf("read application history %s: %w", name, err)
		}
		var retiredID string
		if deletion != "" {
			id, parent, ok := strings.Cut(deletion, "-")
			if !ok || len(id) != 8 || !digits(id) || parent != chain[len(chain)-1].id {
				return fmt.Errorf("application history %s has an invalid retirement; reconcile it", name)
			}
			for i, row := range rows {
				if len(row) > 0 && row[0] == id {
					records, err := store.queryCSV(fmt.Sprintf("SELECT state FROM 4sight_migration.database_deletions WHERE database_type='dolt' AND original_name='%s' AND migration_id='%s'", name, id))
					if err != nil || len(records) != 1 || len(records[0]) != 1 || (records[0][0] != "trashed" && records[0][0] != "collected") {
						return fmt.Errorf("application history %s retirement %s disagrees with its record; reconcile it", name, id)
					}
					rows = append(rows[:i], rows[i+1:]...)
					retiredID = id
					break
				}
			}
		}
		n, err := validateHistory(name, chain, rows)
		if err != nil {
			return err
		}
		if retiredID != "" && n != len(chain) {
			return fmt.Errorf("application history %s retirement precedes unapplied SQL; reconcile it", name)
		}
		digests := make(map[string]string, n)
		for _, migration := range chain[:n] {
			data, err := os.ReadFile(filepath.Join(dir, migration.name))
			if err != nil {
				return err
			}
			digests[migration.id] = fmt.Sprintf("%x", sha256.Sum256(data))
		}
		for _, row := range rows {
			if len(row) < 2 || (!add && len(row) != 3) {
				return fmt.Errorf("malformed history for %s", name)
			}
			if !add && row[2] != "" && row[2] != digests[row[0]] {
				return fmt.Errorf("application history %s migration %s has a conflicting digest; reconcile it", name, row[0])
			}
		}
		plans = append(plans, historyAdoption{table: name, addColumn: add, digests: digests, retirement: retiredID})
	}
	for _, plan := range plans {
		if plan.retirement != "" {
			if err := store.run("sql", "-q", fmt.Sprintf("DELETE FROM 4sight_migration.`%s` WHERE id='%s'", plan.table, plan.retirement)); err != nil {
				return fmt.Errorf("reconcile retirement %s: %w", plan.table, err)
			}
		}
		if plan.addColumn {
			if err := store.run("sql", "-q", "ALTER TABLE 4sight_migration.`"+plan.table+"` ADD COLUMN sha256 CHAR(64) NULL"); err != nil {
				return err
			}
		}
		for id, digest := range plan.digests {
			q := fmt.Sprintf("UPDATE 4sight_migration.`%s` SET sha256='%s' WHERE id='%s' AND (sha256 IS NULL OR sha256='')", plan.table, digest, id)
			if err := store.run("sql", "-q", q); err != nil {
				return fmt.Errorf("backfill %s %s: %w; retry after reconciliation", plan.table, id, err)
			}
		}
		if err := store.run("sql", "-q", "ALTER TABLE 4sight_migration.`"+plan.table+"` MODIFY COLUMN sha256 CHAR(64) NOT NULL"); err != nil {
			return fmt.Errorf("enforce digest for %s: %w", plan.table, err)
		}
	}
	return nil
}
