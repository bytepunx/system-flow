package verify

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// installTailBytes is how much of an install command's latest output a run
// keeps, from which its warning takes the last installTailLines lines.
const (
	installTailBytes = 8 << 10
	installTailLines = 10
)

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

// RunInstalls runs with proc, in projects' order, the install command of
// each project whose install paths match changed, once, in its folder under
// root, with what it prints written to out. It answers each run, with the
// last lines of the output of one that failed.
func RunInstalls(ctx context.Context, proc Proc, projects []manifest.Project, root string, changed []string, out io.Writer) []InstallRun {
	var runs []InstallRun
	for _, p := range projects {
		if !p.InstallMatches(changed) {
			continue
		}
		r := InstallRun{Project: p.Name, Command: slices.Clone(p.Install.Command), Folder: filepath.Join(root, filepath.FromSlash(p.Path)), Exit: -1}
		if len(r.Command) == 0 {
			r.Error = "the manifest's install command is empty, which flai check reports as manifest.install"
			runs = append(runs, r)
			continue
		}
		tail := &outputTail{}
		w := io.MultiWriter(out, tail)
		code, err := proc.Run(ctx, r.Folder, r.Command, nil, w, w)
		switch {
		case err != nil:
			r.Error = "cannot start: " + err.Error()
		case code != 0:
			r.Exit, r.Error, r.Output = code, fmt.Sprintf("exit status %d", code), tail.lastLines(installTailLines)
		default:
			r.OK, r.Exit = true, 0
		}
		runs = append(runs, r)
	}
	return runs
}

// outputTail keeps the last installTailBytes bytes written to it.
type outputTail struct {
	b []byte
}

// Write keeps p's end and never fails.
func (t *outputTail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if over := len(t.b) - installTailBytes; over > 0 {
		t.b = t.b[over:]
	}
	return len(p), nil
}

// lastLines is the last n lines kept that are not blank, one per line.
func (t *outputTail) lastLines(n int) string {
	var lines []string
	for _, l := range strings.Split(string(bytes.TrimRight(t.b, "\n")), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, strings.TrimRight(l, "\r"))
		}
	}
	return strings.Join(lines[max(0, len(lines)-n):], "\n")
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
