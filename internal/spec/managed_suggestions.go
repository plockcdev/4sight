package spec

import (
	"fmt"
	"path/filepath"
)

// ManagedSuggestions describes the two workspace bodies maintained by upgrade.
type ManagedSuggestions struct {
	Workspace                         string
	Manifest, Suggestions, Convention *string
}

// ManagedSuggestionsState reads the workspace without consulting disk.
func ManagedSuggestionsState(metadata string) (ManagedSuggestions, error) {
	st := newDoltStore(filepath.Join(metadata, "db"))
	var result ManagedSuggestions
	columns, err := st.queryCSV("SELECT table_name, column_name FROM information_schema.columns WHERE table_schema = 'spec' AND table_name IN ('files','bodies','current_changes')")
	if err != nil {
		return result, err
	}
	has := map[string]bool{}
	for _, row := range columns {
		if len(row) >= 2 {
			has[row[0]+"."+row[1]] = true
		}
	}
	if has["current_changes.workspace_change_id"] {
		result.Workspace, err = st.workspaceChangeID()
		if err != nil {
			return result, err
		}
	}
	if !has["bodies.state"] || !has["files.id"] {
		return result, nil
	}
	var docs []specDoc
	if has["files.dir_id"] {
		rows, e := st.queryCSV("SELECT d.path, f.name, b.body FROM spec.bodies b JOIN spec.files f ON f.id=b.file_id JOIN spec.dirs d ON d.id=f.dir_id WHERE b.state='workspace' AND ((d.path='' AND f.name IN ('extra_specs.md','coding_suggestions.md')) OR (d.path='conventions' AND f.name='database_migrations.md'))")
		if e != nil {
			return result, e
		}
		for _, row := range rows {
			if len(row) >= 3 {
				docs = append(docs, specDoc{Dir: row[0], Name: row[1], Body: row[2]})
			}
		}
	} else {
		docs, err = st.listWorkspaceBodies()
		if err != nil {
			return result, err
		}
	}
	for _, doc := range docs {
		if doc.Deleted {
			continue
		}
		body := doc.Body
		if doc.Dir == "conventions" && doc.Name == "database_migrations.md" {
			result.Convention = &body
			continue
		}
		if doc.Dir != "" {
			continue
		}
		switch doc.Name {
		case "extra_specs.md":
			result.Manifest = &body
		case "coding_suggestions.md":
			result.Suggestions = &body
		}
	}
	return result, nil
}

// TrackManagedSuggestions records only the two supplied bodies at the expected workspace.
func TrackManagedSuggestions(metadata, expectedParent, expectedID, manifestBody, suggestionsBody, conventionBody string) (string, error) {
	state, err := ManagedSuggestionsState(metadata)
	if err != nil {
		return "", err
	}
	if state.Workspace != expectedParent {
		return "", fmt.Errorf("workspace changed from %s to %s; repair or retry", expectedParent, state.Workspace)
	}
	st := newDoltStore(filepath.Join(metadata, "db"))
	var changes []plannedChange
	for _, item := range []struct {
		dir, name, body string
		old             *string
	}{{"", "extra_specs.md", manifestBody, state.Manifest}, {"", "coding_suggestions.md", suggestionsBody, state.Suggestions}, {"conventions", "database_migrations.md", conventionBody, state.Convention}} {
		body := normalizeTrackedBody(item.dir, item.name, item.body)
		old := ""
		if item.old != nil {
			old = normalizeTrackedBody(item.dir, item.name, *item.old)
			if old == body {
				continue
			}
		}
		path := specRelPath(item.dir, item.name)
		oldPath := path
		if item.old == nil {
			oldPath = "/dev/null"
		}
		add, del := lineChangeCounts(old, body)
		changes = append(changes, plannedChange{Dir: item.dir, Name: item.name, Path: path, Body: body, OldBody: old, Diff: unifiedDiffPaths(oldPath, path, old, body), Summary: fmt.Sprintf("+%d/-%d", add, del)})
	}
	if len(changes) == 0 {
		return "", nil
	}
	id, err := ManagedSuggestionsNextID(metadata)
	if err != nil {
		return "", err
	}
	if id != expectedID {
		return "", fmt.Errorf("expected change ID %s, next is %s; repair manually", expectedID, id)
	}
	if err = st.applyChangeImport(id, expectedParent, changes); err != nil {
		return "", err
	}
	return id, nil
}

// ManagedSuggestionsRecorded recognizes a completed targeted change after interruption.
func ManagedSuggestionsRecorded(metadata, parent, expectedID, manifestBody, suggestionsBody, conventionBody string) (string, bool, error) {
	state, err := ManagedSuggestionsState(metadata)
	if err != nil {
		return "", false, err
	}
	if state.Workspace != expectedID || state.Workspace == parent || state.Manifest == nil || state.Suggestions == nil || state.Convention == nil || normalizeTrackedBody("conventions", "database_migrations.md", *state.Convention) != normalizeTrackedBody("conventions", "database_migrations.md", conventionBody) || normalizeTrackedBody("", "extra_specs.md", *state.Manifest) != normalizeTrackedBody("", "extra_specs.md", manifestBody) || normalizeTrackedBody("", "coding_suggestions.md", *state.Suggestions) != normalizeTrackedBody("", "coding_suggestions.md", suggestionsBody) {
		return "", false, nil
	}
	st := newDoltStore(filepath.Join(metadata, "db"))
	rows, err := st.queryCSV("SELECT COUNT(*) FROM spec.changes_closure WHERE parent_id=" + sqlString(parent) + " AND child_id=" + sqlString(state.Workspace) + " AND depth=1")
	if err != nil {
		return "", false, err
	}
	if len(rows) != 1 || len(rows[0]) == 0 || rows[0][0] != "1" {
		return "", false, nil
	}
	rows, err = st.queryCSV("SELECT d.path, p.name FROM spec.file_changes fc JOIN spec.filepaths p ON p.id=fc.filepath_id JOIN spec.dirs d ON d.id=p.dir_id WHERE fc.change_id=" + sqlString(state.Workspace))
	if err != nil {
		return "", false, err
	}
	if len(rows) == 0 || len(rows) > 3 {
		return "", false, nil
	}
	for _, r := range rows {
		if len(r) < 2 {
			return "", false, nil
		}
		if r[0] == "" && (r[1] == "extra_specs.md" || r[1] == "coding_suggestions.md") || r[0] == "conventions" && r[1] == "database_migrations.md" {
			continue
		}
		return "", false, nil
	}
	return state.Workspace, true, nil
}

// ManagedSuggestionsNextID identifies the change to reserve in upgrade intent.
func ManagedSuggestionsNextID(metadata string) (string, error) {
	st := newDoltStore(filepath.Join(metadata, "db"))
	ids, err := st.changeIDs()
	if err != nil {
		return "", err
	}
	return nextChangeID(ids)
}
