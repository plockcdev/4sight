package spec

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
)

const implementPromptTemplate = `{{if .AlreadyImplemented}}There is no pending submitted change to implement. Continue only for a covered scoped direct request.

{{end}}These design document paths inform implementation:
{{range .DesignDocPaths}}- {{.}}
{{end}}The top-level design and coding documents follow:
{{range .TopLevelDesignDocs}}
----- SPEC {{.Path}} -----
{{.Body}}{{if not (endsInNewline .Body)}}
{{end}}----- END SPEC -----
{{end}}
Read and follow all conventions listed in extra_specs.md.
These database schema specifications define persisted data:
{{range .SchemaGroups}}
{{.DBType}}:
{{range .Specs}}
----- SPEC {{.Path}} -----
{{.Body}}{{if not (endsInNewline .Body)}}
{{end}}----- END SPEC -----
{{end}}{{end}}
{{if .CodeSpecs}}These code specifications describe commands and behavior; read the applicable specifications from the spec database:
{{range .CodeSpecs}}- {{.Path}}
{{end}}{{end}}{{if .RemovedCodeSpecs}}
These code specs were removed (their workspace bodies are empty):
{{range .RemovedCodeSpecs}}- {{.}}
{{end}}{{end}}{{if .CompositeDiffPath}}Read the composite diff at {{.CompositeDiffPath}} and full current bodies of changed specs; identify removed and renamed paths there. Read applicable parent design and coding files, directly applicable specs, and requirements dependencies. Evaluate affected descendant designs when a higher-scope design changes. Select context from the user request for scoped implementation even when the diff is empty. Text assets are omitted from the spec list; read relevant text asset files from disk.
{{end}}
When conventions/database_migrations.md is listed in extra_specs.md, read and follow that convention, including clearly documented project-specific overrides. Removing it from the manifest opts out of the application lifecycle. This convention applies to ordinary projects and 4sight itself; it is not an application spec. Do not rely on an embedded copy or require a duplicate outside the manifest. Follow the implementation workflow below for 4sight-managed migration targets.

Follow applicable coding standards, including referenced standards and command-path overrides, unless directly instructed otherwise by the user. Inspect requirements dependencies referenced by Markdown links or backtick-quoted project-relative paths, distinguishing requirements from examples, output paths and other mentions. Verify each dependency is a managed spec at the submitted pointer or a tracked text asset as appropriate; a local file alone is insufficient. Stop and report missing or unmanaged dependencies.

For a direct implementation request that does not explicitly request spec implementation, verify that it obeys the relevant submitted code and schema specs. If they do not cover it, or if it belongs in a design spec rather than an implementation decision, reject the request and explain that the relevant spec changes must be submitted first. Otherwise implement and verify only the requested scope, even if the submitted change is already implemented. Do not edit or import specs. Do not follow the full implementation task list below; the explicit code-only and schema-only restrictions still apply. Stop if the work depends on a pending schema migration or cannot be safely separated from other submitted work. Never mark a submitted change implemented unless all required work and verification are complete.

Compare implemented and submitted spec bodies, including schema additions, changes, and deletions, and inspect migration state. Do not edit or import specs. Account for startup preflight: do not run newly built binaries against the working project if they would apply migrations outside the requested scope or before the permitted step. Use isolated test projects as needed; stop if this cannot be done safely.

Schema specs define persisted data structure, meaning, relationships, and constraints; application design and command specs define operational behavior such as database location, initialization, and access. Report misplaced requirements as spec issues rather than moving or editing them. Check code and schema specifications and implementation for logic, integrity, performance, mismatches, and ambiguous behavior. If a problem prevents safe implementation, stop and report the file, line number, and a search string, and recommend how to resolve it with 4sight spec or migration commands.

{{.ProjectIdentity}}

Maintain a durable task list when available, marking steps complete only after success. Do not edit or import specs during implementation. Inspect migration state. If an internal 4sight upgrade predating this change is needed to access the project, stop and report the dependency; do not upgrade the working project during preparation or testing. Use isolated test projects and databases and stop if the requested scope cannot be performed safely.

For a full implementation, compare implemented and submitted schema identities and prepare all migrations needed for the submitted schemas before changing code, following the database migration convention's Migration authoring section. Do not apply migrations to the working project during preparation, coding, or testing.

Make code changes, then verify migration chains on isolated fresh databases and representative prior databases with histories and data. Check ordering, preservation, behavior, tracking, and failure and retry handling as applicable. For code-only changes with no migration, run relevant code checks. Once checks pass, apply prepared migrations with {{.MigrateUpCommand}} and verify histories and targets. For 4sight itself, invoke the new source with go run ./cmd/4sight; do not run 4sight upgrade for the self-hosted application migration. Reconcile any application-owned migration history required by the specs before using the application database or completing implementation. Run {{.CompleteCommand}} only after all required work and verification succeeds, including no-SQL schema equivalence. If the transition cannot be performed safely, stop and explain the required repair or staged rollout.

Verify application tracking-table creation, internal upgrade gating, and migration ordering. If project identity requires a user answer, provide it to the migration command on standard input as its specification requires.

For an explicitly code-only request, do not generate or apply migrations. Stop if code depends on a pending migration. After verification, mark complete only if all other required work is already complete; otherwise report the remaining work.

For an explicitly schema-only request, prepare the required migrations and report what remains pending; do not apply them or mark the change complete. For internal databases the new binary must embed and validate the complete chains.

Remove command implementations whose cmd.md specs no longer exist. Update command routing, help, and usage accordingly.

Update command help when command structure, arguments, options, or flags change. Show help for syntax errors and for --help at any command depth. If help is combined with other arguments, show help and return an error. Help lists commands, options, and arguments, not usage. Semantic errors should explain the problem without help.

Maintain docs/USAGE.txt and docs/USAGE_<subcommand>.txt for every command recursively. Usage is brief practical guidance with examples. Explain design principles and conventions where users need them, in the relevant usage document. Provide {{.UsageCommand}} only as a top-level subcommand, and {{.UsageFlag}} on the main command and every subcommand. Each prints the corresponding usage file; extra arguments or flags are an error and show help. List the usage subcommand only in top-level help and the flag in help at every command level.

Ensure each current internal database migration ID is embedded in the binary and its embedded chain includes all migrations through that ID.
`

