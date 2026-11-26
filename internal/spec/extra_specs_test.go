package spec

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtraSpecsDiscoveryAndMembershipRemoval(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "extra_specs.md"), "- `nested/audio.md`\n")
	writeFile(t, filepath.Join(root, "nested", "audio.md"), "audio\n")
	disk, err := listOnDiskCodeSpecs(root)
	if err != nil {
		t.Fatal(err)
	}
	if disk[specKey{dir: "nested", name: "audio.md"}] != "audio\n" {
		t.Fatal(disk)
	}
	writeFile(t, filepath.Join(root, "extra_specs.md"), "")
	disk, err = listOnDiskCodeSpecs(root)
	if err != nil {
		t.Fatal(err)
	}
	planned, err := planChangeImport(root, disk, []specDoc{{Name: "extra_specs.md", Body: "- `nested/audio.md`\n"}, {Dir: "nested", Name: "audio.md", Body: "audio\n"}})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range planned {
		if p.Path == "nested/audio.md" && p.Deleted {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing membership removal: %#v", planned)
	}
	if _, err := os.Stat(filepath.Join(root, "nested", "audio.md")); err != nil {
		t.Fatal(err)
	}
}

func TestExtraSpecsInvalid(t *testing.T) {
	for _, body := range []string{"plain", "- `../a.md`", "- `a.md`\n- `a.md`", "- `design.md`", "- `subcommands/x/assets/a.md`"} {
		if _, err := parseExtraSpecs(body); err == nil {
			t.Errorf("accepted %q", body)
		}
	}
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "extra_specs.md"), "- `missing.md`\n")
	if _, err := listOnDiskCodeSpecs(root); err == nil || !strings.Contains(err.Error(), "missing.md") {
		t.Fatalf("missing file: %v", err)
	}
}
