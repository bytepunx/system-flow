package storygit

import (
	"errors"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
)

// prefixed answers git rev-parse --show-prefix with folder, or err.
type prefixed struct {
	execx.System
	folder string
	err    error
}

// Run answers every command so.
func (p prefixed) Run(string, string, ...string) (string, error) { return p.folder, p.err }

// S-1137, I-0638: the workflow file is the project's own, wherever the project
// lies in its repository, and one git cannot place is taken for it.
func TestWorkflowFileIn(t *testing.T) {
	const wf = "design/workflows/board.md"
	broken := errors.New("git broke")
	for _, c := range []struct {
		name, design, folder string
		err                  error
		changed              []string
		want                 string
	}{
		{"at the root", "design", "", nil, []string{"a.go", wf}, wf},
		{"no design folder named", "", "", nil, []string{wf}, wf},
		{"another design folder", "docs/design", "", nil, []string{"docs/design/workflows/board.md"}, "docs/design/workflows/board.md"},
		{"a project in a folder", "design", "sub/", nil, []string{"sub/" + wf}, "sub/" + wf},
		{"the template's, and not the project's", "design", "", nil, []string{"template/root/" + wf}, ""},
		{"the root's, and not the folder's", "design", "sub/", nil, []string{wf}, ""},
		{"both", "design", "sub/", nil, []string{wf, "sub/" + wf}, "sub/" + wf},
		{"not changed", "design", "", broken, []string{"a.go"}, ""},
		{"git cannot say", "design", "", broken, []string{"sub/" + wf}, "sub/" + wf},
	} {
		if got := WorkflowFileIn(prefixed{folder: c.folder, err: c.err}, "/p", c.design, c.changed); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}