type promptCodeSpec struct {
	Path string
	Body string
}

type promptDesignDoc struct {
	Path string
	Body string
}

type promptSchemaGroup struct {
	DBType string
	Specs  []promptCodeSpec
}

type implementPromptData struct {
	AlreadyImplemented bool
	DesignDocs         []promptDesignDoc
	DesignDocPaths     []string
	TopLevelDesignDocs []promptDesignDoc
	CodeSpecs          []promptCodeSpec
	RemovedCodeSpecs   []string
	SchemaGroups       []promptSchemaGroup
	CompositeDiffPath  string
	MigrateUpCommand   string
	UsageCommand       string
	UsageFlag          string
	CompleteCommand    string
	ProjectIdentity    string
}

func ImplementPrompt(cwd string) error {
	root, err := findMetadataRoot(cwd)
	if err != nil {
		return err
	}
	return runImplementPrompt(root, newDoltStore(filepath.Join(root, "db")), os.Stdout)
}

// CheckImplementationReady verifies the workspace before applying migrations.
func CheckImplementationReady(cwd string) error {
	root, err := findMetadataRoot(cwd)
	if err != nil {
		return err
	}
	st := newDoltStore(filepath.Join(root, "db"))
	docs, err := st.listLatestBodies()
	if err != nil {
		return err
	}
	if err := verifyImplementSpecsInSync(root, docs); err != nil {
		return err
	}
	workspace, submitted, err := st.changePointers()
	if err != nil {
		return err
	}
	implemented, err := st.implementedChangeID()
	if err != nil {
		return err
	}
	if workspace != submitted {
		return fmt.Errorf("workspace %s differs from submitted change %s", workspace, submitted)
	}
	if submitted == implemented {
		return fmt.Errorf("no submitted change awaits implementation")
	}
	return nil
}

