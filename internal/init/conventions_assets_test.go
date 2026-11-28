package init

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedConventionsMatchSourcesAndManifest(t *testing.T) {
	err := fs.WalkDir(embedded, "assets/conventions", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel := strings.TrimPrefix(path, "assets/")
		got, err := fs.ReadFile(embedded, path)
		if err != nil {
			return err
		}
		want, err := os.ReadFile(filepath.Join("../..", ".4sight", filepath.FromSlash(rel)))
		if err != nil {
			return err
		}
		if string(got) != string(want) {
			t.Errorf("embedded %s differs from source", rel)
		}
		if !strings.Contains(initialManifest, "- `"+rel+"`\n") {
			t.Errorf("manifest omits %s", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
