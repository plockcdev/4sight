package conventions

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWithWritableRestoresPermissionsAfterFailure(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".4sight", "conventions")
	t.Cleanup(func() { _ = os.Chmod(dir, 0755) })
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "test.md")
	if err := os.WriteFile(path, []byte("old"), 0751); err != nil {
		t.Fatal(err)
	}
	if err := Protect(root); err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("failed update")
	err := WithWritable(root, func() error {
		if err := os.WriteFile(path, []byte("new"), 0644); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("got %v", err)
	}
	for _, p := range []string{dir, path} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0222 != 0 {
			t.Fatalf("%s is writable: %v", p, info.Mode())
		}
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm()&0111 != 0111&0751 {
		t.Fatalf("lost executable bits: %v", info.Mode())
	}
}

func TestRejectsSymlinkWithoutChangingTarget(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".4sight", "conventions")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "target")
	if err := os.WriteFile(target, []byte("safe"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	if err := Protect(root); err == nil {
		t.Fatal("accepted symlink")
	}
	info, err := os.Stat(target)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("changed target: %v", info.Mode())
	}
}
