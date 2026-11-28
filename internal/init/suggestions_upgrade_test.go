package init

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureSuggestionsEntry(t *testing.T) {
	for _, body := range []string{"- `coding_suggestions.md`\n", "1. `coding_suggestions.md`\n", "  * `coding_suggestions.md`\r\n"} {
		if got := ensureSuggestionsEntry(body); got != body {
			t.Fatalf("changed existing entry: %q -> %q", body, got)
		}
	}
	got := ensureSuggestionsEntry("- `another.md`")
	if got != "- `another.md`\n- `coding_suggestions.md`\n" {
		t.Fatalf("entry not appended: %q", got)
	}
}

func TestSuggestionsIntentRejectsUnsafeFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink("other", suggestionsIntentPath(dir)); err != nil {
		t.Fatal(err)
	}
	if _, err := readSuggestionsIntent(dir); err == nil {
		t.Fatal("accepted symlink intent")
	}
	if err := os.Remove(suggestionsIntentPath(dir)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(suggestionsIntentPath(dir), []byte(`{"Parent":"x"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readSuggestionsIntent(dir); err == nil || !strings.Contains(err.Error(), "invalid") {
		t.Fatalf("invalid intent: %v", err)
	}
	path := filepath.Join(dir, "manifest")
	if err := writeUpgradeFile(path, "test\n"); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != "test\n" {
		t.Fatalf("written file %q: %v", body, err)
	}
	if err := os.Chmod(path, 0751); err != nil {
		t.Fatal(err)
	}
	if err := writeUpgradeFile(path, "updated\n"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0751 {
		t.Fatalf("permissions after update: %v %v", info, err)
	}
}

func TestEnsureManagedEntries(t *testing.T) {
	input := "- `other.md`\n1. `conventions/database_migrations.md`\n"
	want := input + "- `coding_suggestions.md`\n"
	if got := ensureManagedEntries(input); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if got := ensureManagedEntries(want); got != want {
		t.Fatalf("not idempotent: %q", got)
	}
}