func runImplementPrompt(metadataRoot string, st store, stdout io.Writer) error {
	docs, err := st.listLatestBodies()
	if err != nil {
		return fmt.Errorf("list spec bodies: %w", err)
	}
	data := implementPromptData{
		MigrateUpCommand: "`4sight spec change implement agent migrate up`",
		UsageCommand:     "`usage`",
		UsageFlag:        "`--usage`",
		CompleteCommand:  "`4sight spec change implement agent done`",
	}
	if state, ok := st.(interface {
		changePointers() (string, string, error)
		implementedChangeID() (string, error)
	}); ok {
		if err := verifyImplementSpecsInSync(metadataRoot, docs); err != nil {
			return err
		}
		workspace, submitted, err := state.changePointers()
		if err != nil {
			return fmt.Errorf("read workspace and submitted pointers: %w", err)
		}
		if workspace != submitted {
			message := fmt.Sprintf("workspace change %s differs from submitted change %s", workspace, submitted)
			if summaries, ok := st.(interface {
				changesBetween(string, string) ([]string, error)
			}); ok {
				items, err := summaries.changesBetween(submitted, workspace)
				if err != nil {
					return fmt.Errorf("%s; list changes since submission: %w", message, err)
				}
				message += "; changes since submission:\n- " + strings.Join(items, "\n- ")
			}
			return fmt.Errorf("%s; submit the workspace change before implementing", message)
		}
		implemented, err := state.implementedChangeID()
		if err != nil {
			return fmt.Errorf("read implemented pointer: %w", err)
		}
		data.AlreadyImplemented = implemented == submitted
		if diffStore, ok := st.(interface {
			compositeDiff(from, to string) (string, error)
		}); ok {
			diff, err := diffStore.compositeDiff(implemented, submitted)
			if err != nil {
				return fmt.Errorf("render submitted composite diff: %w", err)
			}
			rel := filepath.Join("changes", submitted, "unified.diff")
			path := filepath.Join(metadataRoot, rel)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return fmt.Errorf("create composite diff directory: %w", err)
			}
			if err := os.WriteFile(path, []byte(diff), 0o644); err != nil {
				return fmt.Errorf("write submitted composite diff: %w", err)
			}
			dataPath := filepath.ToSlash(filepath.Join(".4sight", rel))
			data.CompositeDiffPath = dataPath
		}
	}
	var removedCodeDocs []specDoc
	docByPath := make(map[string]specDoc, len(docs))
	for _, doc := range docs {
		docByPath[specRelPath(doc.Dir, doc.Name)] = doc
	}
	var additionalPaths []string
	if manifest, ok := docByPath[extraSpecsManifest]; ok && !manifest.Deleted {
		var err error
		additionalPaths, err = parseExtraSpecs(manifest.Body)
		if err != nil {
			return fmt.Errorf("parse tracked additional specification manifest: %w", err)
		}
	}
	designPaths := map[string]bool{"design.md": true, "coding.md": true}
	for _, path := range additionalPaths {
		doc, ok := docByPath[path]
		if !ok || doc.Deleted {
			return fmt.Errorf("additional specification %s listed in %s is missing from the spec database", path, extraSpecsManifest)
		}
		designPaths[path] = true
	}
	for _, path := range []string{"design.md", "coding.md"} {
		if doc, ok := docByPath[path]; ok && !doc.Deleted {
			data.DesignDocs = append(data.DesignDocs, promptDesignDoc{Path: displaySpecPath(doc.Dir, doc.Name), Body: doc.Body})
		}
	}
	for _, path := range additionalPaths {
		doc := docByPath[path]
		data.DesignDocs = append(data.DesignDocs, promptDesignDoc{Path: displaySpecPath(doc.Dir, doc.Name), Body: doc.Body})
	}
	slices.SortFunc(data.DesignDocs, func(a, b promptDesignDoc) int {
		if a.Path == ".4sight/design.md" {
			return -1
		}
		if b.Path == ".4sight/design.md" {
			return 1
		}
		if a.Path == ".4sight/coding.md" {
			return -1
		}
		if b.Path == ".4sight/coding.md" {
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})
	for _, doc := range data.DesignDocs {
		data.DesignDocPaths = append(data.DesignDocPaths, doc.Path)
		if doc.Path == ".4sight/design.md" || doc.Path == ".4sight/coding.md" {
			data.TopLevelDesignDocs = append(data.TopLevelDesignDocs, doc)
		}
	}
	for _, doc := range docs {
		if doc.Dir != "schemas" && !isTextAssetDir(doc.Dir) {
			if doc.Deleted {
				removedCodeDocs = append(removedCodeDocs, doc)
				continue
			}
			path := specRelPath(doc.Dir, doc.Name)
			if designPaths[path] {
				continue
			}
			data.CodeSpecs = append(data.CodeSpecs, promptCodeSpec{
				Path: displaySpecPath(doc.Dir, doc.Name),
			})
		}
	}
	slices.SortFunc(data.CodeSpecs, func(a, b promptCodeSpec) int {
		return strings.Compare(a.Path, b.Path)
	})
	for _, doc := range removedCodeDocs {
		data.RemovedCodeSpecs = append(data.RemovedCodeSpecs, displaySpecPath(doc.Dir, doc.Name))
	}
	slices.Sort(data.RemovedCodeSpecs)

	projectRoot := filepath.Dir(metadataRoot)
	data.ProjectIdentity = implementationProjectIdentity(projectRoot)
	var schemas []specDoc
	for _, doc := range docs {
		if doc.Dir == "schemas" && !doc.Deleted {
			schemas = append(schemas, doc)
		}
	}
	slices.SortFunc(schemas, func(a, b specDoc) int { return strings.Compare(a.Name, b.Name) })
	lastType := ""
	for _, schema := range schemas {
		dbType, _, _ := strings.Cut(schema.Name, "_")
		if dbType != lastType {
			data.SchemaGroups = append(data.SchemaGroups, promptSchemaGroup{DBType: dbType})
			lastType = dbType
		}
		group := &data.SchemaGroups[len(data.SchemaGroups)-1]
		group.Specs = append(group.Specs, promptCodeSpec{Path: displaySpecPath(schema.Dir, schema.Name), Body: schema.Body})
	}
	tmpl, err := template.New("implement-prompt").Funcs(template.FuncMap{
		"endsInNewline": func(value string) bool { return strings.HasSuffix(value, "\n") },
	}).Parse(implementPromptTemplate)
	if err != nil {
		return fmt.Errorf("parse implementation prompt template: %w", err)
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		return fmt.Errorf("render implementation prompt: %w", err)
	}
	_, err = io.WriteString(stdout, output.String())
	return err
}

