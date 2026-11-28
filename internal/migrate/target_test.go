package migrate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAgentTargetValidatesAndRecords(t *testing.T) {
	if _, err := exec.LookPath("dolt"); err != nil {
		t.Skip("dolt unavailable")
	}
	root := t.TempDir()
	meta := filepath.Join(root, ".4sight")
	dbdir := filepath.Join(meta, "db")
	dir := filepath.Join(meta, "migrations", "dolt_example")
	if err := os.MkdirAll(dbdir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("dolt", "init", "--name", "test", "--email", "test@example.com")
	cmd.Dir = dbdir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("init: %s %v", out, err)
	}
	st := newDoltStore(dbdir)
	q := `CREATE DATABASE spec; CREATE DATABASE 4sight_migration;
 CREATE TABLE spec.current_changes (singleton INT PRIMARY KEY, submitted_change_id CHAR(6), workspace_change_id CHAR(6), implemented_change_id CHAR(6)); INSERT INTO spec.current_changes VALUES (1,'ch-001','ch-001','ch-000');
 CREATE TABLE spec.migration_targets (change_id CHAR(6), database_type VARCHAR(32), database_name VARCHAR(64), migration_id CHAR(8), UNIQUE KEY (change_id,database_type,database_name));
 CREATE TABLE 4sight_migration.database_deletions (database_type VARCHAR(32), original_name VARCHAR(64), migration_id CHAR(8));`
	if err := st.run("sql", "-q", q); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(dir, "00000000-00000000.sql")
	second := filepath.Join(dir, "00010001-00000000.sql")
	writeFile(t, first, "CREATE DATABASE example;\n")
	writeFile(t, second, "SELECT 1;\n")
	if err := AgentTarget(root, "dolt", "example", "00010001"); err != nil {
		t.Fatal(err)
	}
	if err := AgentTarget(root, "dolt", "example", "00010001"); err != nil {
		t.Fatal(err)
	}
	if err := st.run("sql", "-q", "CREATE TABLE 4sight_migration.example (id CHAR(8) PRIMARY KEY, time DATETIME NOT NULL, sha256 CHAR(64) NOT NULL)"); err != nil {
		t.Fatal(err)
	}
	if err := st.insertApplied("example", "00000000", first, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := st.insertApplied("example", "00010001", second, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if err := AgentTarget(root, "dolt", "example", "00000000"); err == nil {
		t.Fatal("target before applied history accepted")
	}
	writeFile(t, second, "SELECT 2;\n")
	if err := AgentTarget(root, "dolt", "example", "00010001"); err == nil || !strings.Contains(err.Error(), "digest mismatch") {
		t.Fatalf("expected digest mismatch, got %v", err)
	}
}
