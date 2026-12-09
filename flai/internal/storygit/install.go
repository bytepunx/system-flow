package storygit

import (
	"fmt"
	"strings"
)

// The install after a clean rebase (ADR-0354): a rebase that brings in from
// the main branch a path a sub-project's install.paths match leaves the
// worktree's installed dependencies as they were, so the sync runs that
// sub-project's install command in the worktree, and a failed one warns
// without failing the sync.

// InstallRun is one sub-project's install command run after a change brought
// in one of its install paths: by flai accept in the main checkout
// (ADR-0185), or by a sync in a story's worktree (ADR-0354).
type InstallRun struct {
	// Project is the sub-project's name in the manifest.
	Project string `json:"project"`
	// Command is the argument list run, with no shell.
	Command []string `json:"command"`
	// OK says the command started and exited 0.
	OK bool `json:"ok"`
	// Error is why it did not: the exit status, or why it could not start.
	Error string `json:"error,omitempty"`
	// Folder is the sub-project's folder in the checkout, where it ran.
	Folder string `json:"-"`
	// Exit is the command's exit status, for the warning; -1 when it could
	// not start.
	Exit int `json:"-"`
	// Output is the last lines the command printed when it failed, for the
	// warning.
	Output string `json:"-"`
}

// FailedLine is the text output's line for a run that failed: the reason and
// the command to run by hand, and where.
func (r InstallRun) FailedLine() string {
	return fmt.Sprintf("install for %s failed: %s; run %s in %s", r.Project, r.Error, CommandLine(r.Command), r.Folder)
}

// LogAttrs are the slog attributes of a run that failed, for its warning:
// the project, the command line, the folder, the exit and output when it
// ran, and the error.
func (r InstallRun) LogAttrs() []any {
	attrs := []any{"project", r.Project, "command", CommandLine(r.Command), "dir", r.Folder}
	if r.Exit >= 0 {
		attrs = append(attrs, "exit", r.Exit, "output", r.Output)
	}
	return append(attrs, "err", r.Error)
}

// CommandLine is argv as a POSIX shell reads it back: each word as it is
// when it holds only letters, digits, and ./_=:-, else single quoted.
func CommandLine(argv []string) string {
	words := make([]string, len(argv))
	for i, w := range argv {
		if w != "" && strings.Trim(w, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789./_=:-") == "" {
			words[i] = w
		} else {
			words[i] = "'" + strings.ReplaceAll(w, "'", `'\''`) + "'"
		}
	}
	return strings.Join(words, " ")
}

// InstallFunc runs, in the checkout at dir, the install command of each
// sub-project whose install paths match changed, root-relative paths, and
// answers each run.
type InstallFunc func(dir string, changed []string) []InstallRun

// install runs o.Install in the story's worktree at path over the paths that
// differ between oldBase, the branch's base before the rebase, and onto, the
// main branch's commit it rebased onto: what the rebase brought in from main
// (ADR-0354). It records the runs in res.Installs and warns of each that
// failed; the sync stands whatever they do. An unread oldBase, or paths that
// cannot be listed, run nothing and are logged.
func install(o SyncOptions, path, onto, oldBase string, res *SyncResult) {
	if o.Install == nil {
		return
	}
	id := o.Story.ID
	if oldBase == "" {
		o.Log.Warn("the branch's base not read, so no sub-project install runs for what the rebase brought in; the sync stands", "component", "git", "story", id)
		return
	}
	brought, err := nameOnly(o.Runner, path, nameOnlyArgs(oldBase, onto)...)
	if err != nil {
		o.Log.Warn("the paths the rebase brought in not listed, so no sub-project install runs; the sync stands", "component", "git", "story", id, "err", err)
		return
	}
	if len(brought) == 0 {
		return
	}
	runs := o.Install(path, brought)
	failed := 0
	for _, r := range runs {
		if !r.OK {
			failed++
			o.Log.Warn("sub-project install failed after sync", append([]any{"component", "git", "story", id}, r.LogAttrs()...)...)
		}
	}
	res.Installs = append(res.Installs, runs...)
	if len(runs) > 0 {
		o.Log.Info("sub-project installs run after the rebase", "component", "git", "story", id, "runs", len(runs), "failed", failed)
	}
}