func implementationProjectIdentity(root string) string {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = root
	output, err := cmd.Output()
	remote := strings.TrimRight(strings.TrimSpace(string(output)), "/")
	if pos := strings.LastIndexAny(remote, "/:"); pos >= 0 {
		remote = remote[pos+1:]
	}
	remote = strings.TrimSuffix(remote, ".git")
	local := filepath.Base(root)
	if err != nil || remote == "" || local == "." || local == string(filepath.Separator) {
		return "Project identity is ambiguous. Stop and ask the user whether this is 4sight itself or an ordinary application; retain the answer for the migration step."
	}
	selfLocal := strings.EqualFold(local, "4sight")
	selfRemote := strings.EqualFold(remote, "4sight")
	if selfLocal != selfRemote {
		return "Project identity is ambiguous. Stop and ask the user whether this is 4sight itself or an ordinary application; retain the answer for the migration step."
	}
	if selfLocal {
		return "This project is 4sight developing itself."
	}
	return "This project is an ordinary application."
}

func verifyImplementSpecsInSync(root string, bodies []specDoc) error {
	disk, err := listOnDiskCodeSpecs(root)
	if err != nil {
		return err
	}
	db := make(map[specKey]specDoc, len(bodies))
	for _, doc := range bodies {
		db[specKey{dir: doc.Dir, name: doc.Name}] = doc
	}
	keys := make(map[specKey]bool, len(disk)+len(db))
	for key := range disk {
		keys[key] = true
	}
	for key := range db {
		keys[key] = true
	}
	var mismatches []string
	for key := range keys {
		local, onDisk := disk[key]
		cached, inDB := db[key]
		if inDB {
			if cached.Deleted && !onDisk {
				continue
			}
			if !cached.Deleted && onDisk && normalizeTrackedBody(key.dir, key.name, local) == normalizeTrackedBody(key.dir, key.name, cached.Body) {
				continue
			}
		} else if !onDisk {
			continue
		}
		path := specRelPath(key.dir, key.name)
		if !inDB || key.dir == "schemas" {
			mismatches = append(mismatches, path+": run `4sight spec change import` to update workspace bodies")
		} else if !onDisk {
			mismatches = append(mismatches, path+": restore or edit the file, then run `4sight spec change import`")
		} else {
			mismatches = append(mismatches, path+": export the database body or run `4sight spec change import` to accept disk contents")
		}
	}
	if len(mismatches) == 0 {
		return nil
	}
	slices.Sort(mismatches)
	return fmt.Errorf("workspace spec files do not match their database bodies:\n- %s", strings.Join(mismatches, "\n- "))
}

func listSchemaSpecs(schemasDir string) ([]string, error) {
	entries, err := os.ReadDir(schemasDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read schemas dir %s: %w", schemasDir, err)
	}
	var paths []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		paths = append(paths, filepath.Join(schemasDir, entry.Name()))
	}
	slices.Sort(paths)
	return paths, nil
}

func relFromProject(projectRoot, path string) string {
	rel, err := filepath.Rel(projectRoot, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(rel)
}
