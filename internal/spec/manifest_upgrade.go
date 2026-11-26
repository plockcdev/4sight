package spec

import (
	"fmt"
	"path/filepath"
)

// ManifestState reports whether the manifest is live, deleted, or never tracked
// at the workspace pointer.
func ManifestState(metadataRoot string) (string, error) {
	st := newDoltStore(filepath.Join(metadataRoot, "db"))
	columns, err := st.queryCSV("SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = 'spec' AND table_name IN ('files', 'bodies')")
	if err != nil {
		return "", err
	}
	has := make(map[string]bool)
	for _, row := range columns {
		if len(row) >= 2 {
			has[row[0]+"."+row[1]] = true
		}
	}
	if !has["files.id"] {
		return "never", nil
	}
	if has["files.dir_id"] {
		rows, err := st.queryCSV("SELECT f.id FROM spec.files f JOIN spec.dirs d ON d.id = f.dir_id WHERE d.path = '' AND f.name = 'extra_specs.md'")
		if err != nil {
			return "", err
		}
		if len(rows) == 0 {
			return "never", nil
		}
		if !has["bodies.state"] {
			return "", fmt.Errorf("legacy manifest tracking is ambiguous; reconcile it before upgrading")
		}
		rows, err = st.queryCSV("SELECT b.body FROM spec.bodies b JOIN spec.files f ON f.id = b.file_id JOIN spec.dirs d ON d.id = f.dir_id WHERE d.path = '' AND f.name = 'extra_specs.md' AND b.state = 'workspace'")
		if err != nil {
			return "", err
		}
		if len(rows) == 0 {
			return "never", nil
		}
		if len(rows[0]) == 0 || rows[0][0] == "" {
			return "deleted", nil
		}
		return "live", nil
	}
	docs, err := st.listWorkspaceBodies()
	if err != nil {
		return "", err
	}
	state := "never"
	for _, doc := range docs {
		if doc.Dir == "" && doc.Name == "extra_specs.md" {
			if !doc.Deleted {
				return "live", nil
			}
			state = "deleted"
		}
	}
	return state, nil
}

// TrackEmptyManifest records only the newly created manifest in the workspace.
func TrackEmptyManifest(metadataRoot string) (string, error) {
	st := newDoltStore(filepath.Join(metadataRoot, "db"))
	state, err := ManifestState(metadataRoot)
	if err != nil {
		return "", err
	}
	if state != "never" {
		return "", fmt.Errorf("manifest is already tracked (%s)", state)
	}
	parent, err := st.workspaceChangeID()
	if err != nil {
		return "", err
	}
	ids, err := st.changeIDs()
	if err != nil {
		return "", err
	}
	id, err := nextChangeID(ids)
	if err != nil {
		return "", err
	}
	file := plannedChange{Name: "extra_specs.md", Path: ".4sight/extra_specs.md", Summary: "+0/-0"}
	if err := st.applyChangeImport(id, parent, []plannedChange{file}); err != nil {
		return "", err
	}
	return id, nil
}
