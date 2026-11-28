package init

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"

	intentpkg "foursight.dev/4sight/internal/intent"
	"foursight.dev/4sight/internal/spec"
)

type upgradeFile struct {
	Old, New string
	Exists   bool
}
type suggestionsUpgrade struct {
	Parent, ChangeID string
	Files            map[string]upgradeFile
	Tracked          map[string]string
}

func normalizedSpec(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	lines := strings.Split(strings.TrimRight(s, "\r\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRightFunc(lines[i], unicode.IsSpace)
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
func regularContents(path string) (string, bool, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !info.Mode().IsRegular() {
		return "", false, fmt.Errorf("%s is not a regular file; repair manually", path)
	}
	b, err := os.ReadFile(path)
	return string(b), true, err
}
func suggestionsIntentPath(metadata string) string {
	return filepath.Join(metadata, ".4sight-suggestions-upgrade-intent")
}
func readSuggestionsIntent(metadata string) (*suggestionsUpgrade, error) {
	path := suggestionsIntentPath(metadata)
	body, exists, err := regularContents(path)
	if err != nil || !exists {
		return nil, err
	}
	var op suggestionsUpgrade
	if json.Unmarshal([]byte(body), &op) != nil || op.Parent == "" || op.ChangeID == "" || len(op.Files) == 0 || len(op.Tracked) == 0 {
		return nil, fmt.Errorf("invalid or obsolete upgrade intent %s; repair manually", path)
	}
	return &op, nil
}

var suggestionsEntry = regexp.MustCompile("^ {0,3}(?:[-*+]|[0-9]{1,9}[.)]) +`coding_suggestions\\.md`[ \t]*$")

func ensureSuggestionsEntry(body string) string {
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if suggestionsEntry.MatchString(line) {
			return body
		}
	}
	return appendManifest(body, "coding_suggestions.md")
}
func appendManifest(body, path string) string {
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return body + "- `" + path + "`\n"
}
func hasManifestEntry(body, path string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		m := regexp.MustCompile("^ {0,3}(?:[-*+]|[0-9]{1,9}[.)]) +`([^`]+)`[ \t]*$").FindStringSubmatch(line)
		if len(m) == 2 && m[1] == path {
			return true
		}
	}
	return false
}

// Kept for callers that need to construct a newly initialized manifest.
func ensureManagedEntries(body string) string {
	body = ensureSuggestionsEntry(body)
	if !hasManifestEntry(body, "conventions/database_migrations.md") {
		body = appendManifest(body, "conventions/database_migrations.md")
	}
	return body
}
func writeUpgradeFile(path, body string) error {
	dir := filepath.Dir(path)
	mode := os.FileMode(0644)
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s is not a regular file; repair manually", path)
		}
		mode = info.Mode().Perm()
	} else if !os.IsNotExist(err) {
		return err
	}
	f, err := os.CreateTemp(dir, ".4sight-upgrade-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer func() { _ = os.Remove(name) }()
	if err = f.Chmod(mode); err == nil {
		_, err = f.WriteString(body)
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	return intentpkg.SyncDirectory(dir)
}
func conventionAssets() (map[string]string, error) {
	assets := map[string]string{}
	err := fs.WalkDir(embedded, "assets/conventions", func(path string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		if !e.Type().IsRegular() {
			return fmt.Errorf("unsafe convention asset %s", path)
		}
		b, err := embedded.ReadFile(path)
		if err != nil {
			return err
		}
		assets[strings.TrimPrefix(path, "assets/")] = string(b)
		return nil
	})
	return assets, err
}
func checkUpgradeFiles(metadata string, op *suggestionsUpgrade) error {
	assets, err := conventionAssets()
	if err != nil {
		return err
	}
	suggestions, err := embedded.ReadFile("assets/coding_suggestions.md")
	if err != nil {
		return err
	}
	assets["coding_suggestions.md"] = string(suggestions)
	if len(op.Files) != len(assets)+1 {
		return fmt.Errorf("upgrade intent has unexpected files; repair manually")
	}
	for path, file := range op.Files {
		if path != "extra_specs.md" {
			if asset, ok := assets[path]; !ok || asset != file.New {
				return fmt.Errorf("upgrade intent does not match embedded asset %s; repair manually", path)
			}
		}
		body, exists, err := regularContents(filepath.Join(metadata, filepath.FromSlash(path)))
		if err != nil {
			return err
		}
		if (!exists && file.Exists) || (exists && body != file.Old && body != file.New) {
			return fmt.Errorf("%s differs from upgrade intent; repair manually", path)
		}
	}
	manifest, ok := op.Files["extra_specs.md"]
	if !ok || op.Tracked["extra_specs.md"] != manifest.New || op.Tracked["coding_suggestions.md"] != string(suggestions) {
		return fmt.Errorf("invalid upgrade intent; repair manually")
	}
	for path, body := range op.Tracked {
		file, ok := op.Files[path]
		if !ok || file.New != body || (strings.HasPrefix(path, "conventions/") && !hasManifestEntry(manifest.New, path)) {
			return fmt.Errorf("invalid tracked upgrade intent for %s; repair manually", path)
		}
	}
	for path := range assets {
		if strings.HasPrefix(path, "conventions/") && hasManifestEntry(manifest.New, path) {
			if op.Tracked[path] != assets[path] {
				return fmt.Errorf("upgrade intent omits registered convention %s; repair manually", path)
			}
		}
	}
	return nil
}
func checkSuggestionsBeforeUpgrade(metadata string) error {
	op, err := readSuggestionsIntent(metadata)
	if err != nil {
		return err
	}
	state, err := spec.ManagedSuggestionsState(metadata)
	if err != nil {
		return err
	}
	if op != nil {
		return checkUpgradeFiles(metadata, op)
	}
	body, exists, err := regularContents(filepath.Join(metadata, "extra_specs.md"))
	if err != nil {
		return err
	}
	if state.Manifest != nil && (!exists || normalizedSpec(body) != normalizedSpec(*state.Manifest)) {
		return fmt.Errorf("tracked manifest %s has unimported edits or is missing; import or restore it before upgrading", filepath.Join(metadata, "extra_specs.md"))
	}
	return nil
}
func updateManagedSuggestions(metadata string) (string, error) {
	op, err := readSuggestionsIntent(metadata)
	if err != nil {
		return "", err
	}
	state, err := spec.ManagedSuggestionsState(metadata)
	if err != nil {
		return "", err
	}
	if op == nil {
		manifest, exists, err := regularContents(filepath.Join(metadata, "extra_specs.md"))
		if err != nil || !exists {
			return "", fmt.Errorf("manifest unavailable: %v", err)
		}
		assets, err := conventionAssets()
		if err != nil {
			return "", err
		}
		suggestions, err := embedded.ReadFile("assets/coding_suggestions.md")
		if err != nil {
			return "", err
		}
		assets["coding_suggestions.md"] = string(suggestions)
		files := map[string]upgradeFile{}
		tracked := map[string]string{}
		nextManifest := ensureSuggestionsEntry(manifest)
		paths := make([]string, 0, len(assets))
		for p := range assets {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		for _, path := range paths {
			old, exists, err := regularContents(filepath.Join(metadata, filepath.FromSlash(path)))
			if err != nil {
				return "", err
			}
			files[path] = upgradeFile{Old: old, New: assets[path], Exists: exists}
			registered := path == "coding_suggestions.md" || hasManifestEntry(nextManifest, path)
			if !registered {
				prior, err := spec.ConventionRegistrationHistory(metadata, path)
				if err != nil {
					return "", err
				}
				if !prior {
					if exists {
						return "", fmt.Errorf("existing unregistered convention %s has ambiguous ownership; repair manually", path)
					}
					nextManifest = appendManifest(nextManifest, path)
					registered = true
				}
			}
			if registered {
				tracked[path] = assets[path]
			}
		}
		files["extra_specs.md"] = upgradeFile{Old: manifest, New: nextManifest, Exists: true}
		tracked["extra_specs.md"] = nextManifest
		id, err := spec.ManagedSuggestionsNextID(metadata)
		if err != nil {
			return "", err
		}
		op = &suggestionsUpgrade{Parent: state.Workspace, ChangeID: id, Files: files, Tracked: tracked}
		body, err := json.Marshal(op)
		if err != nil {
			return "", err
		}
		if err := intentpkg.Write(suggestionsIntentPath(metadata), body); err != nil {
			return "", err
		}
	}
	if err := checkUpgradeFiles(metadata, op); err != nil {
		return "", err
	}
	if state.Workspace != op.Parent {
		ok, err := spec.ManagedConventionBodiesRecorded(metadata, op.Parent, op.ChangeID, op.Tracked)
		if err != nil {
			return "", err
		}
		if !ok {
			return "", fmt.Errorf("upgrade outcome cannot be reconciled; repair manually")
		}
		for path, file := range op.Files {
			body, exists, err := regularContents(filepath.Join(metadata, filepath.FromSlash(path)))
			if err != nil || !exists || body != file.New {
				return "", fmt.Errorf("upgrade outcome for %s cannot be reconciled; repair manually", path)
			}
		}
		if err := intentpkg.Remove(suggestionsIntentPath(metadata)); err != nil {
			return "", err
		}
		return op.ChangeID, nil
	}
	paths := make([]string, 0, len(op.Files))
	for p := range op.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, path := range paths {
		file := op.Files[path]
		body, exists, err := regularContents(filepath.Join(metadata, filepath.FromSlash(path)))
		if err != nil {
			return "", err
		}
		if !exists || body != file.New {
			target := filepath.Join(metadata, filepath.FromSlash(path))
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return "", err
			}
			if err := writeUpgradeFile(target, file.New); err != nil {
				return "", err
			}
		}
	}
	id, err := spec.TrackManagedConventionBodies(metadata, op.Parent, op.ChangeID, op.Tracked)
	if err != nil {
		return "", err
	}
	if err := intentpkg.Remove(suggestionsIntentPath(metadata)); err != nil {
		return "", err
	}
	return id, nil
}
