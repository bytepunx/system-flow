package hostapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// main.restore (S-1096, ADR-0429) applies a stash main.stash made to the main
// checkout, given as commit, the stash's commit as main.status shows it. It
// tries the stash on the main checkout's commit in a scratch worktree first,
// and answers a MainRestored. The stash stays. Every refusal is Refused with a
// MainRestoreRefusal and changes nothing. No host action gates it, as none
// gates main.stash.
const methodMainRestore = "main.restore"

// MainRestored is main.restore's answer.
type MainRestored struct {
	Stash  string   `json:"stash"`
	Commit string   `json:"commit"`
	Paths  []string `json:"paths"`
}

// MainRestoreRefusal is the data of main.restore's refusal.
type MainRestoreRefusal struct {
	// Reason is one of the MainRestore* reasons.
	Reason string   `json:"reason"`
	Paths  []string `json:"paths,omitempty"`
}

// Why main.restore restored nothing.
const (
	MainRestoreGone        = "gone"        // no stash main.stash made is at the commit
	MainRestoreConflict    = "conflict"    // the stash conflicts with the main checkout's commit, or a new file of it was committed there since
	MainRestoreUncommitted = "uncommitted" // a file of the stash is changed, or in the way, in the main checkout
	MainRestoreRebase      = "rebase"      // the main checkout is mid-rebase
	MainRestoreMerge       = "merge"       // the main checkout is mid-merge
	MainRestoreMoved       = "moved"       // the main checkout's commit changed while the stash was tried
)

func init() {
	registerWrites(func(_ func() time.Time, git gitFor) map[string]spec { return mainRestoreSpecs(git) })
}

// mainRestoreSpecs are main.restore's table, with git from git.
func mainRestoreSpecs(git gitFor) map[string]spec {
	return map[string]spec{
		methodMainRestore: {
			build: func(_ channel.Project, raw json.RawMessage) ([]string, string, *channel.Error) {
				commit, e := mainRestoreAsk(raw)
				return []string{commit}, "", e
			},
			do: func(ctx context.Context, _ Host, p channel.Project, raw json.RawMessage) (any, *channel.Error) {
				commit, e := mainRestoreAsk(raw)
				if e != nil {
					return nil, e
				}
				return restoreMain(git(ctx), p.Root, commit)
			},
			ran: mainRestoreRan,
		},
	}
}

// mainRestoreAsk is the stash commit main.restore's params name.
func mainRestoreAsk(raw json.RawMessage) (string, *channel.Error) {
	in, e := decode[struct {
		Commit string `json:"commit"`
	}](raw)
	if e != nil {
		return "", e
	}
	if !commitName.MatchString(in.Commit) {
		return "", bad("commit is the commit of a stash main.status lists, in hex: %q is not one", in.Commit)
	}
	return in.Commit, nil
}

// restoreMain applies to the main checkout at root, through r, the stash
// main.stash made at commit, refusing as main.restore does.
func restoreMain(r execx.Runner, root, commit string) (any, *channel.Error) {
	if storygit.RebaseInProgress(r, root) {
		return nil, mainRestoreRefused(MainRestoreRebase, nil, "nothing was restored: the main checkout is mid-rebase; finish or abandon the rebase there, then restore the changes")
	}
	if mergeInProgress(r, root) {
		return nil, mainRestoreRefused(MainRestoreMerge, nil, "nothing was restored: the main checkout is mid-merge; finish or abandon the merge there, then restore the changes")
	}
	stashes, err := readMainStashes(r, root)
	if err != nil {
		return nil, failed(err)
	}
	i := slices.IndexFunc(stashes, func(s MainStashed) bool { return s.Commit == commit })
	if i < 0 {
		return nil, mainRestoreRefused(MainRestoreGone, nil, "nothing was restored: no stash that flai made is at "+shortCommit(commit)+"; it may have been dropped since, so look again at the stashes")
	}
	s := stashes[i]
	if e := overStash(r, root, s); e != nil {
		return nil, e
	}
	head, err := commitAt(r, root, "HEAD")
	if err != nil {
		return nil, mainGitFailed(root, "read the main checkout's commit", err)
	}
	if e := tryStash(r, root, head, s); e != nil {
		return nil, e
	}
	if now, err := commitAt(r, root, "HEAD"); err != nil || now != head {
		return nil, mainRestoreRefused(MainRestoreMoved, nil, "nothing was restored: the main checkout went to another commit while the stash was tried; restore the changes again")
	}
	if out, err := r.Run(root, "git", "stash", "apply", "--quiet", commit); err != nil {
		return nil, mainGitFailed(root, "apply the stash "+s.Stash, errors.New(gitSaid(out, err)))
	}
	workitem.ItemsChanged(root)
	return written(MainRestored{Stash: s.Stash, Commit: s.Commit, Paths: s.Paths})
}

