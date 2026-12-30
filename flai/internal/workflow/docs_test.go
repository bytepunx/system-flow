package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// unnamedStates are the states a document's section does not name in
// backticks, in the workflow's order. A document without the section is an
// error, so that a renamed heading does not pass as nothing missing.
func unnamedStates(doc, heading string, states []State) ([]string, error) {
	_, section, found := strings.Cut("\n"+doc, "\n## "+heading+"\n")
	if !found {
		return nil, fmt.Errorf("no section ## %s", heading)
	}
	section, _, _ = strings.Cut(section, "\n## ")
	var missing []string
	for _, s := range states {
		if !strings.Contains(section, "`"+s.Name+"`") {
			missing = append(missing, s.Name)
		}
	}
	return missing, nil
}

// S-1088 (I-0513): what an agent and a user read first about work items names
// every state of the board beside it, in this repository and in the template,
// so that a state added to a board cannot leave the lists behind.
func TestTheDocumentsNameEveryStateOfTheBoard(t *testing.T) {
	root := filepath.Join("..", "..", "..")
	board := filepath.Join("design", filepath.FromSlash(File))
	for _, c := range []struct{ board, doc, heading string }{
		{board, "CLAUDE.md", "Work items"},
		{board, filepath.Join("docs", "users", "index.md"), "Work items in one minute"},
		{filepath.Join("template", "root", board), filepath.Join("template", "root", "CLAUDE.md.tmpl"), "Work items"},
	} {
		raw, err := os.ReadFile(filepath.Join(root, c.board))
		if err != nil {
			t.Fatal(err)
		}
		w, problem := Parse(filepath.ToSlash(c.board), string(raw))
		if problem != nil {
			t.Fatalf("%s: %v", c.board, problem)
		}
		doc, err := os.ReadFile(filepath.Join(root, c.doc))
		if err != nil {
			t.Fatal(err)
		}
		missing, err := unnamedStates(string(doc), c.heading, w.States)
		if err != nil {
			t.Errorf("%s: %v", c.doc, err)
		}
		if len(missing) != 0 {
			t.Errorf("%s § %s does not name the states %v of %s", c.doc, c.heading, missing, c.board)
		}
	}
}

// S-1088: a state is missing when only another section, a longer name, or
// plain words hold it, and a document without the section is an error.
func TestUnnamedStates(t *testing.T) {
	states := []State{{Name: "ready"}, {Name: "validate"}, {Name: "done"}}
	for _, c := range []struct {
		name, doc string
		missing   []string
		fails     bool
	}{
		{"every state named", "# A\n\n## Work items\n\n`ready`, `validate`, or `done`.\n\n## Next\n", nil, false},
		{"one left out", "## Work items\n\n`ready` or `done`.\n", []string{"validate"}, false},
		{"named in the next section only", "## Work items\n\n`ready` or `done`.\n\n## Next\n\n`validate`\n", []string{"validate"}, false},
		{"its alias and plain words", "## Work items\n\n`ready`, `validating`, `done`; items validate.\n", []string{"validate"}, false},
		{"no section", "# A\n\n`ready`, `validate`, `done`\n", nil, true},
	} {
		missing, err := unnamedStates(c.doc, "Work items", states)
		if (err != nil) != c.fails || !slices.Equal(missing, c.missing) {
			t.Errorf("%s: missing %v, %v; want %v, an error %v", c.name, missing, err, c.missing, c.fails)
		}
	}
}
