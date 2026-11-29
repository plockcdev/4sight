package spec

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestImplementPromptUsesDatabaseBodies(t *testing.T) {
	root := newMetadata(t)
	writeFile(t, filepath.Join(root, "subcommands", "spec", "design.md"), "disk stale\n")
	writeFile(t, filepath.Join(root, "schemas", "dolt_spec.md"), "schema\n")
	writeFile(t, filepath.Join(root, "schemas", "dolt_4sight_migration.md"), "mig\n")
	writeFile(t, filepath.Join(root, "schemas", "notes.txt"), "skip\n")

	st := &fakeStore{specs: []importedSpec{
		{dir: "", name: "design.md", body: "program design from db\n"},
		{dir: "main", name: "design.md", body: "main design from db\n"},
		{dir: "subcommands/spec", name: "design.md", body: "spec design from db\n"},
		{dir: "subcommands/spec/subcommands/implement/subcommands/prompt", name: "cmd.md", body: "prompt from db\n"},
		{dir: "", name: "coding.md", body: "coding from db\n"},
		{dir: "schemas", name: "dolt_spec.md", body: "should not appear as code spec\n"},
		{dir: "", name: "extra_specs.md", body: "- `policies/audio.md`\n"},
		{dir: "policies", name: "audio.md", body: "audio policy from db\n"},
		{dir: "subcommands/spec/assets", name: "example.md", body: "asset should not appear\n"},
	}}

	var out bytes.Buffer
	if err := runImplementPrompt(root, st, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "These design document paths inform implementation:") {
		t.Fatalf("missing design docs section: %q", got)
	}
	for _, want := range []string{
		"----- SPEC .4sight/design.md -----",
		"program design from db",
		"----- SPEC .4sight/coding.md -----",
		"coding from db",
		"- .4sight/policies/audio.md",
		".4sight/main/design.md",
		".4sight/subcommands/spec/design.md",
		".4sight/subcommands/spec/subcommands/implement/subcommands/prompt/cmd.md",
		".4sight/extra_specs.md",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q: %q", want, got)
		}
	}
	for _, excluded := range []string{"main design from db", "spec design from db", "prompt from db", "audio policy from db"} {
		if strings.Contains(got, excluded) {
			t.Fatalf("embedded unrelated code body %q", excluded)
		}
	}
	if strings.Contains(got, "disk stale") {
		t.Fatalf("used on-disk spec instead of db: %q", got)
	}
	if !strings.Contains(got, "should not appear as code spec") {
		t.Fatalf("missing schema body: %q", got)
	}
	if strings.Contains(got, "asset should not appear") {
		t.Fatalf("included text asset as code spec: %q", got)
	}
	if !strings.Contains(got, "These database schema specifications define persisted data:") {
		t.Fatalf("missing schemas section: %q", got)
	}
	if strings.Index(got, "These design document paths inform implementation:") > strings.Index(got, "These database schema specifications define persisted data:") {
		t.Fatalf("schema section precedes design documents: %q", got)
	}
	if strings.Index(got, "These database schema specifications define persisted data:") > strings.Index(got, ".4sight/main/design.md") {
		t.Fatalf("code spec listing precedes schema section: %q", got)
	}
	if strings.Contains(got, ".4sight/schemas/dolt_4sight_migration.md") {
		t.Fatalf("included disk-only schema: %q", got)
	}
	if !strings.Contains(got, ".4sight/schemas/dolt_spec.md") {
		t.Fatalf("missing spec schema: %q", got)
	}
	if strings.Contains(got, "notes.txt") {
		t.Fatalf("listed non-md schema: %q", got)
	}
	for _, want := range []string{"Compare implemented and submitted spec bodies", "For a full implementation", "For an explicitly code-only request", "For an explicitly schema-only request", "embedded chain", "Migration authoring section", "migration targets", "no-SQL schema equivalence", "misplaced requirements", "Read and follow all conventions listed in extra_specs.md"} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing %q", want)
		}
	}
}

func TestImplementPromptAllowsMissingSchemasDir(t *testing.T) {
	root := newMetadata(t)
	st := &fakeStore{specs: []importedSpec{
		{dir: "subcommands/spec", name: "design.md", body: "spec\n"},
	}}

	var out bytes.Buffer
	if err := runImplementPrompt(root, st, &out); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, ".4sight/subcommands/spec/design.md") {
		t.Fatalf("stdout %q", got)
	}
	if strings.Contains(got, ".4sight/schemas/") {
		t.Fatalf("unexpected schema path: %q", got)
	}
}

func TestResolveReviewPathAcceptsAdditionalSpec(t *testing.T) {
	dir, name, err := resolveReviewPath(".4sight/policies/audio.md")
	if err != nil || dir != "policies" || name != "audio.md" {
		t.Fatalf("resolve additional spec: dir=%q name=%q err=%v", dir, name, err)
	}
	if _, _, err := resolveReviewPath(".4sight/../../outside.md"); err == nil {
		t.Fatal("accepted path outside metadata root")
	}
}

func TestImplementPromptOmitsDiskOnlySpecs(t *testing.T) {
	root := newMetadata(t)
	writeFile(t, filepath.Join(root, "subcommands", "migrate", "design.md"), "only on disk\n")
	st := &fakeStore{}

	var out bytes.Buffer
	if err := runImplementPrompt(root, st, &out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "only on disk") || strings.Contains(out.String(), "migrate/design.md") {
		t.Fatalf("listed disk-only spec: %q", out.String())
	}
}

func TestImplementPromptDoesNotEmbedMigrationConvention(t *testing.T) {
	root := newMetadata(t)
	st := &fakeStore{specs: []importedSpec{
		{dir: "", name: "extra_specs.md", body: "- `conventions/database_migrations.md`\n"},
		{dir: "conventions", name: "database_migrations.md", body: "managed migration convention body\n"},
	}}
	var out bytes.Buffer
	if err := runImplementPrompt(root, st, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"- .4sight/conventions/database_migrations.md", "When conventions/database_migrations.md is listed", "Migration authoring section", "Do not apply migrations to the working project"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing convention instruction %q", want)
		}
	}
	for _, excluded := range []string{"----- SPEC .4sight/conventions/database_migrations.md -----", "managed migration convention body", "For the one-time transition to database-stored targets and digest histories", "at most one SQL successor"} {
		if strings.Contains(out.String(), excluded) {
			t.Fatalf("unexpected convention content %q", out.String())
		}
	}
	if strings.Contains(out.String(), "4SIGHT MIGRATION GUIDANCE") || strings.Contains(out.String(), "Maintain one parent-linked migration chain for each database.") {
		t.Fatalf("embedded migration convention in prompt: %q", out.String())
	}
}

type implementedPromptStore struct{ *fakeStore }

func (s implementedPromptStore) changePointers() (string, string, error) {
	return "ch-001", "ch-001", nil
}
func (s implementedPromptStore) implementedChangeID() (string, error) { return "ch-001", nil }

func TestImplementPromptProvidesScopedInstructionsWhenCurrent(t *testing.T) {
	root := newMetadata(t)
	writeFile(t, filepath.Join(root, "coding.md"), "project standard\n")
	st := implementedPromptStore{&fakeStore{specs: []importedSpec{{dir: "", name: "coding.md", body: "project standard\n"}}}}
	var out bytes.Buffer
	if err := runImplementPrompt(root, st, &out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"no pending submitted change", "If they do not cover it", "implement and verify only the requested scope", "project standard", "Never mark a submitted change implemented"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("missing %q", want)
		}
	}
}
