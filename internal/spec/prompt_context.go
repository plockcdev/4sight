package spec

import (
	"fmt"
	"slices"
	"strings"
)

// writePromptRequiredBodies renders the common context from the applicable stored pointer.
func writePromptRequiredBodies(b *strings.Builder, docs []specDoc) {
	docs = slices.Clone(docs)
	slices.SortFunc(docs, func(a, c specDoc) int { return strings.Compare(specRelPath(a.Dir, a.Name), specRelPath(c.Dir, c.Name)) })
	for _, doc := range docs {
		if doc.Deleted || doc.Dir != "schemas" && (doc.Dir != "" || doc.Name != "design.md" && doc.Name != "coding.md") {
			continue
		}
		fmt.Fprintf(b, "\n----- SPEC %s -----\n%s", displaySpecPath(doc.Dir, doc.Name), doc.Body)
		if !strings.HasSuffix(doc.Body, "\n") {
			b.WriteByte('\n')
		}
		b.WriteString("----- END SPEC -----\n")
	}
}
