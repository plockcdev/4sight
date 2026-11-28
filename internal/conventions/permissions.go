// Package conventions maintains permissions on 4sight-owned conventions.
package conventions

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WithWritable temporarily permits convention updates and restores restrictions.
// Callers serialize this operation with other project mutations.
func WithWritable(root string, update func() error) (err error) {
	if selfProject(root) {
		return update()
	}
	dir := filepath.Join(root, ".4sight", "conventions")
	if err := changeTree(dir, true); err != nil {
		if restore := changeTree(dir, false); restore != nil {
			return fmt.Errorf("%v; %w", err, restore)
		}
		return err
	}
	defer func() {
		if restore := changeTree(dir, false); restore != nil {
			if err != nil {
				err = fmt.Errorf("%v; %w", err, restore)
			} else {
				err = restore
			}
		}
	}()
	return update()
}

// Protect restores restrictions after creating conventions in a new project.
func Protect(root string) error {
	if selfProject(root) {
		return nil
	}
	return changeTree(filepath.Join(root, ".4sight", "conventions"), false)
}

func selfProject(root string) bool {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	remote := strings.TrimRight(strings.TrimSpace(string(out)), "/")
	if i := strings.LastIndexAny(remote, "/:"); i >= 0 {
		remote = remote[i+1:]
	}
	remote = strings.TrimSuffix(remote, ".git")
	return strings.EqualFold(filepath.Base(root), "4sight") && strings.EqualFold(remote, "4sight")
}

func changeTree(root string, writable bool) error {
	var paths []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if os.IsNotExist(walkErr) && path == root {
			return fs.SkipAll
		}
		if walkErr != nil {
			return walkErr
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("unsafe convention entry %s; remove or repair it", path)
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		return fmt.Errorf("inspect conventions %s: %w", root, err)
	}
	for _, path := range paths {
		info, err := os.Lstat(path)
		if err != nil {
			return fmt.Errorf("inspect convention %s: %w", path, err)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return fmt.Errorf("unsafe convention entry %s; remove or repair it", path)
		}
		mode := info.Mode().Perm()
		if writable {
			mode |= 0200
			if info.IsDir() {
				mode |= 0700
			}
		} else {
			mode &^= 0222
			mode |= 0444
			if info.IsDir() {
				mode |= 0111
			}
		}
		if err := os.Chmod(path, mode); err != nil {
			return fmt.Errorf("set convention permissions %s; repair permissions and retry: %w", path, err)
		}
	}
	return nil
}
