package spec

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const extraSpecsManifest = "extra_specs.md"

var extraSpecEntry = regexp.MustCompile("^ {0,3}(?:[-*+]|[0-9]{1,9}[.)]) +`([^`]+)`[ \t]*$")
var extraSpecSegment = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// parseExtraSpecs validates manifest syntax independently of the filesystem so
// historical manifests can be interpreted at their own change pointer.
func parseExtraSpecs(body string) ([]string, error) {
	var paths []string
	seen := make(map[string]bool)
	for i, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		match := extraSpecEntry.FindStringSubmatch(line)
		if match == nil {
			return nil, fmt.Errorf("%s line %d: expected a Markdown list item containing one backtick-quoted path", extraSpecsManifest, i+1)
		}
		path := match[1]
		parts := strings.SplitSeq(path, "/")
		for part := range parts {
			if part == "" || part == "." || part == ".." || !extraSpecSegment.MatchString(part) {
				return nil, fmt.Errorf("%s line %d: invalid path %q", extraSpecsManifest, i+1, path)
			}
		}
		dir, name := splitSpecRelPath(path)
		if !strings.HasSuffix(name, ".md") || path == extraSpecsManifest || isBuiltinSpec(dir, name) || dir == "schemas" || isTextAssetDir(path) {
			return nil, fmt.Errorf("%s line %d: %q is not an eligible additional specification", extraSpecsManifest, i+1, path)
		}
		if seen[path] {
			return nil, fmt.Errorf("%s line %d: duplicate path %q", extraSpecsManifest, i+1, path)
		}
		seen[path] = true
		paths = append(paths, path)
	}
	return paths, nil
}

func addExtraSpecs(root string, out map[specKey]string) error {
	manifest := filepath.Join(root, extraSpecsManifest)
	info, err := os.Lstat(manifest)
	if os.IsNotExist(err) {
		return nil
	} // Older installations create it during upgrade.
	if err != nil {
		return fmt.Errorf("inspect %s: %w", manifest, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s must be a regular file, not a symlink or directory", manifest)
	}
	body, err := os.ReadFile(manifest)
	if err != nil {
		return fmt.Errorf("read %s: %w", manifest, err)
	}
	paths, err := parseExtraSpecs(string(body))
	if err != nil {
		return err
	}
	out[specKey{name: extraSpecsManifest}] = string(body)
	for _, path := range paths {
		current := root
		for part := range strings.SplitSeq(path, "/") {
			current = filepath.Join(current, part)
			info, err = os.Lstat(current)
			if err != nil {
				return fmt.Errorf("additional specification %s: %w", path, err)
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("additional specification %s: symlinks are not allowed", path)
			}
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("additional specification %s: must be a regular file", path)
		}
		content, err := os.ReadFile(current)
		if err != nil {
			return fmt.Errorf("read additional specification %s: %w", path, err)
		}
		dir, name := splitSpecRelPath(path)
		out[specKey{dir: dir, name: name}] = string(content)
	}
	return nil
}

func isBuiltinSpec(dir, name string) bool {
	if !isCodeSpecName(name) {
		return false
	}
	if dir == "" {
		return name == "design.md" || name == "coding.md"
	}
	parts := strings.Split(dir, "/")
	if parts[0] == "main" {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return true
	}
	if len(parts)%2 != 0 {
		return false
	}
	for i := 0; i < len(parts); i += 2 {
		if parts[i] != "subcommands" || parts[i+1] == "" {
			return false
		}
	}
	return true
}

func isAdditionalSpec(dir, name string) bool {
	return (dir != "" || name != extraSpecsManifest) && dir != "schemas" && !isBuiltinSpec(dir, name) && !isTextAssetDir(filepath.ToSlash(filepath.Join(dir, name)))
}

// A missing tracked manifest cannot be imported as a deletion: it controls
// membership and its previous contents must remain recoverable.
func checkTrackedManifest(root string, docs []specDoc) error {
	for _, doc := range docs {
		if doc.Dir == "" && doc.Name == extraSpecsManifest {
			_, err := os.Lstat(filepath.Join(root, extraSpecsManifest))
			if os.IsNotExist(err) {
				return fmt.Errorf("%s is tracked but missing; restore it or resolve its deletion through the spec workflow", filepath.Join(root, extraSpecsManifest))
			}
			if err != nil {
				return fmt.Errorf("inspect %s: %w", extraSpecsManifest, err)
			}
			break
		}
	}
	return nil
}
