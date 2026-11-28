package init

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	intentpkg "foursight.dev/4sight/internal/intent"
	"foursight.dev/4sight/internal/spec"
)

// suggestionsUpgrade records both the expected starting files and the intended
// result before changing either file. The workspace parent guards the import.
type suggestionsUpgrade struct {
	Parent, ChangeID               string
	ManifestOld, ManifestNew       string
	SuggestionsOld, SuggestionsNew string
	SuggestionsExists              bool
	ConventionOld, ConventionNew   string
	ConventionExists               bool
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
	if json.Unmarshal([]byte(body), &op) != nil || op.Parent == "" || op.ChangeID == "" || op.ManifestNew == "" || op.SuggestionsNew == "" {
		return nil, fmt.Errorf("invalid upgrade intent %s; repair manually", path)
	}
	return &op, nil
}

// checkSuggestionsBeforeUpgrade must run before any upgrade mutation and again
// under the upgrade lock. An existing intent is validated during recovery.
func checkSuggestionsBeforeUpgrade(metadata string) error {
	op, err := readSuggestionsIntent(metadata)
	if err != nil {
		return err
	}
	state, err := spec.ManagedSuggestionsState(metadata)
	if err != nil {
		return err
	}
	path := filepath.Join(metadata, "extra_specs.md")
	body, exists, err := regularContents(path)
	if err != nil {
		return err
	}
	if op != nil {
		asset, err := embedded.ReadFile("assets/coding_suggestions.md")
		if err != nil {
			return err
		}
		if op.SuggestionsNew != string(asset) || op.ManifestNew != ensureManagedEntries(op.ManifestOld) {
			return fmt.Errorf("upgrade intent does not match this binary or manifest; repair manually")
		}
		if !exists || (body != op.ManifestOld && body != op.ManifestNew) {
			return fmt.Errorf("manifest %s does not match upgrade intent; repair manually", path)
		}
		suggestions, exists, err := regularContents(filepath.Join(metadata, "coding_suggestions.md"))
		if err != nil {
			return err
		}
		if (!exists && op.SuggestionsExists) || (exists && suggestions != op.SuggestionsOld && suggestions != op.SuggestionsNew) {
			return fmt.Errorf("coding suggestions differ from upgrade intent; repair manually")
		}
		convention, conventionExists, err := regularContents(filepath.Join(metadata, "conventions", "database_migrations.md"))
		if err != nil {
			return err
		}
		assetConvention, err := embedded.ReadFile("assets/conventions/database_migrations.md")
		if err != nil {
			return err
		}
		if op.ConventionNew != string(assetConvention) || (!conventionExists && op.ConventionExists) || (conventionExists && convention != op.ConventionOld && convention != op.ConventionNew) {
			return fmt.Errorf("migration convention differs from upgrade intent; repair manually")
		}
		if state.Workspace != op.Parent {
			_, ok, err := spec.ManagedSuggestionsRecorded(metadata, op.Parent, op.ChangeID, op.ManifestNew, op.SuggestionsNew, op.ConventionNew)
			if err != nil {
				return err
			}
			if !ok || body != op.ManifestNew || !exists || suggestions != op.SuggestionsNew || !conventionExists || convention != op.ConventionNew {
				return fmt.Errorf("upgrade outcome cannot be reconciled; repair manually")
			}
		}
		return nil
	}
	if state.Manifest != nil && (!exists || normalizedSpec(body) != normalizedSpec(*state.Manifest)) {
		return fmt.Errorf("tracked manifest %s has unimported edits or is missing; import or restore it before upgrading", path)
	}
	return nil
}

var suggestionsEntry = regexp.MustCompile("^ {0,3}(?:[-*+]|[0-9]{1,9}[.)]) +`coding_suggestions\\.md`[ \t]*$")

func ensureSuggestionsEntry(body string) string {
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if suggestionsEntry.MatchString(line) {
			return body
		}
	}
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return body + "- `coding_suggestions.md`\n"
}

func ensureManagedEntries(body string) string {
	body = ensureSuggestionsEntry(body)
	entry := regexp.MustCompile("^ {0,3}(?:[-*+]|[0-9]{1,9}[.)]) +`conventions/database_migrations\\.md`[ \t]*$")
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if entry.MatchString(line) {
			return body
		}
	}
	if body != "" && !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	return body + "- `conventions/database_migrations.md`\n"
}

