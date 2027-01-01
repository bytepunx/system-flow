package storygit

import (
	"path"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// WorkflowFileIn is the board's workflow file of the project at root, whose
// design folder is design, when it is among changed, paths from the
// repository's root as git gives them, and "" when it is not. The project may
// be a folder of the repository, and another file of the same name, such as a
// template's, is not its own. When git cannot say which folder it is, a file
// of that name is taken for the project's, so that it still holds the story
// for the operator (ADR-0301 §7).
func WorkflowFileIn(r execx.Runner, root, design string, changed []string) string {
	if design == "" {
		design = "design"
	}
	wf := workflow.Rel(design)
	i := slices.IndexFunc(changed, func(p string) bool { return p == wf || strings.HasSuffix(p, "/"+wf) })
	if i < 0 {
		return ""
	}
	folder, err := r.Run(root, "git", "rev-parse", "--show-prefix")
	if err != nil {
		return changed[i]
	}
	if own := path.Join(strings.TrimSpace(folder), wf); slices.Contains(changed, own) {
		return own
	}
	return ""
}
