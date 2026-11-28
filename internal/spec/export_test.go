package spec

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExportWritesBodyToDisk(t *testing.T) {
	root := newMetadata(t)
	st := &fakeStore{specs: []importedSpec{
		{dir: "subcommands/spec", name: "design.md", body: "from db\n"},
	}}

	var out bytes.Buffer
	if err := runExport(root, []string{"spec", "design.md"}, st, &out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "subcommands", "spec", "design.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "from db\n" {
		t.Fatalf("file %q", got)
	}
	if !strings.Contains(out.String(), "wrote .4sight/subcommands/spec/design.md") {
		t.Fatalf("stdout %q", out.String())
	}
}

func TestMainSpecDiscoveryAndExport(t *testing.T) {
	root := newMetadata(t)
	path := filepath.Join(root, "main", "design.md")
	writeFile(t, path, "main design\n")
	docs, err := listOnDiskCodeSpecs(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := docs[specKey{dir: "main", name: "design.md"}]; got != "main design\n" {
		t.Fatalf("discovered main design %q", got)
	}
	st := &fakeStore{specs: []importedSpec{{dir: "main", name: "design.md", body: "stored design\n"}}}
	if err := runExport(root, []string{"main", "design.md"}, st, ioDiscard()); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil || string(got) != "stored design\n" {
		t.Fatalf("exported main design %q, error %v", got, err)
	}
}

func TestExportOverwritesExistingFile(t *testing.T) {
	root := newMetadata(t)
	path := filepath.Join(root, "coding.md")
	writeFile(t, path, "old disk\n")
	st := &fakeStore{specs: []importedSpec{
		{dir: "", name: "coding.md", body: "new db\n"},
	}}

	var out bytes.Buffer
	if err := runExport(root, []string{"coding.md"}, st, &out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "new db\n" {
		t.Fatalf("file %q", got)
	}
}

func TestExportFailsWhenMissingBody(t *testing.T) {
	root := newMetadata(t)
	err := runExport(root, []string{"spec", "cmd.md"}, &fakeStore{}, ioDiscard())
	if err == nil || !strings.Contains(err.Error(), "spec body .4sight/subcommands/spec/cmd.md is not in the database") {
		t.Fatalf("got %v", err)
	}
}

func ioDiscard() *bytes.Buffer {
	return &bytes.Buffer{}
}

func TestExportAdditionalSpecUsesTrackedManifest(t *testing.T) {
	root := newMetadata(t)
	st := &fakeStore{specs: []importedSpec{
		{dir: "", name: "extra_specs.md", body: "- `notes/format.md`\n"},
		{dir: "notes", name: "format.md", body: "tracked\n"},
		{dir: "notes", name: "other.md", body: "unregistered\n"},
	}}
	if err := runExport(root, []string{".4sight/notes/format.md"}, st, ioDiscard()); err != nil {
		t.Fatal(err)
	}
	if err := runExport(root, []string{".4sight/notes/other.md"}, st, ioDiscard()); err == nil {
		t.Fatal("exported an unregistered spec")
	}
	if err := runExport(root, []string{".4sight/../other.md"}, st, ioDiscard()); err == nil {
		t.Fatal("accepted a path outside .4sight")
	}
}

func TestExportConventionRestoresPermissions(t *testing.T) {
	root := newMetadata(t)
	dir := filepath.Join(root, "conventions")
	writeFile(t, filepath.Join(dir, "example.md"), "old\n")
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
	if err := os.Chmod(dir, 0555); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(dir, "example.md"), 0444); err != nil {
		t.Fatal(err)
	}
	st := &fakeStore{specs: []importedSpec{
		{dir: "", name: "extra_specs.md", body: "- `conventions/example.md`\n"},
		{dir: "conventions", name: "example.md", body: "updated\n"},
	}}
	if err := runExport(root, []string{".4sight/conventions/example.md"}, st, ioDiscard()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "example.md"))
	if err != nil || string(data) != "updated\n" {
		t.Fatalf("body %q: %v", data, err)
	}
	for _, path := range []string{dir, filepath.Join(dir, "example.md")} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0222 != 0 {
			t.Fatalf("writable %s: %v", path, info.Mode())
		}
	}
}
