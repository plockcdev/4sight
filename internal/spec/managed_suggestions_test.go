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
