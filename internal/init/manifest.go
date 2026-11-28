package init

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	intentpkg "foursight.dev/4sight/internal/intent"
)

// manifestOperation uses a hard link as independent evidence of the file we
// created. Its intent and evidence survive interruption until tracking succeeds.
var initialManifest = makeInitialManifest()

func makeInitialManifest() string {
	var body strings.Builder
	body.WriteString("- `coding_suggestions.md`\n")
	if err := fs.WalkDir(embedded, "assets/conventions", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			fmt.Fprintf(&body, "- `%s`\n", strings.TrimPrefix(path, "assets/"))
		}
		return nil
	}); err != nil {
		panic(err)
	}
	return body.String()
}

type manifestOperation struct{ metadata, state string }

func (m manifestOperation) paths() (string, string, string) {
	return filepath.Join(m.metadata, "extra_specs.md"), filepath.Join(m.metadata, ".4sight-extra-specs-intent"), filepath.Join(m.metadata, ".4sight-extra-specs-stage")
}
func (m manifestOperation) check() error {
	path, marker, stage := m.paths()
	file, ferr := os.Lstat(path)
	intent, ierr := os.Lstat(marker)
	evidence, eerr := os.Lstat(stage)
	for _, err := range []error{ferr, ierr, eerr} {
		if err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	if ierr == nil && !intent.Mode().IsRegular() {
		return fmt.Errorf("unsafe manifest intent %s; repair manually", marker)
	}
	if eerr == nil && !evidence.Mode().IsRegular() {
		return fmt.Errorf("unsafe manifest evidence %s; repair manually", stage)
	}
	if ierr == nil {
		body, err := os.ReadFile(marker)
		if err != nil || string(body) != "create extra_specs.md\n" {
			return fmt.Errorf("invalid manifest intent %s; repair manually", marker)
		}
	}
	if m.state == "live" {
		if ferr != nil || !file.Mode().IsRegular() {
			return fmt.Errorf("tracked manifest %s is missing or unsafe; restore it or resolve its deletion through the spec workflow", path)
		}
		if eerr == nil && (ierr != nil || !os.SameFile(file, evidence)) {
			return fmt.Errorf("ambiguous manifest evidence %s; repair manually", stage)
		}
		return nil
	}
	if m.state == "deleted" {
		return fmt.Errorf("tracked manifest %s is absent or deleted; restore it or resolve its deletion through the spec workflow", path)
	}
	if eerr == nil && ierr != nil {
		return fmt.Errorf("manifest evidence %s has no intent; repair manually", stage)
	}
	if ferr == nil {
		if ierr != nil {
			return fmt.Errorf("untracked manifest %s already exists; move the app-managed file aside before retrying", path)
		}
		if eerr != nil || !file.Mode().IsRegular() || !os.SameFile(file, evidence) {
			return fmt.Errorf("cannot establish ownership of manifest %s; repair manually", path)
		}
	}
	if eerr == nil {
		body, err := os.ReadFile(stage)
		if err != nil || string(body) != initialManifest {
			return fmt.Errorf("manifest evidence %s was modified; repair manually", stage)
		}
	}
	return nil
}
func (m manifestOperation) create() error {
	if m.state == "live" {
		return nil
	}
	path, marker, stage := m.paths()
	if _, err := os.Lstat(marker); os.IsNotExist(err) {
		if err := intentpkg.Write(marker, []byte("create extra_specs.md\n")); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if _, err := os.Lstat(stage); os.IsNotExist(err) {
		f, err := os.OpenFile(stage, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		if _, err := f.WriteString(initialManifest); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Sync(); err != nil {
			_ = f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		if err := intentpkg.SyncDirectory(m.metadata); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if _, err := os.Lstat(path); os.IsNotExist(err) {
		if err := os.Link(stage, path); err != nil {
			return fmt.Errorf("create manifest %s without replacing an existing file: %w", path, err)
		}
		if err := intentpkg.SyncDirectory(m.metadata); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	return m.check()
}
func (m manifestOperation) cleanup() error {
	_, marker, stage := m.paths()
	if _, err := os.Lstat(stage); err == nil {
		if err := intentpkg.Remove(stage); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if _, err := os.Lstat(marker); err == nil {
		return intentpkg.Remove(marker)
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}
