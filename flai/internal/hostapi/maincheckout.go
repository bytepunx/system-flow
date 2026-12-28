package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// main.stash (S-1046) sets aside, in a stash of its own, the main checkout's
// uncommitted changes a dirty-main hold names, so that the landing or the
// publish it holds can go on, and the changes can be restored from the stash
// later. It takes:
//
//   - paths: the hold's paths, relative to the repository, each among the main
//     checkout's uncommitted or untracked files as git status names them file
//     by file; required, at least one.
//   - hold: the kind of hold, one lowercase word such as dirty_main; required.
//   - story: the story whose landing or acceptance the hold stops, such as
//     S-0123; optional.
//
// and, like every write, request_id. It answers a MainStash: the stash's
// name, which says which hold and when, the stash commit, and the paths set
// aside. It runs git in the project's main checkout, stashes nothing but the
// paths given (untracked ones too), and never drops, pops, or applies a
// stash. It refuses, changing nothing, a path that is not among the main
// checkout's uncommitted changes and a main checkout that is mid-rebase or
// mid-merge. No host action gates it, as none gates accept.run: the operator
// asks for it from the hold itself.
const methodMainStash = "main.stash"

// MainStash is main.stash's answer.
type MainStash struct {
	// Stash is the stash's message, as git stash list shows it after the
	// branch: flai: <hold> hold for <story> at <UTC time>.
	Stash string `json:"stash"`
	// Commit is the stash commit, from which the changes are restored.
	Commit string `json:"commit"`
	// Paths are the paths set aside, as they were asked for.
	Paths []string `json:"paths"`
}

// MainStashRefusal is the data of main.stash's refusal: why nothing was set
// aside, and the paths that were not among the uncommitted changes.
type MainStashRefusal struct {
	// Reason is one of the MainStash* reasons.
	Reason string   `json:"reason"`
	Paths  []string `json:"paths,omitempty"`
}

// Why main.stash set nothing aside.
const (
	MainStashNotUncommitted = "not_uncommitted" // a path given is not among the main checkout's uncommitted changes
	MainStashRebase         = "rebase"          // the main checkout is mid-rebase
	MainStashMerge          = "merge"           // the main checkout is mid-merge
)

// holdKind is a hold's kind as flai names one: dirty_main.
var holdKind = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// mainStashAsk is what main.stash's params ask for.
type mainStashAsk struct {
	Paths []string `json:"paths"`
	Hold  string   `json:"hold"`
	Story string   `json:"story"`
}

// mainStashSpec is main.stash, answered in flai serve's own process with git
// from git, stamped at now.
func mainStashSpec(now func() time.Time, git func(ctx context.Context) execx.Runner) spec {
	return spec{
		build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
			_, e := mainStashParams(raw)
			return nil, "", e
		},
		do: func(ctx context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
			in, e := mainStashParams(raw)
			if e != nil {
				return nil, e
			}
			return stashMain(git(ctx), p.Root, in, now())
		},
		ran: mainStashRan,
	}
}

// mainStashParams reads and checks main.stash's params.
func mainStashParams(raw json.RawMessage) (mainStashAsk, *channel.Error) {
	in, e := decode[mainStashAsk](raw)
	if e != nil {
		return in, e
	}
	if !holdKind.MatchString(in.Hold) {
		return in, bad("hold is the kind of hold whose changes are set aside, one lowercase word such as dirty_main, not %q", in.Hold)
	}
	if in.Story != "" {
		if e := needStory(in.Story); e != nil {
			return in, e
		}
	}
	if len(in.Paths) == 0 {
		return in, bad("paths are the main checkout's uncommitted files the hold names, at least one")
	}
	for _, rel := range in.Paths {
		if e := repoPath(rel); e != nil {
			return in, e
		}
	}
	return in, nil
}

// repoPath refuses rel unless it is a file's path inside the repository as
// git status names one: relative, clean, on one line, and not the
// repository itself.
func repoPath(rel string) *channel.Error {
	clean := filepath.ToSlash(filepath.Clean(rel))
	if rel == "" || clean != rel || clean == "." || filepath.IsAbs(rel) || clean == ".." || strings.HasPrefix(clean, "../") || strings.ContainsFunc(rel, unicode.IsControl) {
		return bad("%q is not a file's path inside the repository, relative to its root, as a hold names one", rel)
	}
	return nil
}

