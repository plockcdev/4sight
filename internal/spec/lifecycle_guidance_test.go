package spec

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplicationLifecycleGuidanceInPrompts(t *testing.T) {
	root := newMetadata(t)
	store := setupChangeImportDB(t, root)
	var out, stderr bytes.Buffer
	if err := runChangeRequest(store, "Add a database", &out); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runChangeAuthorPrompt(root, store, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"database migration convention", "explicit exclusion", "registration alone does not make them applicable", "put project-specific overrides in .4sight/coding.md", "remove their manifest entry"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("author prompt missing %q", want)
		}
	}
	writeFile(t, filepath.Join(root, "coding.md"), "changed\n")
	out.Reset()
	if err := runChangeImport(root, store, &out, &stderr); err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := runChangeReviewPrompt(root, store, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"database migration convention", "established alternative", "explicit exclusion of migration support", "registration alone does not make them applicable", "put project-specific overrides in .4sight/coding.md", "remove their manifest entry"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("review prompt missing %q", want)
		}
	}
}
