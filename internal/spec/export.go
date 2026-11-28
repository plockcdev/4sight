package spec

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"foursight.dev/4sight/internal/conventions"
)

func Export(cwd string, loc []string) error {
	root, err := findMetadataRoot(cwd)
	if err != nil {
		return err
	}
	return runExport(root, loc, newDoltStore(filepath.Join(root, "db")), os.Stdout)
}

func runExport(metadataRoot string, loc []string, st store, stdout io.Writer) error {
	dirRel, name, extra, err := resolveLocator(loc)
	if err != nil {
		return err
	}
	if extra {
		manifest, ok, err := st.latestBody("", "extra_specs.md")
		if err != nil {
			return fmt.Errorf("lookup spec manifest: %w", err)
		}
		if !ok {
			return fmt.Errorf("spec manifest is not in the database")
		}
		if err := checkExtraLocator(dirRel, name, manifest); err != nil {
			return err
		}
	}
	body, ok, err := st.latestBody(dirRel, name)
	if err != nil {
		return fmt.Errorf("lookup spec body: %w", err)
	}
	if !ok {
		return fmt.Errorf("spec body %s is not in the database", displaySpecPath(dirRel, name))
	}
	var path string
	write := func() error {
		var writeErr error
		path, writeErr = writeSpecFile(metadataRoot, dirRel, name, body)
		return writeErr
	}
	if dirRel == "conventions" || len(dirRel) > len("conventions/") && dirRel[:len("conventions/")] == "conventions/" {
		err = conventions.WithWritable(filepath.Dir(metadataRoot), write)
	} else {
		err = write()
	}
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(stdout, "wrote %s\n", relFromMetadata(metadataRoot, path)); err != nil {
		return err
	}
	assets, ok := st.(interface {
		listLatestBodies() ([]specDoc, error)
	})
	if !ok {
		return nil
	}
	docs, err := assets.listLatestBodies()
	if err != nil {
		return fmt.Errorf("list tracked text assets: %w", err)
	}
	for _, doc := range docs {
		if !isTextAssetDir(doc.Dir) || doc.Deleted {
			continue
		}
		assetPath, err := writeSpecFile(metadataRoot, doc.Dir, doc.Name, doc.Body)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(stdout, "wrote %s\n", relFromMetadata(metadataRoot, assetPath)); err != nil {
			return err
		}
	}
	return nil
}