// stashMain sets aside in a stash the paths in of the main checkout at root,
// through r, named for in's hold at at, refusing as main.stash does.
func stashMain(r execx.Runner, root string, in mainStashAsk, at time.Time) (any, *channel.Error) {
	if storygit.RebaseInProgress(r, root) {
		return nil, mainStashRefused(MainStashRebase, nil, "nothing was set aside: the main checkout is mid-rebase; finish or abandon the rebase there, then set the changes aside")
	}
	if mergeInProgress(r, root) {
		return nil, mainStashRefused(MainStashMerge, nil, "nothing was set aside: the main checkout is mid-merge; finish or abandon the merge there, then set the changes aside")
	}
	dirty, err := storygit.DirtyFiles(r, root)
	if err != nil {
		return nil, failed(errors.New(hostRelative(root, err.Error())))
	}
	var clean []string
	for _, rel := range in.Paths {
		if !slices.Contains(dirty, rel) {
			clean = append(clean, rel)
		}
	}
	if len(clean) > 0 {
		return nil, mainStashRefused(MainStashNotUncommitted, clean, fmt.Sprintf("nothing was set aside: %s %s not among the main checkout's uncommitted changes; they may have been committed or set aside already, so look again at what holds the landing", strings.Join(clean, ", "), isOrAre(len(clean))))
	}
	name := stashName(in, at)
	// literal pathspecs, so that a file's name is never read as a pattern
	args := append([]string{"--literal-pathspecs", "stash", "push", "--include-untracked", "--message=" + name, "--"}, in.Paths...)
	if out, err := r.Run(root, "git", args...); err != nil {
		return nil, failed(fmt.Errorf("set aside %s in the main checkout: %w: %s", strings.Join(in.Paths, ", "), err, hostRelative(root, strings.TrimSpace(out))))
	}
	top, err := r.Run(root, "git", "log", "--walk-reflogs", "-1", "--format=%H%x00%gs", "refs/stash")
	commit, subject, _ := strings.Cut(strings.TrimSpace(top), "\x00")
	if err != nil || !strings.HasSuffix(subject, ": "+name) {
		return nil, failed(fmt.Errorf("git made no stash named %q of %s in the main checkout; its newest stash is %q", name, strings.Join(in.Paths, ", "), strings.TrimSpace(top)))
	}
	return written(MainStash{Stash: name, Commit: commit, Paths: in.Paths})
}

// stashName is the name of the stash that sets aside in's hold's changes at
// at: flai: dirty_main hold for S-0123 at 2026-12-25T01:20:00Z, without the
// story when in names none.
func stashName(in mainStashAsk, at time.Time) string {
	name := "flai: " + in.Hold + " hold"
	if in.Story != "" {
		name += " for " + in.Story
	}
	return name + " at " + at.UTC().Format(time.RFC3339)
}

// mergeInProgress reports whether a merge has stopped in the checkout at dir
// and waits to be concluded or aborted.
func mergeInProgress(r execx.Runner, dir string) bool {
	out, err := r.Run(dir, "git", "rev-parse", "-q", "--verify", "MERGE_HEAD")
	return err == nil && strings.TrimSpace(out) != ""
}

// mainStashRefused is main.stash's refusal for reason, naming paths.
func mainStashRefused(reason string, paths []string, msg string) *channel.Error {
	return &channel.Error{Code: Refused, Message: msg, Data: MainStashRefusal{Reason: reason, Paths: paths}}
}

func isOrAre(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}

// mainStashRan is main.stash's run detail once it answered res: the stash
// the changes are in, by its name, which the dashboard's Set the changes
// aside shows once its run passes; empty when res is not its answer.
func mainStashRan(res any) string {
	w, ok := res.(Written)
	if !ok {
		return ""
	}
	var a MainStash
	if json.Unmarshal(w.Data, &a) != nil || a.Stash == "" {
		return ""
	}
	return "Set aside in the stash " + a.Stash
}
