package init

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManifestCreationAndRecovery(t *testing.T) {
	dir := t.TempDir()
	m := manifestOperation{metadata: dir, state: "never"}
	if err := m.check(); err != nil {
		t.Fatal(err)
	}
	if err := m.create(); err != nil {
		t.Fatal(err)
	}
	if err := m.check(); err != nil {
		t.Fatalf("retry: %v", err)
	}
	path, marker, stage := m.paths()
	body, err := os.ReadFile(path)
	if err != nil || string(body) != initialManifest {
		t.Fatalf("manifest body = %q, err = %v", body, err)
	}
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.check(); err == nil {
		t.Fatal("modified untracked manifest accepted")
	}
	if err := os.WriteFile(path, []byte(initialManifest), 0600); err != nil {
		t.Fatal(err)
	}
	m.state = "live"
	if err := m.check(); err != nil {
		t.Fatal(err)
	}
	if err := m.cleanup(); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{marker, stage} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("evidence remains: %s (%v)", p, err)
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}

func TestManifestRejectsUntrackedAndAmbiguousFiles(t *testing.T) {
	dir := t.TempDir()
	m := manifestOperation{metadata: dir, state: "never"}
	path, _, _ := m.paths()
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.check(); err == nil {
		t.Fatal("pre-existing manifest accepted")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := m.create(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.check(); err == nil {
		t.Fatal("replacement manifest accepted")
	}
	m.state = "deleted"
	if err := m.check(); err == nil {
		t.Fatal("deleted manifest accepted")
	}
}

func TestManagedFilesCanLeaveSuggestionsToUpgrade(t *testing.T) {
	root := t.TempDir()
	metadata := filepath.Join(root, ".4sight")
	if err := os.MkdirAll(metadata, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(metadata, "coding_suggestions.md")
	if err := os.WriteFile(path, []byte("preserve\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := setupManagedFilesWithSuggestions(root, metadata, embedded, false); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil || string(body) != "preserve\n" {
		t.Fatalf("suggestions changed: %q %v", body, err)
	}
}
