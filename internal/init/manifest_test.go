package init

import (
	"os"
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
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.check(); err == nil {
		t.Fatal("modified untracked manifest accepted")
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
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
