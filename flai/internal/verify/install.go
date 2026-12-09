package verify

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// installTailBytes is how much of an install command's latest output a run
// keeps, from which its warning takes the last installTailLines lines.
const (
	installTailBytes = 8 << 10
	installTailLines = 10
)

// InstallRun is one sub-project's install command run after a change brought
// in one of its install paths, as storygit defines it so that a sync can
// carry it (ADR-0185, ADR-0354).
type InstallRun = storygit.InstallRun

// SyncInstall is the install a sync runs in a story's worktree (ADR-0354):
// RunInstalls with proc over the changed paths, in the worktree at dir, with
// the sub-projects of the manifest the rebased worktree holds and what the
// commands print written to out. A manifest that cannot be read runs
// nothing and is logged.
func SyncInstall(ctx context.Context, proc Proc, out io.Writer, log *slog.Logger) storygit.InstallFunc {
	return func(dir string, changed []string) []InstallRun {
		m, err := manifest.Load(filepath.Join(dir, manifest.File))
		if err != nil {
			log.Warn("the worktree's manifest not read, so no sub-project install runs after the sync", "component", "verify", "dir", dir, "err", err)
			return nil
		}
		return RunInstalls(ctx, proc, m.Projects, dir, changed, out)
	}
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
