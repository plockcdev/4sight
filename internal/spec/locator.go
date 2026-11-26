package spec

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// resolveLocator distinguishes project-relative extra-spec paths from command locators.
func resolveLocator(loc []string) (dir, name string, extra bool, err error) {
	if len(loc) == 1 && strings.HasPrefix(loc[0], ".4sight/") {
		rel := strings.TrimPrefix(loc[0], ".4sight/")
		if rel == "" || path.Clean(rel) != rel || strings.HasPrefix(rel, "../") {
			return "", "", false, fmt.Errorf("invalid spec path %q", loc[0])
		}
		dir, name = path.Split(rel)
		return strings.TrimSuffix(dir, "/"), name, true, nil
	}
	dir, name, err = resolveSpecLocation(loc)
	return dir, name, false, err
}

func checkExtraLocator(dir, name, manifest string) error {
	rel := path.Join(dir, name)
	if rel == "extra_specs.md" {
		return nil
	}
	entries, err := parseExtraSpecs(manifest)
	if err != nil {
		return fmt.Errorf("invalid tracked spec manifest: %w", err)
	}
	if !slices.Contains(entries, rel) {
		return fmt.Errorf("%s is not a registered additional spec", displaySpecPath(dir, name))
	}
	return nil
}
