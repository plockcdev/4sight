package spec

import (
	"fmt"
	"path/filepath"
	"sort"
)

// ManagedConventionBodies returns live workspace bodies for the supplied paths.
func ManagedConventionBodies(metadata string, paths []string) (map[string]string, error) {
	st := newDoltStore(filepath.Join(metadata, "db"))
	docs, err := st.listWorkspaceBodies()
	if err != nil {
		return nil, err
	}
	wanted := make(map[string]bool, len(paths))
	for _, path := range paths {
		wanted[path] = true
	}
	out := make(map[string]string)
	for _, doc := range docs {
		path := specRelPath(doc.Dir, doc.Name)
		if wanted[path] && !doc.Deleted {
			out[path] = doc.Body
		}
	}
	return out, nil
}

// TrackManagedConventionBodies writes precisely the provided managed bodies in
// a single change, guarded by the workspace parent and reserved change ID.
func TrackManagedConventionBodies(metadata, parent, expectedID string, bodies map[string]string) (string, error) {
	st := newDoltStore(filepath.Join(metadata, "db"))
	workspace, err := st.workspaceChangeID()
	if err != nil {
		return "", err
	}
	if workspace != parent {
		return "", fmt.Errorf("workspace changed from %s to %s; repair or retry", parent, workspace)
	}
	paths := make([]string, 0, len(bodies))
	for path := range bodies {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	current, err := ManagedConventionBodies(metadata, paths)
	if err != nil {
		return "", err
	}
	var changes []plannedChange
	for _, path := range paths {
		dir, name := splitSpecRelPath(path)
		body := normalizeTrackedBody(dir, name, bodies[path])
		old, exists := current[path]
		old = normalizeTrackedBody(dir, name, old)
		if exists && old == body {
			continue
		}
		oldPath := path
		if !exists {
			oldPath = "/dev/null"
		}
		add, del := lineChangeCounts(old, body)
		changes = append(changes, plannedChange{Dir: dir, Name: name, Path: path, Body: body, OldBody: old, Diff: unifiedDiffPaths(oldPath, path, old, body), Summary: fmt.Sprintf("+%d/-%d", add, del)})
	}
	if len(changes) == 0 {
		return "", nil
	}
	next, err := ManagedSuggestionsNextID(metadata)
	if err != nil {
		return "", err
	}
	if next != expectedID {
		return "", fmt.Errorf("expected change ID %s, next is %s; repair manually", expectedID, next)
	}
	if err := st.applyChangeImport(expectedID, parent, changes); err != nil {
		return "", err
	}
	return expectedID, nil
}

// ManagedConventionBodiesRecorded verifies the complete targeted change after a retry.
func ManagedConventionBodiesRecorded(metadata, parent, expectedID string, bodies map[string]string) (bool, error) {
	st := newDoltStore(filepath.Join(metadata, "db"))
	workspace, err := st.workspaceChangeID()
	if err != nil {
		return false, err
	}
	if workspace != expectedID || parent == workspace {
		return false, nil
	}
	rows, err := st.queryCSV("SELECT COUNT(*) FROM spec.changes_closure WHERE parent_id=" + sqlString(parent) + " AND child_id=" + sqlString(workspace) + " AND depth=1")
	if err != nil {
		return false, err
	}
	if len(rows) != 1 || len(rows[0]) != 1 || rows[0][0] != "1" {
		return false, nil
	}
	paths := make([]string, 0, len(bodies))
	for path := range bodies {
		paths = append(paths, path)
	}
	current, err := ManagedConventionBodies(metadata, paths)
	if err != nil {
		return false, err
	}
	for path, body := range bodies {
		dir, name := splitSpecRelPath(path)
		got, ok := current[path]
		if !ok || normalizeTrackedBody(dir, name, got) != normalizeTrackedBody(dir, name, body) {
			return false, nil
		}
	}
	rows, err = st.queryCSV("SELECT d.path,p.name FROM spec.file_changes fc JOIN spec.filepaths p ON p.id=fc.filepath_id JOIN spec.dirs d ON d.id=p.dir_id WHERE fc.change_id=" + sqlString(workspace))
	if err != nil {
		return false, err
	}
	if len(rows) == 0 {
		return false, nil
	}
	for _, row := range rows {
		if len(row) != 2 {
			return false, nil
		}
		if _, ok := bodies[specRelPath(row[0], row[1])]; !ok {
			return false, nil
		}
	}
	return true, nil
}