// tryStash applies s in a scratch worktree at head, and refuses a conflict,
// naming the paths.
func tryStash(r execx.Runner, root, head string, s MainStashed) *channel.Error {
	return inScratch(r, root, "main-restore-", head, func(dir string) *channel.Error {
		out, err := r.Run(dir, "git", "stash", "apply", "--quiet", s.Commit)
		if err == nil {
			return nil
		}
		if paths := unmerged(r, dir); len(paths) > 0 {
			return mainRestoreRefused(MainRestoreConflict, paths, fmt.Sprintf("nothing was restored: the stash conflicts with what was committed since in %s. No button settles that: in a shell on the host, run git stash apply %s in the main checkout and resolve the files", workitem.Shorten(paths, 10), shortCommit(s.Commit)))
		}
		return mainGitFailed(root, "apply the stash "+s.Stash+" in a scratch worktree", errors.New(gitSaid(out, err)))
	})
}

// overStash refuses s where the main checkout at root has what its files would
// overwrite: a file the stash holds as new that was committed since, which no
// button settles; a file no commit has, ignored ones too, which git may write
// over without a word; and uncommitted changes to a file that was committed.
func overStash(r execx.Runner, root string, s MainStashed) *channel.Error {
	dirty, err := storygit.DirtyFiles(r, root)
	if err != nil {
		return failed(errors.New(hostRelative(root, err.Error())))
	}
	var made []string
	if _, err := commitAt(r, root, s.Commit+"^3"); err == nil {
		out, err := mainRead(r, root, "the untracked files of the stash "+s.Stash, "ls-tree", "-r", "--name-only", s.Commit+"^3")
		if err != nil {
			return failed(err)
		}
		made = outLines(out)
	}
	out, err := mainRead(r, root, "the files the main checkout has committed", "ls-tree", "-r", "--name-only", "HEAD")
	if err != nil {
		return failed(err)
	}
	at := outLines(out)
	var committed, changed, there []string
	for _, p := range s.Paths {
		switch {
		case slices.Contains(made, p) && slices.Contains(at, p):
			committed = append(committed, p)
		case fileAt(root, p, at) != "":
			there = append(there, fileAt(root, p, at))
		case slices.Contains(dirty, p):
			changed = append(changed, p)
		}
	}
	there = slices.Compact(there) // several paths of one folder may meet one file
	if len(committed) > 0 {
		return mainRestoreRefused(MainRestoreConflict, committed, fmt.Sprintf("nothing was restored: the stash holds %s as new, and the main checkout has had it committed since. No button settles that: in a shell on the host, git show %s^3:<file> prints the stash's, to bring what you need of it into the main checkout's", workitem.Shorten(committed, 10), shortCommit(s.Commit)))
	}
	if len(changed)+len(there) == 0 {
		return nil
	}
	var why []string
	if len(changed) > 0 {
		why = append(why, fmt.Sprintf("the main checkout has changes of its own to %s, which the stash would overwrite: commit them", workitem.Shorten(changed, 10)))
	}
	if len(there) > 0 {
		why = append(why, fmt.Sprintf("the main checkout has files of its own at %s, which the stash would overwrite: move them away", workitem.Shorten(there, 10)))
	}
	paths := slices.Concat(changed, there)
	slices.Sort(paths)
	return mainRestoreRefused(MainRestoreUncommitted, paths, "nothing was restored: "+strings.Join(why, "; ")+"; then restore the changes again")
}

// fileAt is what is on disk at root where the file p, or a folder of it, goes
// and is not committed: a file, or p itself when it is a folder that holds a
// file that is none of committed; "" for none.
func fileAt(root, p string, committed []string) string {
	for at := p; at != "."; at = path.Dir(at) {
		info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(at)))
		if err == nil {
			if slices.Contains(committed, at) || info.IsDir() && (at != p || !holdsOther(root, p, committed)) {
				return ""
			}
			return at
		}
	}
	return ""
}

// holdsOther reports whether the folder dir at root holds a file that is none
// of committed, or could not be read whole.
func holdsOther(root, dir string, committed []string) bool {
	return filepath.WalkDir(filepath.Join(root, filepath.FromSlash(dir)), func(at string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, at)
		if err == nil && !slices.Contains(committed, filepath.ToSlash(rel)) {
			return fs.ErrExist
		}
		return err
	}) != nil
}

// mainRestoreRefused is main.restore's refusal for reason, naming paths.
func mainRestoreRefused(reason string, paths []string, msg string) *channel.Error {
	return &channel.Error{Code: Refused, Message: msg, Data: MainRestoreRefusal{Reason: reason, Paths: paths}}
}

// mainRestoreRan is main.restore's run detail once it answered res; empty
// when res is not its answer.
func mainRestoreRan(res any) string {
	w, _ := res.(Written)
	var a MainRestored
	if json.Unmarshal(w.Data, &a) != nil || a.Stash == "" {
		return ""
	}
	return fmt.Sprintf("Restored %s from the stash %s, which is kept", strings.Join(a.Paths, ", "), a.Stash)
}