func writeUpgradeFile(path, body string) error {
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".4sight-upgrade-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer func() { _ = os.Remove(name) }()
	if err = f.Chmod(0644); err == nil {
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

func updateManagedSuggestions(metadata string) (string, error) {
	op, err := readSuggestionsIntent(metadata)
	if err != nil {
		return "", err
	}
	state, err := spec.ManagedSuggestionsState(metadata)
	if err != nil {
		return "", err
	}
	manifestPath := filepath.Join(metadata, "extra_specs.md")
	suggestionsPath := filepath.Join(metadata, "coding_suggestions.md")
	conventionPath := filepath.Join(metadata, "conventions", "database_migrations.md")
	if op == nil {
		manifest, exists, err := regularContents(manifestPath)
		if err != nil || !exists {
			return "", fmt.Errorf("manifest unavailable: %w", err)
		}
		suggestions, suggestionsExists, err := regularContents(suggestionsPath)
		if err != nil {
			return "", err
		}
		asset, err := embedded.ReadFile("assets/coding_suggestions.md")
		if err != nil {
			return "", err
		}
		convention, conventionExists, err := regularContents(conventionPath)
		if err != nil {
			return "", err
		}
		conventionAsset, err := embedded.ReadFile("assets/conventions/database_migrations.md")
		if err != nil {
			return "", err
		}
		changeID, err := spec.ManagedSuggestionsNextID(metadata)
		if err != nil {
			return "", err
		}
		op = &suggestionsUpgrade{Parent: state.Workspace, ChangeID: changeID, ManifestOld: manifest, ManifestNew: ensureManagedEntries(manifest), SuggestionsOld: suggestions, SuggestionsNew: string(asset), SuggestionsExists: suggestionsExists, ConventionOld: convention, ConventionNew: string(conventionAsset), ConventionExists: conventionExists}
		body, err := json.Marshal(op)
		if err != nil {
			return "", err
		}
		if err := intentpkg.Write(suggestionsIntentPath(metadata), body); err != nil {
			return "", err
		}
	}
	// Refuse unexpected edits, even on retry. Missing suggestions is only an
	// expected starting state when it was absent when the intent was created.
	manifest, exists, err := regularContents(manifestPath)
	if err != nil {
		return "", err
	}
	if !exists || (manifest != op.ManifestOld && manifest != op.ManifestNew) {
		return "", fmt.Errorf("manifest differs from upgrade intent; repair manually")
	}
	suggestions, exists, err := regularContents(suggestionsPath)
	if err != nil {
		return "", err
	}
	if (!exists && op.SuggestionsExists) || (exists && suggestions != op.SuggestionsOld && suggestions != op.SuggestionsNew) {
		return "", fmt.Errorf("coding suggestions differ from upgrade intent; repair manually")
	}
	convention, conventionExists, err := regularContents(conventionPath)
	if err != nil {
		return "", err
	}
	if (!conventionExists && op.ConventionExists) || (conventionExists && convention != op.ConventionOld && convention != op.ConventionNew) {
		return "", fmt.Errorf("migration convention differs from upgrade intent; repair manually")
	}
	if state.Workspace != op.Parent {
		id, ok, err := spec.ManagedSuggestionsRecorded(metadata, op.Parent, op.ChangeID, op.ManifestNew, op.SuggestionsNew, op.ConventionNew)
		if err != nil {
			return "", err
		}
		if !ok || manifest != op.ManifestNew || !exists || suggestions != op.SuggestionsNew || !conventionExists || convention != op.ConventionNew {
			return "", fmt.Errorf("upgrade outcome cannot be reconciled; repair manually")
		}
		if err := intentpkg.Remove(suggestionsIntentPath(metadata)); err != nil {
			return "", err
		}
		return id, nil
	}
	if manifest != op.ManifestNew {
		if err := writeUpgradeFile(manifestPath, op.ManifestNew); err != nil {
			return "", err
		}
	}
	if !exists || !bytes.Equal([]byte(suggestions), []byte(op.SuggestionsNew)) {
		if err := writeUpgradeFile(suggestionsPath, op.SuggestionsNew); err != nil {
			return "", err
		}
	}
	if !conventionExists || convention != op.ConventionNew {
		if err := os.MkdirAll(filepath.Dir(conventionPath), 0755); err != nil {
			return "", err
		}
		if err := writeUpgradeFile(conventionPath, op.ConventionNew); err != nil {
			return "", err
		}
	}
	id, err := spec.TrackManagedSuggestions(metadata, op.Parent, op.ChangeID, op.ManifestNew, op.SuggestionsNew, op.ConventionNew)
	if err != nil {
		return "", err
	}
	if err := intentpkg.Remove(suggestionsIntentPath(metadata)); err != nil {
		return "", err
	}
	return id, nil
}
