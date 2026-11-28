package spec

import (
	"bytes"
	"fmt"
	"path/filepath"
	"slices"
)

// ConventionRegistrationHistory reports whether a path appeared in any
// manifest on the current workspace ancestry. It fails closed if history
// cannot be reconstructed.
func ConventionRegistrationHistory(metadata, path string) (bool, error) {
	s := newDoltStore(filepath.Join(metadata, "db"))
	workspace, err := s.workspaceChangeID()
	if err != nil {
		return false, err
	}
	rows, err := s.queryCSV("SELECT fc.change_id FROM spec.file_changes fc JOIN spec.filepaths p ON p.id=fc.filepath_id JOIN spec.dirs d ON d.id=p.dir_id JOIN spec.changes_closure a ON a.child_id=" + sqlString(workspace) + " AND a.parent_id=fc.change_id WHERE d.path='' AND p.name='extra_specs.md' ORDER BY a.depth DESC")
	if err != nil {
		return false, err
	}
	for _, row := range rows {
		if len(row) != 1 {
			return false, fmt.Errorf("invalid manifest history; repair manually")
		}
		var body bytes.Buffer
		if err := s.writeChangeBody(row[0], "", "extra_specs.md", &body); err != nil {
			return false, err
		}
		entries, err := parseExtraSpecs(body.String())
		if err != nil {
			return false, fmt.Errorf("manifest history at %s: %w; repair manually", row[0], err)
		}
		if slices.Contains(entries, path) {
			return true, nil
		}
	}
	return false, nil
}
