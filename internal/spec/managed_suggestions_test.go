package spec

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManagedSuggestionsTargetedChangeAndRetry(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "db"), 0755); err != nil {
		t.Fatal(err)
	}
	store := setupChangeImportDB(t, root)
	seedWorkspaceBody(t, store, "", "design.md", "unrelated\n")
	state, err := ManagedSuggestionsState(root)
	if err != nil {
		t.Fatal(err)
	}
	manifest := "- `coding_suggestions.md`\n"
	suggestions := "suggestions\n"
	expected, err := ManagedSuggestionsNextID(root)
	if err != nil {
		t.Fatal(err)
	}
	id, err := TrackManagedSuggestions(root, state.Workspace, expected, manifest, suggestions, "convention\n")
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("missing change")
	}
	got, ok, err := ManagedSuggestionsRecorded(root, state.Workspace, expected, manifest, suggestions, "convention\n")
	if err != nil || !ok || got != id {
		t.Fatalf("recorded: %q %v %v", got, ok, err)
	}
	next, err := ManagedSuggestionsState(root)
	if err != nil {
		t.Fatal(err)
	}
	if next.Manifest == nil || *next.Manifest != manifest || next.Suggestions == nil || *next.Suggestions != suggestions || next.Convention == nil || *next.Convention != "convention\n" {
		t.Fatalf("bodies: %#v", next)
	}
	if _, err := TrackManagedSuggestions(root, state.Workspace, expected, manifest, suggestions, "convention\n"); err == nil {
		t.Fatal("accepted stale parent")
	}
	noop, err := TrackManagedSuggestions(root, id, expected, manifest, suggestions, "convention\n")
	if err != nil || noop != "" {
		t.Fatalf("no-op: %q %v", noop, err)
	}
}

func TestManagedConventionBodiesAndRegistrationHistory(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "db"), 0755); err != nil {
		t.Fatal(err)
	}
	store := setupChangeImportDB(t, root)
	seedWorkspaceBody(t, store, "", "design.md", "unrelated\n")
	state, err := ManagedSuggestionsState(root)
	if err != nil {
		t.Fatal(err)
	}
	id, err := ManagedSuggestionsNextID(root)
	if err != nil {
		t.Fatal(err)
	}
	bodies := map[string]string{"extra_specs.md": "- `conventions/database.md`\n- `conventions/database_migrations.md`\n", "coding_suggestions.md": "suggestions\n", "conventions/database.md": "database\n", "conventions/database_migrations.md": "migrations\n"}
	if got, err := TrackManagedConventionBodies(root, state.Workspace, id, bodies); err != nil || got != id {
		t.Fatalf("track %q: %v", got, err)
	}
	if ok, err := ManagedConventionBodiesRecorded(root, state.Workspace, id, bodies); err != nil || !ok {
		t.Fatalf("recorded %v: %v", ok, err)
	}
	history, err := ConventionRegistrationHistory(root, "conventions/database.md")
	if err != nil || !history {
		t.Fatalf("history %v: %v", history, err)
	}
	next, err := ManagedSuggestionsNextID(root)
	if err != nil {
		t.Fatal(err)
	}
	delete(bodies, "conventions/database.md")
	bodies["extra_specs.md"] = "- `conventions/database_migrations.md`\n"
	if got, err := TrackManagedConventionBodies(root, id, next, bodies); err != nil || got != next {
		t.Fatalf("remove registration %q: %v", got, err)
	}
	history, err = ConventionRegistrationHistory(root, "conventions/database.md")
	if err != nil || !history {
		t.Fatalf("removed registration history %v: %v", history, err)
	}
	if ok, err := ManagedConventionBodiesRecorded(root, state.Workspace, id, bodies); err != nil || ok {
		t.Fatalf("accepted unrelated workspace %v: %v", ok, err)
	}
}
