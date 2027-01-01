package storygit

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gitver"
	"github.com/bytepunx/system-flow/flai/internal/messages"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// What flai stream sync reads of a story's worktree before and after it
// rebases (ADR-0069): agents never rebase by hand, so sync refuses a worktree
// it could leave in a state that loses work, and names what stopped it.

// Uncommitted lists the paths in the worktree at dir with uncommitted
// changes, tracked and untracked, as git status --porcelain names them (an
// untracked folder is one path).
func Uncommitted(r execx.Runner, dir string) ([]string, error) {
	st, err := r.Run(dir, "git", "status", "--porcelain")
	if err != nil {
		return nil, err
	}
	return workitem.PorcelainPaths(st), nil
}

// RebaseInProgress reports whether a rebase has stopped in the worktree at
// dir and waits to be continued or aborted.
func RebaseInProgress(r execx.Runner, dir string) bool {
	_, ok := rebaseStateDir(r, dir)
	return ok
}

// rebaseStateDir is the folder in the worktree at dir's git directory where
// the rebase waiting there keeps its state, rebase-merge or rebase-apply;
// ok is false when no rebase waits.
func rebaseStateDir(r execx.Runner, dir string) (string, bool) {
	for _, state := range []string{"rebase-merge", "rebase-apply"} {
		p, err := r.Run(dir, "git", "rev-parse", "--git-path", state)
		if err != nil || p == "" {
			continue
		}
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		if _, err := os.Stat(p); err == nil {
			return p, true
		}
	}
	return "", false
}

// waitingRebase is what a rebase waiting in a worktree recorded when it
// started, read from its state in the worktree's git directory (ADR-0294).
type waitingRebase struct {
	onto    string // the commit it rebases onto
	oldHead string // the branch's head before it, orig-head
}

// readWaitingRebase reads the rebase waiting in the worktree at dir and
// checks that it is a rebase of branch: its state's head-name is
// refs/heads/<branch>, and it holds onto and orig-head (ADR-0294). The error
// says what it is instead.
func readWaitingRebase(r execx.Runner, dir, branch string) (waitingRebase, error) {
	state, ok := rebaseStateDir(r, dir)
	if !ok {
		return waitingRebase{}, fmt.Errorf("no rebase waits in %s", dir)
	}
	read := func(name string) string {
		data, err := os.ReadFile(filepath.Join(state, name))
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(data))
	}
	if head := read("head-name"); head != "refs/heads/"+branch {
		if head == "" {
			head = "a branch its state does not name"
		}
		return waitingRebase{}, fmt.Errorf("the rebase waiting there is of %s, not of %s", head, branch)
	}
	w := waitingRebase{onto: read("onto"), oldHead: read("orig-head")}
	var lacks []string
	if w.onto == "" {
		lacks = append(lacks, "the commit it rebases onto")
	}
	if w.oldHead == "" {
		lacks = append(lacks, "the branch's head before it")
	}
	if len(lacks) > 0 {
		return waitingRebase{}, fmt.Errorf("the rebase waiting there does not record %s in %s", strings.Join(lacks, " or "), state)
	}
	return w, nil
}

// ResolvedStop answers what keeps the stop of the rebase of branch waiting in
// the worktree at dir from being resolved and staged, so that flai stream
// sync may continue it (ADR-0294): the paths left unmerged, the staged files
// that hold a conflict marker, and the tracked files changed and not staged,
// sorted, none when the stop is resolved. An error says why the sync cannot
// continue the rebase whatever is staged: none waits, it is not branch's own,
// its state lacks what the sync reads, or git cannot read the worktree.
func ResolvedStop(r execx.Runner, dir, branch string) (unresolved []string, err error) {
	if _, err := readWaitingRebase(r, dir, branch); err != nil {
		return nil, err
	}
	return unresolvedPaths(r, dir)
}

// leftoverMarker is a line git diff --check prints for a staged line that
// opens, divides, or closes a conflict, which names the path.
var leftoverMarker = regexp.MustCompile(`^(.+):\d+: leftover conflict marker$`)

// unresolvedPaths is the paths in the worktree at dir that keep a rebase's
// stop unresolved: unmerged, staged with a conflict marker, or tracked and
// changed but not staged, sorted and each once.
func unresolvedPaths(r execx.Runner, dir string) ([]string, error) {
	unstaged, err := nameOnly(r, dir, "-c", "core.quotePath=false", "diff", "--name-only")
	if err != nil {
		return nil, fmt.Errorf("list the unmerged and unstaged paths in %s: %w", dir, err)
	}
	// git diff --check exits non-zero for whitespace errors too, so only the
	// lines naming a conflict marker count; an exit that is not git's verdict
	// on the diff, as one where git cannot read the index, is an error
	out, err := r.Run(dir, "git", "-c", "core.quotePath=false", "diff", "--cached", "--check", "--no-color")
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() > 2) {
		return nil, fmt.Errorf("check the staged files in %s for conflict markers: %w", dir, err)
	}
	paths := unstaged // git diff --name-only names the unmerged paths too
	for _, l := range strings.Split(out, "\n") {
		if m := leftoverMarker.FindStringSubmatch(strings.TrimSpace(l)); m != nil {
			paths = append(paths, m[1])
		}
	}
	sort.Strings(paths)
	return slices.Compact(paths), nil
}

// ContinueRebase continues the rebase stopped in the worktree at dir once
// its conflicts are resolved and staged, keeping each commit's message with
// no editor (ADR-0098). It returns git's error when the rebase stops again,
// which RebaseInProgress then reports waiting.
func ContinueRebase(r execx.Runner, dir string) error {
	_, err := r.Run(dir, "git", "-c", "core.editor=true", "rebase", "--continue")
	return err
}

// AbortRebase aborts the rebase stopped in the worktree at dir with git
// rebase --abort and checks that it put branch back as it was before the
// rebase: checked out at its own head, no rebase waiting, and nothing
// uncommitted (ADR-0189). An error names what is left and how to clear it.
func AbortRebase(r execx.Runner, dir, branch string) error {
	if _, err := r.Run(dir, "git", "rebase", "--abort"); err != nil {
		return fmt.Errorf("abort the rebase of %s in %s: %w; run git rebase --abort there", branch, dir, err)
	}
	if RebaseInProgress(r, dir) {
		return fmt.Errorf("the rebase of %s in %s still waits after git rebase --abort; run git rebase --abort there", branch, dir)
	}
	head, err := r.Run(dir, "git", "symbolic-ref", "--quiet", "--short", "HEAD")
	if head = strings.TrimSpace(head); err != nil || head != branch {
		return fmt.Errorf("after the rebase of %s was aborted, %s has %q checked out, not %s; run git checkout %s there", branch, dir, head, branch, branch)
	}
	dirty, err := Uncommitted(r, dir)
	if err != nil {
		return fmt.Errorf("read what is uncommitted in %s after the rebase of %s was aborted: %w", dir, branch, err)
	}
	if len(dirty) > 0 {
		return fmt.Errorf("after the rebase of %s was aborted, %s has uncommitted changes in %s; commit or discard them there", branch, dir, workitem.Shorten(dirty, 10))
	}
	return nil
}

// SentBackAuthor moves a story an acceptance, whoever made it, sent back
// over a rebase it could not settle to in-progress, and opens the thread that
// tells its agent (ADR-0248).
const SentBackAuthor = "flai"

// SentBackPrefix begins the title of that thread, by which flai serve finds
// it to start the story's agent and to resolve it once the story is back in
// review (ADR-0248).
const SentBackPrefix = "Acceptance sent back: "

// SentBackTitle is that thread's title for branch, whose rebase onto base
// stopped on conflicts in paths, at most three of them named.
func SentBackTitle(branch, base string, paths []string) string {
	what := fmt.Sprintf("%s stopped rebasing onto %s", branch, base)
	if len(paths) > 0 {
		what += " on conflicts in " + workitem.Shorten(paths, 3)
	}
	return SentBackPrefix + what
}

// Conflicts lists the paths left unmerged in the worktree at dir, which a
// stopped rebase waits for an agent to resolve and git add.
func Conflicts(r execx.Runner, dir string) []string {
	out, err := r.Run(dir, "git", "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil
	}
	var paths []string
	for _, f := range strings.Split(out, "\n") {
		if f = strings.TrimSpace(f); f != "" {
			paths = append(paths, f)
		}
	}
	return paths
}

// Why a sync did not rebase a story's branch, as SyncResult.Stopped says it.
const (
	// StopUncommitted refuses a worktree with uncommitted changes, touching
	// nothing.
	StopUncommitted = "uncommitted"
	// StopRebaseInProgress refuses a worktree where a rebase already waits,
	// touching nothing: one whose stop is not resolved and staged, one that is
	// not the branch's own, or any, for Rebase without Resume (ADR-0294).
	StopRebaseInProgress = "rebase-in-progress"
	// StopConflicts is this sync's rebase, stopped on conflicts and left in
	// progress for the agent.
	StopConflicts = "conflicts"
	// StopGitError is this sync's rebase, stopped by an error of git's with
	// no path in conflict, as when git cannot write the main checkout's .git,
	// and left in progress for the agent (I-0272).
	StopGitError = "git-error"
)

// gitStopOnto and gitStopSays frame what git said in the headline flai
// stream sync gives a StopGitError: GitStopHeadline writes it and
// GitStopSaid reads it back, so that the two never drift apart.
const (
	gitStopOnto = " was not synced: the rebase onto "
	gitStopSays = " stopped with no path in conflict; git said: "
)

// GitStopHeadline is the headline flai stream sync's report gives when git
// stopped the rebase of branch onto base with no path in conflict, with what
// git said (I-0272).
func GitStopHeadline(branch, base, said string) string {
	return branch + gitStopOnto + base + gitStopSays + said
}

// GitStopSaid is what git said in the GitStopHeadline line of report that
// names branch, trimmed; "" when report has no such line.
func GitStopSaid(report, branch string) string {
	for _, line := range strings.Split(report, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, branch+gitStopOnto) {
			continue
		}
		if _, said, ok := strings.Cut(line, gitStopSays); ok {
			return strings.TrimSpace(said)
		}
	}
	return ""
}

// gitSaid is what git said in err, a Runner's error: its error and fatal
// lines, in order and each once, joined by "; ", or the error's first line
// when git printed none.
func gitSaid(err error) string {
	lines := strings.Split(err.Error(), "\n")
	var said []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if (strings.HasPrefix(l, "error: ") || strings.HasPrefix(l, "fatal: ")) && !slices.Contains(said, l) {
			said = append(said, l)
		}
	}
	if len(said) == 0 {
		return strings.TrimSpace(lines[0])
	}
	return strings.Join(said, "; ")
}

// branchUnmovable reads branch's head in the worktree at dir and says why git
// cannot update its ref there, as git rebase --abort must to put the branch
// back, "" when it can; head is "" when git cannot read it. It asks git to
// update the ref from its head to that same head: git takes the ref's lock in
// the common dir, as the abort does, and since the value does not change it
// writes neither the ref nor its reflog, so nothing is changed (I-0272).
func branchUnmovable(r execx.Runner, dir, branch string) (head, why string) {
	ref := "refs/heads/" + branch
	head, err := r.Run(dir, "git", "rev-parse", "--verify", "--quiet", ref)
	if err != nil {
		return "", "its head cannot be read: " + gitSaid(err)
	}
	if _, err := r.Run(dir, "git", "update-ref", ref, head, head); err != nil {
		return head, gitSaid(err)
	}
	return head, ""
}

// GeneratedFile is a committed file flai writes from others, so a rebase
// stopped on it alone is resolved by writing it again (ADR-0098).
type GeneratedFile struct {
	Path string // relative to the repository root, as git names it
	// Regenerate writes the file again in the story's worktree as it is
	// then: at a stop, or at the branch's head once the rebase finishes.
	Regenerate func() error
	// From says whether a merged file, as git names it, is one the file is
	// written from, so that a stop that merges it writes the file again; nil
	// is none.
	From func(path string) bool
	// Same says whether the file written equals the head's for what it
	// holds, so that a write that changes only when it was written is no
	// change (ADR-0286); nil is byte-equal.
	Same func(head, written string) bool
}

// MergedFiles is the committed files flai merges itself from a stopped
// rebase's three versions, as it merges an issue file by its instances
// (ADR-0126). The zero value merges none.
type MergedFiles struct {
	// Match says whether flai merges the path, as git names it.
	Match func(path string) bool
	// Merge writes the path merged in the story's worktree from the stop's
	// three index stages; an error leaves the stop to the agent.
	Merge func(path string) error
}

// Folded is an issue the branch added that a sync folded into the main
// branch's issue of the same title (ADR-0126).
type Folded struct {
	From string `json:"from"` // the branch's issue, I-nnnn, now gone
	Into string `json:"into"` // the main branch's issue it went into
}

// FoldFunc folds what the branch added into what the base branch has once a
// rebase onto base is clean, in the story's worktree, and returns the folds
// and the paths it wrote or deleted, as git names them.
type FoldFunc func(base string) ([]Folded, []string, error)

// Files is the committed files a rebase of a story's branch resolves itself:
// the generated files it writes again, the files it merges, the shared
// markdown files it merges by sections and the Go files it merges by
// top-level declarations, the work item files it merges by their move notes,
// and the fold after a clean rebase (ADR-0098, ADR-0126, ADR-0175, ADR-0326,
// S-0922).
type Files struct {
	// Generated is every generated file: a stop on them and merged files
	// alone is continued, and the trial merge leaves them out of a pair's
	// conflicts.
	Generated []GeneratedFile
	// Merged is the files a stop on them and generated files alone merges,
	// which the trial merge leaves out of a pair's conflicts too.
	Merged MergedFiles
	// Shared is the files that a stop on them, merged files, and generated
	// files alone merges with a merge that can fail, Merged taking a path
	// both match: the shared markdown files by sections and the Go files by
	// top-level declarations. Since the merge can fail, the trial merge still
	// reports them in a pair's conflicts (ADR-0175, ADR-0326).
	Shared MergedFiles
	// Fold runs after a clean rebase; nil folds nothing.
	Fold FoldFunc
	// items is the work item files a stop on them and the files above alone
	// merges with MergeWorkItem, a merge that can fail, when neither Merged
	// nor Shared takes them: ContinueOverResolved sets it for the checkout
	// whose rebase stopped (S-0922). The trial merge still reports them in a
	// pair's conflicts, as it does the shared files.
	items MergedFiles
}

// merges says whether path is one of the files flai merges.
func (f Files) merges(path string) bool { return f.Merged.Match != nil && f.Merged.Match(path) }

// mergesShared says whether path is a shared file flai merges by sections
// or by declarations: one Shared matches and Merged does not.
func (f Files) mergesShared(path string) bool {
	return !f.merges(path) && f.Shared.Match != nil && f.Shared.Match(path)
}

// mergesItem says whether path is a work item file flai merges by its move
// notes: one items matches and neither Merged nor Shared does.
func (f Files) mergesItem(path string) bool {
	return !f.merges(path) && !f.mergesShared(path) && f.items.Match != nil && f.items.Match(path)
}

// merge writes path merged at the stop, with Merged when it matches, with
// Shared when it matches, and with items otherwise.
func (f Files) merge(path string) error {
	switch {
	case f.merges(path):
		return f.Merged.Merge(path)
	case f.mergesShared(path):
		return f.Shared.Merge(path)
	}
	return f.items.Merge(path)
}

// resolves says whether a stop on path is flai's to resolve: a generated
// file, one it merges, a shared file it merges by sections or by
// declarations, or a work item file it merges by its move notes.
func (f Files) resolves(path string) bool {
	return f.merges(path) || f.mergesShared(path) || f.mergesItem(path) ||
		slices.ContainsFunc(f.Generated, func(g GeneratedFile) bool { return g.Path == path })
}

// Unresolved is paths less the generated files and the files flai merges,
// as the trial merge and the conflict log report a stop's paths: a shared
// markdown file, a Go file, and a work item file stay among them, since their
// merges by sections, by declarations, and by move notes can fail (ADR-0175,
// ADR-0326, S-0922).
func (f Files) Unresolved(paths []string) []string { return withoutResolved(paths, f) }

// generatedPaths is the generated files' paths.
func (f Files) generatedPaths() []string {
	out := make([]string, 0, len(f.Generated))
	for _, g := range f.Generated {
		out = append(out, g.Path)
	}
	return out
}

// Stages reads the three versions of path, as git names it, that the rebase
// stopped in the worktree at dir holds in its index: the merge base's (stage
// 1), ours, the branch being rebased onto (stage 2), and theirs, the commit
// being replayed (stage 3). The runner trims what it reads, so each version
// is given back ending in one newline, as a text file does. A stage the index
// lacks, as when one side deleted the path, is an error.
func Stages(r execx.Runner, dir, path string) (base, ours, theirs string, err error) {
	var v [3]string
	for i := range v {
		out, err := r.Run(dir, "git", "show", fmt.Sprintf(":%d:%s", i+1, path))
		if err != nil {
			return "", "", "", fmt.Errorf("read stage %d of %s in %s: %w; resolve %s by hand", i+1, path, dir, err, path)
		}
		if out != "" {
			out += "\n"
		}
		v[i] = out
	}
	return v[0], v[1], v[2], nil
}

// SyncOptions is what Sync works with.
type SyncOptions struct {
	Runner execx.Runner
	Repo   *workitem.Repo
	Story  *workitem.Item
	// Now dates the conflict messages Sync writes and the conversations and
	// old conflict threads it closes.
	Now time.Time
	// Files is what the rebase resolves itself: the generated files, the
	// files it merges, the shared markdown files it merges by sections and
	// the Go files by declarations, and the fold after a clean rebase.
	Files Files
	// Fix runs the project's fix commands over the files the branch changes
	// after the clean rebase and fold; nil fixes nothing.
	Fix FixFunc
	// Install runs the sub-projects' install commands in the worktree over
	// the paths a clean rebase brought in from the main branch, after the
	// lint fix (ADR-0354); nil installs nothing, as flai accept's Rebase and
	// the merge queue leave it.
	Install InstallFunc
	// Again is the command a stop tells the agent to run once it is
	// resolved; flai stream sync <story> when empty.
	Again string
	// Job is the id of the job of flai serve's this sync runs in, which
	// flai stream sync takes from closeout.JobEnv: Sync does not refuse for
	// its own job (I-0424). Empty refuses for any job of the story's.
	Job string
	// Resume continues a rebase of the story's branch found waiting on a stop
	// the agent resolved and staged, as Sync sets it (ADR-0294); without it,
	// as flai accept and the merge queue call Rebase, a rebase in progress is
	// refused.
	Resume bool
	// Merger hands a stop on conflicts the rebase cannot settle to the
	// merger while it can run, and continues the rebase once every file of
	// the story's rebase merge is approved (ADR-0400); nil leaves every stop
	// to the agent.
	Merger *Merger
	// Log takes what Sync does and what it could not; nil discards it.
	Log *slog.Logger
}

// BranchCheck is how another open story's branch merges with this one.
type BranchCheck struct {
	Story     string   `json:"story"`
	Status    string   `json:"status"`
	Branch    string   `json:"branch"`
	Clean     bool     `json:"clean"`
	Conflicts []string `json:"conflicts"`
	// Conversation is the pair's conversation that tells of the conflict,
	// when the two conflict (ADR-0121).
	Conversation string `json:"conversation,omitempty"`
	// Thread is the old conflict thread of the pair this sync resolved, when
	// the two merge cleanly.
	Thread string `json:"thread,omitempty"`
}

// SyncResult is what a sync did to a story's branch and what its checks
// found. Synced is false and Stopped says why when the rebase was refused or
// stopped; the checks run only after a clean rebase.
type SyncResult struct {
	Story    string `json:"story"`
	Branch   string `json:"branch"`
	Base     string `json:"base"`
	Worktree string `json:"worktree"` // relative to the main checkout
	Synced   bool   `json:"synced"`
	// Resumed is whether this sync continued a rebase it found waiting on a
	// stop the agent resolved and staged, rather than starting one (ADR-0294).
	Resumed bool   `json:"resumed"`
	Stopped string `json:"stopped,omitempty"` // StopUncommitted, StopRebaseInProgress, StopConflicts, or StopGitError
	// Uncommitted is the worktree's uncommitted paths, when they refused it.
	Uncommitted []string `json:"uncommitted"`
	// Conflicts is the paths the waiting rebase stopped on.
	Conflicts []string `json:"conflicts"`
	// RebaseError is what git said when it stopped this sync's rebase with no
	// path in conflict (StopGitError, I-0272).
	RebaseError string `json:"rebase_error,omitempty"`
	Continue    string `json:"continue,omitempty"`
	Abort       string `json:"abort,omitempty"` // "" when there is nothing to abort
	// AbortUnsafe is why git cannot update the branch's ref in the worktree,
	// as when the main checkout's .git is read-only there, so that git rebase
	// --abort would leave HEAD detached; Abort then names the way back
	// (I-0272). "" when the abort puts the branch back.
	AbortUnsafe string `json:"abort_unsafe,omitempty"`
	// Regenerated is the generated files written again to continue the
	// rebase, once for each stop on them alone.
	Regenerated []string `json:"regenerated"`
	// RegeneratedAtHead is the generated files written again at the branch's
	// head once a rebase that wrote one at a stop finished, and committed on
	// the branch because they differed from the head's (ADR-0286).
	RegeneratedAtHead []string `json:"regenerated_at_head"`
	// Merged is the files merged to continue the rebase, the shared files
	// merged by sections or by declarations among them, once for each stop on
	// them (ADR-0126, ADR-0175, ADR-0326).
	Merged []string `json:"merged"`
	// Changelogs is the CHANGELOG.md files the clean rebase left otherwise
	// than main's file with the branch's own lines under its top
	// "## Unreleased", written so and committed on the branch (ADR-0257).
	Changelogs []string `json:"changelogs"`
	// Imports is the files the clean rebase left with an import twice that
	// main and the branch both added, whose copy of the branch's was taken
	// out and that committed on the branch (ADR-0437).
	Imports []string `json:"imports"`
	// Folded is what the fold after the clean rebase folded and committed on
	// the branch (ADR-0126).
	Folded []Folded `json:"folded"`
	// Fixed is the files the lint fix after the clean rebase rewrote and
	// committed on the branch (S-0367).
	Fixed []string `json:"fixed"`
	// Installs is each sub-project install command the sync ran in the
	// worktree for a path the clean rebase brought in from the main branch,
	// failed ones among them (ADR-0354).
	Installs []InstallRun `json:"installs"`
	// Branches is the trial merge with every other open story's branch.
	Branches []BranchCheck `json:"branches"`
	// TrialMergeSkipped says why the trial merge did not run, when it did not.
	TrialMergeSkipped string `json:"trial_merge_skipped,omitempty"`
	// TrialMergeFailed says why the trial merge did not run to its end, when
	// git could not run it, as when it cannot write the main checkout's .git,
	// or another check of the branch failed; Branches holds the pairs merged
	// before it (I-0272).
	TrialMergeFailed string `json:"trial_merge_failed,omitempty"`
	// Outside is the paths the branch changed outside the story's claim.
	Outside []string `json:"outside_touches"`
	// Merge is the story's rebase merge the merger has, when this sync
	// handed its stop on conflicts to the merger or found the merge open
	// with files not approved yet; the rebase waits in the worktree
	// (ADR-0400).
	Merge *MergeReport `json:"merge,omitempty"`
	// MergeFinished is how the story's rebase merge this sync found open
	// ended, MergeCompleted or MergeAborted, when it ended it.
	MergeFinished string `json:"merge_finished,omitempty"`
	// MergerOff is why a stop on conflicts was left to the agent and not
	// handed to the merger: it cannot run, or the stop could not be
	// recorded (ADR-0400 §6). "" when it was handed, or no Merger was given.
	MergerOff string `json:"merger_off,omitempty"`
}

// RebaseInProgress reports whether the result leaves a rebase waiting in the
// worktree, whether this sync stopped it or found it.
func (s SyncResult) RebaseInProgress() bool {
	return s.Stopped == StopRebaseInProgress || s.Stopped == StopConflicts || s.Stopped == StopGitError
}

// Sync rebases the story's branch onto the main branch inside its worktree,
// without stashing (ADR-0069), as flai stream sync does. It refuses, touching
// nothing, a worktree with uncommitted changes. A rebase of the branch found
// waiting on a stop the agent resolved and staged it continues, as Rebase
// with Resume does, and refuses, touching nothing, one whose stop is not
// (ADR-0294). A stop whose conflicts are all generated files, files flai
// merges, markdown files inside the manifest's claims.shared it merges by
// sections, and Go files it merges by top-level declarations it resolves and
// continues (ADR-0098, ADR-0126, ADR-0175, ADR-0326); on any other conflict,
// or a shared file its merge does not settle, the rebase is left in progress
// for the agent, or, while o.Merger can run, for the merger, recorded as the
// story's rebase merge, which a later sync continues once every file of it
// is approved, refusing until then with what waits (ADR-0400). Once a
// rebase that wrote a
// generated file again at a stop finishes, it writes every generated file
// again at the branch's head, from the files there, and commits those that
// differ from the head's, so that a later commit replayed cleanly over a file
// written at a stop does not leave it stale (ADR-0286). A refusal or a stop
// is a result, with how to continue and abort; an error is a sync that could
// not be tried, a rebase git failed without stopping, generated files written
// again at the head but not committed, or a fold written but
// not committed, or a lint fix written but not committed. After a clean
// rebase it puts the branch's own changelog lines back under the main
// branch's top "## Unreleased" (ADR-0257), takes out the branch's copy of an
// import both added (ADR-0437), folds what the branch added into
// what the main branch has,
// committing the fold on the branch, runs the project's fix commands over the
// files the branch changes, committing what they rewrote (S-0367), runs
// o.Install over the paths the rebase brought in from the main branch, a
// failed install warned of and the sync standing (ADR-0354), then
// trial-merges the branch with
// every other open story's, telling each conflicting pair in its
// conversation (ADR-0121), and lists what the branch changed outside the
// story's claim; a check that fails then is logged, the sync stands, and the
// result holds what the checks found before it failed and, in
// TrialMergeFailed, why the trial merge did not run to its end (I-0272). A
// rebase git stops with no path in conflict, as when it cannot write the main
// checkout's .git, is a StopGitError with what git said (I-0272). A rebase stopped on
// conflicts, and each conflict message a trial merge sends or changes, is a
// line of the conflict log (S-0337). Before any of it, it refuses, touching
// nothing, while another job of the story's runs in its worktree, as
// JobRefusal says (I-0424).
func Sync(o SyncOptions) (SyncResult, error) {
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	if err := JobRefusal(o.Repo, o.Story.ID, o.Job, again(o)); err != nil {
		return SyncResult{Story: o.Story.ID, Branch: Branch(o.Story.ID)}, err
	}
	o.Resume = true
	res, err := Rebase(o)
	if err == nil && res.Stopped == StopConflicts {
		recordConflict(o, Conflict{Story: o.Story.ID, Where: WhereSync, Paths: res.Conflicts})
	}
	if err != nil || !res.Synced {
		return res, err
	}
	if err := checkSync(o, &res); err != nil {
		// I-0272: a sync whose trial merge did not run never reads clean
		if res.TrialMergeFailed == "" {
			res.TrialMergeFailed = "a check of the branch failed: " + gitSaid(err)
		}
		o.Log.Warn("story branch checks failed after the rebase", "component", "git", "story", o.Story.ID, "err", err)
		return res, nil
	}
	if res.TrialMergeSkipped != "" {
		return res, nil
	}
	tellConflicts(o, &res)
	if err := resolveConflictThreads(o, &res); err != nil {
		o.Log.Warn("old conflict threads not resolved", "component", "threads", "story", o.Story.ID, "err", err)
	}
	return res, nil
}

// JobRefusal is why story's branch must not be synced now: nil while no job
// of flai serve's runs for the story, or while the one that runs is own, the
// caller's job, as closeout.JobEnv names it to the processes the job starts;
// otherwise an error naming the job,
// its kind, and its log, and saying to wait for it to end, then run again,
// the command that syncs, and ask for the close-out again. A close-out,
// rebase and resolve, or state job runs its tiers in the story's worktree, and
// a rebase under it changes the files they read and loses the run (I-0424).
// A job whose flai serve has ended refuses nothing. again is the command
// that syncs; flai stream sync <story> when empty.
func JobRefusal(repo *workitem.Repo, story, own, again string) error {
	if again == "" {
		again = "flai stream sync " + story
	}
	j, err := jobRunning(repo, story, own)
	if err != nil {
		return fmt.Errorf("read whether a job of %s's runs before syncing %s: %w", story, Branch(story), err)
	}
	if j == nil {
		return nil
	}
	return fmt.Errorf("%s's %s %s runs in its worktree, so %s is not synced: a rebase now would change the files its tiers read and lose its run (I-0424); its log is %s. "+
		"Wait for the job's verified event (the MCP tool wait_for_events), or for it to end, then run %s again and ask for the close-out again",
		story, jobKind(*j), j.ID, Branch(story), jobLog(repo, *j), again)
}

// jobKind names the kind of job j is, as a refusal names it.
func jobKind(j closeout.Job) string {
	switch j.Kind {
	case closeout.KindResolve:
		return "rebase and resolve job"
	case closeout.KindState:
		return "state job for " + j.State
	}
	return "close-out job"
}

// Rebase is Sync's rebase, fold, lint fix, and install, the last only with
// o.Install, without the checks after them,
// as flai accept runs it before merging the branch. Once a rebase that wrote
// a generated file again at a stop finishes, it writes every generated file
// again at the branch's head and commits those that differ from the head's
// (ADR-0286). After a clean rebase it
// puts the branch's own changelog lines back under the main branch's top
// "## Unreleased", committing that on the branch (ADR-0257), and takes out the
// branch's copy of an import both added, committing that too (ADR-0437). It takes the
// main branch's head once, as a commit, and rebases onto, settles, and folds
// against that commit, so a commit main gains while it runs is none of the
// branch's (I-0338, I-0335). A rebase already waiting in the worktree it refuses, touching
// nothing, unless o.Resume is set, as Sync sets it: then it continues one of
// the branch whose stop the agent resolved and staged, settles the stops
// after it as its own rebase does, and runs the same steps after the clean
// rebase, against the commit that rebase is onto and from the branch's head
// before it, both read from git's rebase state (ADR-0294). With o.Merger, a
// stop on conflicts it cannot settle goes to the merger while it can run, a
// waiting rebase whose rebase merge has files not approved is refused naming
// them, and the merge is finished once its rebase completes, or found
// finished or aborted outside the sync (ADR-0400). It writes no line
// of the conflict log, which its caller writes with where the stop was met.
func Rebase(o SyncOptions) (SyncResult, error) {
	if o.Log == nil {
		o.Log = slog.New(slog.DiscardHandler)
	}
	repo, id := o.Repo, o.Story.ID
	path := repo.WorktreePath(id)
	res := SyncResult{Story: id, Branch: Branch(id), Worktree: relPath(repo.MainRoot, path),
		Uncommitted: []string{}, Conflicts: []string{}, Regenerated: []string{}, RegeneratedAtHead: []string{}, Merged: []string{}, Changelogs: []string{}, Imports: []string{}, Folded: []Folded{}, Fixed: []string{}, Installs: []InstallRun{}, Branches: []BranchCheck{}, Outside: []string{}}
	if _, err := os.Stat(path); err != nil {
		return res, fmt.Errorf("%s has no worktree at %s; open one with flai stream open %s", id, res.Worktree, id)
	}
	base, err := MainBranch(o.Runner, repo.MainRoot)
	if err != nil {
		return res, err
	}
	res.Base = base
	if RebaseInProgress(o.Runner, path) {
		if o.Resume {
			return resume(o, path, res)
		}
		return stopped(o, res, StopRebaseInProgress, Conflicts(o.Runner, path), ""), nil
	}
	// ADR-0400: a merge left open while no rebase waits is one whose rebase
	// was finished or aborted outside the sync
	settleGoneMerge(o, path, &res)
	dirty, err := Uncommitted(o.Runner, path)
	if err != nil {
		return res, err
	}
	if len(dirty) > 0 {
		res.Stopped, res.Uncommitted = StopUncommitted, dirty
		res.Continue = fmt.Sprintf("commit them on %s (or stash them), then run %s again", res.Branch, again(o))
		return res, nil
	}
	// I-0338: main's head, read once, so that every step below reads the
	// same main as the rebase, however main moves meanwhile
	onto, err := o.Runner.Run(path, "git", "rev-parse", "--verify", base+"^{commit}")
	if err != nil {
		return res, fmt.Errorf("read the head of %s in %s to rebase %s onto: %w; check that %s names a commit there, then run %s again", base, res.Worktree, res.Branch, err, base, again(o))
	}
	// ADR-0257, ADR-0437: where the branch left main, to find what it added
	oldBase, err := o.Runner.Run(path, "git", "merge-base", onto, "HEAD")
	if err != nil {
		o.Log.Warn("the branch's base not read, so its changelog lines are not put back under Unreleased and no doubled import is taken out", "component", "git", "story", id, "err", err)
		oldBase = ""
	}
	// ADR-0257, ADR-0437: the branch before the rebase, to find what it added
	oldHead, err := o.Runner.Run(path, "git", "rev-parse", "HEAD")
	if err != nil {
		o.Log.Warn("the branch's head not read, so its changelog lines are not put back under Unreleased and no doubled import is taken out", "component", "git", "story", id, "err", err)
		oldHead = ""
	}
	if _, rerr := o.Runner.Run(path, "git", "rebase", onto); rerr != nil {
		if waits, err := settleStops(o, path, rerr, &res); waits || err != nil {
			return res, err
		}
	}
	return afterClean(o, path, onto, oldBase, oldHead, res)
}

// resume continues the rebase of the story's branch found waiting in its
// worktree at path once the agent resolved and staged its stop, and settles
// it as Rebase settles its own (ADR-0294). A stop not resolved, a rebase not
// the branch's own, or one whose state lacks onto or orig-head is refused,
// touching nothing, naming the paths or what is wrong.
func resume(o SyncOptions, path string, res SyncResult) (SyncResult, error) {
	w, err := readWaitingRebase(o.Runner, path, res.Branch)
	if err != nil {
		res = stopped(o, res, StopRebaseInProgress, Conflicts(o.Runner, path), "")
		res.Continue = fmt.Sprintf("in %s, %s, so the sync cannot continue it: run git rebase --abort there, then run %s again to rebase afresh", res.Worktree, err, again(o))
		return res, nil
	}
	// ADR-0400 §4: a stop the merger has is resolved once every file of the
	// story's rebase merge is approved, and flai stages them
	merge, open := openMerge(o)
	if open && len(merge.Pending) > 0 {
		res = stopped(o, res, StopRebaseInProgress, merge.Pending, "")
		res.Merge = mergeReport(o.Story.ID, merge, false)
		res.Continue = mergerWaits(o, merge.Pending)
		// ADR-0400 §6: a merger that can no longer run leaves the merge
		// waiting on no one, so the agent is told the way back to its own
		// resolution: abort, and the next sync leaves the stop to it
		if ok, why := o.Merger.CanRun(); !ok {
			res.MergerOff = why
			res.Continue += fmt.Sprintf("; the merger cannot run now, so to resolve the conflicts yourself, abort the rebase and run %s again, which leaves its stop to you while the merger cannot run", again(o))
		}
		return res, nil
	}
	if open {
		if err := o.Merger.Stage(); err != nil {
			return res, fmt.Errorf("stage the approved files of %s's rebase merge in %s: %w; then run %s again", o.Story.ID, res.Worktree, err, again(o))
		}
	}
	unresolved, err := unresolvedPaths(o.Runner, path)
	if err != nil {
		return res, err
	}
	if len(unresolved) > 0 {
		return stopped(o, res, StopRebaseInProgress, unresolved, ""), nil
	}
	// ADR-0257: where the branch left main and its head, as they were when
	// the rebase started
	oldBase, err := o.Runner.Run(path, "git", "merge-base", w.onto, w.oldHead)
	if err != nil {
		o.Log.Warn("the branch's base not read, so its changelog lines are not put back under Unreleased and no doubled import is taken out", "component", "git", "story", o.Story.ID, "err", err)
		oldBase = ""
	}
	res.Resumed = true
	o.Log.Info("rebase resolved by the agent continued", "component", "git", "story", o.Story.ID, "onto", w.onto, "merge", open)
	if rerr := ContinueRebase(o.Runner, path); rerr != nil {
		if waits, err := settleStops(o, path, rerr, &res); waits || err != nil {
			return res, err
		}
	}
	return afterClean(o, path, w.onto, oldBase, w.oldHead, res)
}

// settleStops settles, with continueOverGenerated, the rebase in the story's
// worktree at path that stopped with rerr, git's error, and answers whether
// it is left waiting for the agent, or for the merger, which handToMerger
// hands a stop on conflicts to while it can run (ADR-0400), *res then saying
// why; a stop the merger's record settled whole it continues, and settles
// the stops after it the same way. An error is a rebase git failed without
// stopping, or a continue that did.
func settleStops(o SyncOptions, path string, rerr error, res *SyncResult) (waits bool, err error) {
	for {
		if !RebaseInProgress(o.Runner, path) {
			return false, rerr
		}
		s, err := continueOverGenerated(o, path, res)
		if err != nil {
			return false, err
		}
		switch {
		case s.Waits && len(s.Conflicts) > 0:
			*res = stopped(o, *res, StopConflicts, s.Conflicts, "")
			// ADR-0400: the merger takes the stop while it can run; one whose
			// files flai's merge settled whole is continued here
			next, err := handToMerger(o, path, res)
			if err != nil {
				return true, err
			}
			if next {
				res.Stopped, res.Conflicts, res.Continue, res.Abort, res.AbortUnsafe = "", []string{}, "", "", ""
				if rerr = ContinueRebase(o.Runner, path); rerr == nil {
					return false, nil
				}
				continue
			}
		case s.Waits:
			// I-0272: nothing conflicts, so git's error is what stopped it, the
			// rebase's own when no continue stopped it since
			said := s.Said
			if said == "" {
				said = gitSaid(rerr)
			}
			*res = stopped(o, *res, StopGitError, nil, said)
		}
		return s.Waits, nil
	}
}

// afterClean runs the steps after a clean rebase of the story's branch in its
// worktree at path onto onto, the main branch's commit the rebase took, from
// oldBase and oldHead, the branch's base and head before it, whether the sync
// started the rebase or continued it (ADR-0294).
func afterClean(o SyncOptions, path, onto, oldBase, oldHead string, res SyncResult) (SyncResult, error) {
	res.Synced = true
	// ADR-0400 §4: the rebase the merger's merge waited on has completed
	if _, open := openMerge(o); open {
		finishMerge(o, MergeCompleted, &res)
	}
	// first, so that every step after it reads the generated files as the
	// head's own files render them, and the fold finds them current
	if err := regenerateAtHead(o, path, &res); err != nil {
		return res, err
	}
	if err := settleChangelogs(o, path, onto, oldBase, oldHead, &res); err != nil {
		return res, err
	}
	// before the lint fix, which puts right the blank lines left around one
	if err := settleImports(o, path, onto, oldBase, oldHead, &res); err != nil {
		return res, err
	}
	if err := fold(o, path, onto, &res); err != nil {
		return res, err
	}
	if err := fix(o, path, &res); err != nil {
		return res, err
	}
	install(o, path, onto, oldBase, &res)
	return res, nil
}

// regenerateAtHead runs RegenerateAtHead in the story's worktree at path
// once a rebase that wrote a generated file again at a stop finished, and
// sets res.RegeneratedAtHead (ADR-0286). A rebase that wrote none at a stop
// writes nothing; one the sync continued may have, at a stop before the
// agent's or in the agent's resolution, so it always writes them
// (ADR-0294). One that fails with nothing left to commit is logged and the
// sync stands; files written but not committed are an error saying what to
// commit.
func regenerateAtHead(o SyncOptions, path string, res *SyncResult) error {
	if len(res.Regenerated) == 0 && !res.Resumed {
		return nil
	}
	id := o.Story.ID
	committed, err := RegenerateAtHead(o.Runner, path, o.Files, id)
	if err != nil && len(committed) == 0 {
		o.Log.Warn("the generated files not written again at the branch's head; the sync stands", "component", "git", "story", id, "err", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w; then run %s again", err, again(o))
	}
	res.RegeneratedAtHead = append(res.RegeneratedAtHead, committed...)
	for _, p := range committed {
		o.Log.Info("generated file written again at the branch's head and committed", "component", "git", "story", id, "path", p)
	}
	return nil
}

// regeneratedSubject is the subject of the commit of the generated files
// written again at story's branch's head (ADR-0286).
func regeneratedSubject(story string) string {
	return fmt.Sprintf("docs: [%s] write the generated files again at the branch's head", story)
}

// RegenerateAtHead writes each of files' generated files again in the
// worktree at dir, at the head of a branch whose rebase has finished, from
// the files there, with WriteGeneratedAgain, and commits on the branch those
// that differ from the head's (ADR-0286). It returns the paths committed, as
// git names them, sorted; with an error they are the paths written and not
// committed, none when nothing is left to commit.
func RegenerateAtHead(r execx.Runner, dir string, files Files, story string) ([]string, error) {
	differ, failed := WriteGeneratedAgain(r, dir, files, "at the branch's head")
	if len(differ) == 0 {
		return nil, failed
	}
	list := strings.Join(differ, ", ")
	commit := fmt.Sprintf("in %s, git add -- %s and commit it as %q", dir, strings.Join(differ, " "), regeneratedSubject(story))
	undone := func(step string, err error) error {
		return fmt.Errorf("%s %s written again at the branch's head: %w; %s", step, list, err, commit)
	}
	if failed != nil {
		return differ, fmt.Errorf("%w; %s is written again at the branch's head and not committed: %s", failed, list, commit)
	}
	if _, err := r.Run(dir, "git", append([]string{"add", "--"}, differ...)...); err != nil {
		return differ, undone("stage", err)
	}
	if _, err := r.Run(dir, "git", "commit", "-q", "-m", regeneratedSubject(story)); err != nil {
		return differ, undone("commit", err)
	}
	return differ, nil
}

// WriteGeneratedAgain writes each of files' generated files again in the
// checkout at dir from the files there, and commits nothing (ADR-0286,
// ADR-0363). Each generated file's Regenerate writes in that checkout. One
// whose new content equals the head's by its Same is put back as the head
// has it; one the head does not have is not written, so that a project
// without it, as one with no issues summary, does not gain it here. at says
// where, for its errors, as "at the branch's head". It returns the paths that
// differ from the head's, as git names them, sorted, and stops at the first
// file that fails, leaving the files after it as the head has them.
func WriteGeneratedAgain(r execx.Runner, dir string, files Files, at string) ([]string, error) {
	var differ []string
	var failed error
	for _, f := range files.Generated {
		head, ok := showFile(r, dir, "HEAD", f.Path)
		if !ok {
			continue
		}
		// a file whose write fails is still read, to commit or put back what
		// it left, before the files after it are left as the head has them
		if err := f.Regenerate(); err != nil {
			failed = fmt.Errorf("write %s again %s in %s: %w", f.Path, at, dir, err)
		}
		changed, present, err := differsFromHead(dir, f, head, at)
		switch {
		case err != nil:
			failed = errors.Join(failed, err)
		case changed:
			differ = append(differ, f.Path)
		case present:
			if _, err := r.Run(dir, "git", "checkout", "HEAD", "--", f.Path); err != nil {
				differ = append(differ, f.Path)
				failed = errors.Join(failed, fmt.Errorf("put %s back as the head has it in %s: %w", f.Path, dir, err))
			}
		}
		if failed != nil {
			break
		}
	}
	sort.Strings(differ)
	return differ, failed
}

// differsFromHead says whether the generated file f, as the checkout at dir
// has it once written again where at says, differs from head, HEAD's as
// showFile reads it, by f.Same, and whether the checkout has it at all. The
// checkout's is read as showFile reads HEAD's, trimmed and ending in one
// newline, so a difference in the blank lines at either end is none.
func differsFromHead(dir string, f GeneratedFile, head, at string) (changed, present bool, err error) {
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(f.Path)))
	if errors.Is(err, fs.ErrNotExist) {
		return false, false, nil
	}
	if err != nil {
		return false, true, fmt.Errorf("read %s written again %s in %s: %w", f.Path, at, dir, err)
	}
	written := strings.TrimSpace(string(data))
	if written != "" {
		written += "\n"
	}
	if f.Same != nil {
		return !f.Same(head, written), true, nil
	}
	return head != written, true, nil
}

// settleChangelogs runs SettleChangelogs after the clean rebase in the
// story's worktree at path onto onto, the main branch's commit the rebase
// took, and sets res.Changelogs (ADR-0257). One it could not read for is
// logged and the sync stands; files it wrote but did not commit are an error
// saying what to commit.
func settleChangelogs(o SyncOptions, path, onto, oldBase, oldHead string, res *SyncResult) error {
	id := o.Story.ID
	written, err := SettleChangelogs(o.Runner, path, onto, oldBase, oldHead, id)
	if err != nil && len(written) == 0 {
		o.Log.Warn("the branch's changelog lines not put back under Unreleased; the sync stands", "component", "git", "story", id, "err", err)
		return nil
	}
	if err != nil {
		return fmt.Errorf("%w; then run %s again", err, again(o))
	}
	res.Changelogs = append(res.Changelogs, written...)
	for _, p := range written {
		o.Log.Info("changelog lines put back under Unreleased", "component", "git", "story", id, "path", p)
	}
	return nil
}

// changelogSubject is the subject of the commit that puts story's
// changelog lines back under "## Unreleased" (ADR-0257).
func changelogSubject(story string) string {
	return fmt.Sprintf("docs: [%s] put the changelog lines under ## Unreleased", story)
}

// SettleChangelogs puts the branch's own changelog lines back under base's
// top "## Unreleased" after a clean rebase onto base in the worktree at dir
// (ADR-0257). For each CHANGELOG.md the branch changed between oldBase, its
// merge base with base before the rebase, and oldHead, its head then, it
// writes base's file with the lines oldHead's holds beyond oldBase's, as
// release.SettleChangelog makes it, where the worktree's differs, and
// commits what it wrote on the branch. A changelog base or oldHead does not
// have is left as the rebase made it. It returns the paths written, as git
// names them, sorted; with an error they are the paths written and not
// committed, none when nothing was written.
func SettleChangelogs(r execx.Runner, dir, base, oldBase, oldHead, story string) ([]string, error) {
	if oldBase == "" || oldHead == "" {
		return nil, nil
	}
	changed, err := nameOnly(r, dir, nameOnlyArgs(oldBase, oldHead)...)
	if err != nil {
		return nil, fmt.Errorf("list the paths the branch in %s changed since %s: %w", dir, oldBase, err)
	}
	var written []string
	for _, p := range changed {
		if p != "CHANGELOG.md" && !strings.HasSuffix(p, "/CHANGELOG.md") {
			continue
		}
		main, ok := showFile(r, dir, base, p)
		if !ok {
			continue
		}
		branch, ok := showFile(r, dir, oldHead, p)
		if !ok {
			continue
		}
		old, _ := showFile(r, dir, oldBase, p)
		want := release.SettleChangelog(main, old, branch)
		file := filepath.Join(dir, filepath.FromSlash(p))
		if got, err := os.ReadFile(file); err == nil && string(got) == want {
			continue
		}
		if err := os.WriteFile(file, []byte(want), 0o644); err != nil {
			return written, fmt.Errorf("write %s with the branch's changelog lines under ## Unreleased in %s: %w", p, dir, err)
		}
		written = append(written, p)
	}
	if len(written) == 0 {
		return nil, nil
	}
	sort.Strings(written)
	undone := func(step string, err error) error {
		return fmt.Errorf("%s %s with the branch's changelog lines under ## Unreleased: %w; in %s, git add -- %s and commit it as %q",
			step, strings.Join(written, ", "), err, dir, strings.Join(written, " "), changelogSubject(story))
	}
	if _, err := r.Run(dir, "git", append([]string{"add", "--"}, written...)...); err != nil {
		return written, undone("stage", err)
	}
	if _, err := r.Run(dir, "git", "commit", "-q", "-m", changelogSubject(story)); err != nil {
		return written, undone("commit", err)
	}
	return written, nil
}

// showFile is the file p, as git names it, at rev, read in the checkout at
// dir, ending in one newline as Stages gives a version; ok is false when git
// cannot show it, as when rev has no such file.
func showFile(r execx.Runner, dir, rev, p string) (string, bool) {
	out, err := fileAt(r, dir, rev, p)
	return out, err == nil
}

// fileAt is showFile with git's error when it cannot show the file.
func fileAt(r execx.Runner, dir, rev, p string) (string, error) {
	out, err := r.Run(dir, "git", "show", rev+":"+p)
	if err != nil {
		return "", err
	}
	if out != "" {
		out += "\n"
	}
	return out, nil
}

// fold runs the fold after the clean rebase in the story's worktree at path
// (ADR-0126), against onto, the main branch's commit the rebase took: when it
// folds anything, it writes the generated files again, stages what the fold
// wrote or deleted and them, commits them on the branch, and sets res.Folded.
// A fold that fails is logged and the sync stands; a fold whose files are
// written but not committed is an error saying what to commit.
func fold(o SyncOptions, path, onto string, res *SyncResult) error {
	if o.Files.Fold == nil {
		return nil
	}
	id := o.Story.ID
	folds, paths, err := o.Files.Fold(onto)
	if err != nil {
		o.Log.Warn("issues not folded after the rebase; the sync stands", "component", "git", "story", id, "err", err)
		return nil
	}
	if len(folds) == 0 {
		return nil
	}
	generated := o.Files.generatedPaths()
	paths = append(paths, generated...)
	undone := func(step string, err error) error {
		return fmt.Errorf("%s the fold of %s on %s: %w; in %s, git add -A -- %s, commit it as %q, and run %s again",
			step, foldList(folds), res.Branch, err, res.Worktree, strings.Join(paths, " "), foldSubject(id, folds), again(o))
	}
	for _, f := range o.Files.Generated {
		if err := f.Regenerate(); err != nil {
			return undone("write "+f.Path+" again after", err)
		}
	}
	// a generated file the project does not have, as an ADR index with no
	// ADR folder, is left unwritten, and git refuses to add a path that is not there
	paths = slices.DeleteFunc(paths, func(p string) bool { return slices.Contains(generated, p) && !inWorktree(path, p) })
	if _, err := o.Runner.Run(path, "git", append([]string{"add", "-A", "--"}, paths...)...); err != nil {
		return undone("stage", err)
	}
	if _, err := o.Runner.Run(path, "git", "commit", "-q", "-m", foldSubject(id, folds)); err != nil {
		return undone("commit", err)
	}
	res.Folded = folds
	for _, f := range folds {
		o.Log.Info("issue folded into the main branch's of its title", "component", "git", "story", id, "from", f.From, "into", f.Into)
	}
	return nil
}

// foldSubject is the subject of the commit of folds on story's branch.
func foldSubject(story string, folds []Folded) string {
	return fmt.Sprintf("docs: [%s] fold %s", story, foldList(folds))
}

// foldList names each fold, "I-x into I-y", comma-separated.
func foldList(folds []Folded) string {
	parts := make([]string, len(folds))
	for i, f := range folds {
		parts[i] = f.From + " into " + f.Into
	}
	return strings.Join(parts, ", ")
}

// again is the command a stop tells the agent to run once it is resolved.
func again(o SyncOptions) string {
	if o.Again != "" {
		return o.Again
	}
	return "flai stream sync " + o.Story.ID
}

// stopped is res with the rebase waiting in the worktree, why, its
// conflicts, what git said when it stopped it with none (StopGitError), and
// how to continue or abort it: the sync run again continues a stop resolved
// and staged (ADR-0294). Before it offers git rebase --abort it checks
// that git can update the branch's ref, which the abort must to put the
// branch back; when git cannot, the abort leaves HEAD detached, so Abort
// names git symbolic-ref after it, and AbortUnsafe why (I-0272).
func stopped(o SyncOptions, res SyncResult, why string, conflicts []string, said string) SyncResult {
	res.Stopped = why
	if conflicts != nil {
		res.Conflicts = conflicts
	}
	switch {
	case len(res.Conflicts) > 0:
		res.Continue = fmt.Sprintf("in %s, resolve each conflicting path, git add it, then run %s again", res.Worktree, again(o))
	case why == StopGitError:
		res.RebaseError = said
		res.Continue = fmt.Sprintf("in %s nothing conflicts, so there is nothing to resolve: once what git said is cleared, run %s again", res.Worktree, again(o))
	default:
		res.Continue = fmt.Sprintf("in %s, git add the resolved paths, then run %s again", res.Worktree, again(o))
	}
	res.Abort = fmt.Sprintf("in %s, run git rebase --abort, which puts %s back as it was before the sync", res.Worktree, res.Branch)
	head, unsafe := branchUnmovable(o.Runner, o.Repo.WorktreePath(o.Story.ID), res.Branch)
	if unsafe == "" {
		return res
	}
	res.AbortUnsafe = unsafe
	res.Abort = fmt.Sprintf("in %s, run git rebase --abort and then git symbolic-ref HEAD refs/heads/%s: git cannot update refs/heads/%s there (%s), so the abort alone leaves HEAD detached",
		res.Worktree, res.Branch, res.Branch, unsafe)
	if head != "" {
		res.Abort += fmt.Sprintf("; %s stays at its head %s", res.Branch, shortHash(head))
	}
	return res
}

// shortHash is the first twelve characters of a commit's hash.
func shortHash(h string) string {
	if len(h) > 12 {
		return h[:12]
	}
	return h
}

// continueOverGenerated continues the rebase stopped in the story's worktree
// at path with ContinueOverResolved, adding each file it merges to res.Merged
// and each it writes again to res.Regenerated. It answers what
// ContinueOverResolved settled: whether the rebase is left waiting for the
// agent, that stop's conflicts, and what git said when a continue stopped it
// with none.
func continueOverGenerated(o SyncOptions, path string, res *SyncResult) (Settled, error) {
	s, err := ContinueOverResolved(o.Runner, path, o.Files, o.Log, o.Story.ID)
	res.Merged = append(res.Merged, s.Merged...)
	res.Regenerated = append(res.Regenerated, s.Regenerated...)
	return s, err
}

// Settled is what ContinueOverResolved did to a stopped rebase.
type Settled struct {
	// Merged is the files merged to continue the rebase, the shared files
	// merged by sections or by declarations among them, once for each stop on
	// them (ADR-0126, ADR-0175, ADR-0326).
	Merged []string
	// Regenerated is the generated files written again to continue it, once
	// for each stop (ADR-0098).
	Regenerated []string
	// Waits is whether a stop is left waiting, which the files do not
	// resolve; Conflicts is that stop's conflicting paths.
	Waits     bool
	Conflicts []string
	// Said is what git said when a continue stopped the rebase with no path
	// in conflict, as when it cannot write the main checkout's .git (I-0272);
	// "" otherwise, and for the stop it was given, whose error its caller has.
	Said string
}

// ContinueOverResolved continues the rebase of story stopped in the worktree
// at dir, whichever worktree it is, for as long as every path of each stop is
// one files resolves, a generated file, a file flai merges, a shared
// markdown file it merges by sections, or a Go file it merges by top-level
// declarations, or is a work item file of the worktree's, which it merges
// with MergeWorkItem: it merges each of those first (ADR-0126, ADR-0175,
// ADR-0326, S-0922), then writes the generated files again as the worktree
// is at that stop, so that they are written from the merged files, stages
// them all, and continues (ADR-0098). It runs no fold. A stop it does not
// resolve, or whose merge, writing, or staging fails, as a section,
// declaration, or work item merge that does not settle a file does, or one
// that panics (I-0407), is left waiting,
// logged to log at warn with the error, and with what git said when a
// continue stopped it with no path in conflict. An error is a continue git failed without
// stopping; what it settled before it is reported with it.
func ContinueOverResolved(r execx.Runner, dir string, files Files, log *slog.Logger, story string) (Settled, error) {
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	files.items = workItemMerge(r, dir)
	var s Settled
	// the error of the last continue, which stopped the rebase again
	var stoppedBy error
	for RebaseInProgress(r, dir) {
		conflicts := Conflicts(r, dir)
		wait := func() (Settled, error) {
			s.Waits, s.Conflicts = true, conflicts
			if len(conflicts) == 0 && stoppedBy != nil {
				s.Said = gitSaid(stoppedBy)
			}
			return s, nil
		}
		merge, regen, ok := resolvable(conflicts, files)
		if !ok {
			return wait()
		}
		for _, p := range merge {
			if err := unpanicked("merge", p, func() error { return files.merge(p) }); err != nil {
				log.Warn("file not merged; the rebase is left for the agent", "component", "git", "story", story, "path", p, "err", err)
				return wait()
			}
			s.Merged = append(s.Merged, p)
			log.Info("file merged to continue the rebase", "component", "git", "story", story, "path", p)
		}
		for _, f := range regen {
			if err := unpanicked("write again", f.Path, f.Regenerate); err != nil {
				log.Warn("generated file not regenerated; the rebase is left for the agent", "component", "git", "story", story, "path", f.Path, "err", err)
				return wait()
			}
			s.Regenerated = append(s.Regenerated, f.Path)
			log.Info("generated file regenerated to continue the rebase", "component", "git", "story", story, "path", f.Path)
		}
		staged := slices.Clone(conflicts)
		for _, f := range regen {
			if !slices.Contains(staged, f.Path) && inWorktree(dir, f.Path) {
				staged = append(staged, f.Path)
			}
		}
		if _, err := r.Run(dir, "git", append([]string{"add", "--"}, staged...)...); err != nil {
			log.Warn("resolved files not staged; the rebase is left for the agent", "component", "git", "story", story, "paths", staged, "err", err)
			return wait()
		}
		stoppedBy = ContinueRebase(r, dir)
		if stoppedBy != nil && !RebaseInProgress(r, dir) {
			return s, stoppedBy
		}
	}
	return s, nil
}

// unpanicked runs resolve, which does what of path at a stop, and turns a
// panic in it into an error naming the panic and where it was raised, so that
// a resolver's defect leaves the stop to the agent with its paths instead of
// crashing the sync before it reports them (I-0407).
func unpanicked(what, path string, resolve func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("%s %s panicked, a defect of flai: %v\n%s; resolve %s by hand", what, path, p, debug.Stack(), path)
		}
	}()
	return resolve()
}

// resolvable returns, when every one of conflicts is a generated file, one
// flai merges, a shared file it merges by sections or by declarations, or a
// work item file it merges by its move notes, those it merges and
// the generated files to write again: the conflicting ones, and each written
// from a file it merges. It reports false otherwise, and for a stop with no
// conflicts.
func resolvable(conflicts []string, files Files) (merge []string, regen []GeneratedFile, ok bool) {
	for _, c := range conflicts {
		if !files.resolves(c) {
			return nil, nil, false
		}
		if files.merges(c) || files.mergesShared(c) || files.mergesItem(c) {
			merge = append(merge, c)
		}
	}
	for _, f := range files.Generated {
		if slices.Contains(conflicts, f.Path) || (f.From != nil && slices.ContainsFunc(merge, f.From)) {
			regen = append(regen, f)
		}
	}
	return merge, regen, len(conflicts) > 0
}

// inWorktree says whether p, as git names it, is in the worktree at dir.
func inWorktree(dir, p string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p)))
	return err == nil
}

// relPath is p relative to root, or p when it is not below it.
func relPath(root, p string) string {
	if rel, err := filepath.Rel(root, p); err == nil {
		return rel
	}
	return p
}

// The checks a sync runs once its rebase is clean (S-0131, ADR-0046): a
// trial merge with every other open story's branch, which writes nothing to
// any worktree, to catch the overlaps the declared touches missed while both
// stories are still open, and the paths the branch changed outside the
// story's claim, so that it is widened. A conflict is a message flai writes
// from the syncing story to the other in the pair's conversation, which then
// awaits the other story's agent; the two agents settle it between them, and
// either escalates to the operator only when they do not agree (ADR-0121).
// Conflict threads, which earlier syncs wrote, are only resolved now. The
// generated files and the files flai merges are left out of a pair's
// conflicts: the rebase writes them again or merges them when it stops on
// them alone, so a pair whose only conflicts are those merges cleanly as far
// as the check is concerned (ADR-0098, ADR-0126). The shared markdown files
// the rebase merges by sections and the Go files it merges by declarations
// are still a pair's conflicts: those merges can fail (ADR-0175, ADR-0326).
// A pair's conflicts are the paths both
// stories changed since each left the main branch: the trial merge's base is
// where the two branches meet, which is the other branch's old base when it
// is stale, so it also stops where main has since changed what the other
// did. That is the other story's own rebase to settle, not a conflict
// between the two (I-0064, S-0251).

// checkSync sets res.Outside to the paths the story's branch changed since
// res.Base outside its claim, and res.Branches to the trial merge of the
// branch with the branch of every other story in progress or in review that
// has one, in ID order. A trial merge git cannot run sets
// res.TrialMergeFailed to what git said and is the error.
func checkSync(o SyncOptions, res *SyncResult) error {
	repo, story, r := o.Repo, o.Story, o.Runner
	items, err := repo.List(false)
	if err != nil {
		return err
	}
	mine, err := branchChanges(r, repo.MainRoot, res.Base, res.Branch)
	if err != nil {
		return err
	}
	res.Outside = outsideClaim(repo, story, items, mine)
	var others []*workitem.Item
	for _, it := range items {
		if it.Type == workitem.Story && it.ID != story.ID && underWay(repo, it.Status) && BranchExists(r, repo.MainRoot, Branch(it.ID)) {
			others = append(others, it)
		}
	}
	if len(others) == 0 {
		return nil
	}
	sort.Slice(others, func(i, j int) bool { return others[i].ID < others[j].ID })
	if v, err := gitver.Installed(r); err != nil || !v.AtLeast(gitver.MergeTree) {
		have := "unreadable"
		if err == nil {
			have = v.String()
		}
		res.TrialMergeSkipped = fmt.Sprintf("git %s is older than %s, the first with merge-tree --write-tree", have, gitver.MergeTree)
		o.Log.Warn("git is too old to trial-merge story branches, skipping", "component", "git", "git", have, "needs", gitver.MergeTree.String())
		return nil
	}
	for _, other := range others {
		conflicts, err := TrialMerge(r, repo.MainRoot, res.Branch, Branch(other.ID))
		if err != nil {
			res.TrialMergeFailed = fmt.Sprintf("git could not trial-merge %s with %s: %s", res.Branch, Branch(other.ID), gitSaid(err))
			return fmt.Errorf("trial merge of %s with %s: %w", res.Branch, Branch(other.ID), err)
		}
		theirs, err := branchChanges(r, repo.MainRoot, res.Base, Branch(other.ID))
		if err != nil {
			return err
		}
		conflicts = changedByBoth(withoutResolved(conflicts, o.Files), mine, theirs)
		res.Branches = append(res.Branches, BranchCheck{Story: other.ID, Status: other.Status, Branch: Branch(other.ID), Clean: len(conflicts) == 0, Conflicts: conflicts})
	}
	return nil
}

// withoutResolved is conflicts less the generated files and the files flai
// merges, which sync and acceptance write again or merge when a rebase stops
// on them alone, so no agent settles them (ADR-0098, ADR-0126). The shared
// markdown files merged by sections, the Go files merged by declarations,
// and the work item files merged by their move notes stay: those merges can
// fail (ADR-0175, ADR-0326, S-0922).
func withoutResolved(conflicts []string, files Files) []string {
	generated := files.generatedPaths()
	out := []string{}
	for _, p := range conflicts {
		if !coveredBy(p, generated) && !files.merges(p) {
			out = append(out, p)
		}
	}
	return out
}

// changedByBoth is conflicts less the paths only one of the two branches
// changed, mine and theirs: those conflict with what main brought, not with
// each other (I-0064).
func changedByBoth(conflicts, mine, theirs []string) []string {
	out := []string{}
	for _, p := range conflicts {
		if slices.Contains(mine, p) && slices.Contains(theirs, p) {
			out = append(out, p)
		}
	}
	return out
}

// branchChanges is the paths branch changed since it left base, from the
// merge base of the two.
func branchChanges(r execx.Runner, root, base, branch string) ([]string, error) {
	return nameOnly(r, root, "diff", "--name-only", base+"..."+branch)
}

// outsideClaim is the paths of changed, what story's branch changed since it
// left the main branch, that no entry of its claim (ADR-0046, ADR-0096: its
// touches, a folder narrowed to its tasks' touches inside it, and its open
// tasks', a component as its path) covers. The wip folder is flai's and is
// left out.
func outsideClaim(repo *workitem.Repo, story *workitem.Item, items []*workitem.Item, changed []string) []string {
	claim := workitem.NewHoldsIn(repo.Flow(), items, repo.Manifest.Projects).Claim(story)
	wip := strings.TrimSuffix(repo.Manifest.Layout["wip"], "/")
	if wip == "" {
		wip = "wip"
	}
	out := []string{}
	for _, p := range changed {
		if coveredBy(p, []string{wip}) || coveredBy(p, claim) {
			continue
		}
		out = append(out, p)
	}
	return out
}

// coveredBy says whether path is one of entries or lies below one.
func coveredBy(path string, entries []string) bool {
	for _, e := range entries {
		if path == e || strings.HasPrefix(path, e+"/") {
			return true
		}
	}
	return false
}

// TrialMerge merges two branches in git's object store only and returns the
// paths that conflict, none when they merge cleanly. merge-tree exits 1 on
// conflicts, printing the tree and then one conflicted path per line.
func TrialMerge(r execx.Runner, root, ours, theirs string) ([]string, error) {
	out, err := r.Run(root, "git", "merge-tree", "--write-tree", "--name-only", "--no-messages", ours, theirs)
	if err == nil {
		return []string{}, nil
	}
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 1 {
		return nil, err
	}
	lines := strings.Split(out, "\n")
	seen := map[string]bool{}
	paths := []string{}
	for _, l := range lines[1:] {
		l = strings.TrimSpace(l)
		if l == "" {
			break
		}
		if !seen[l] {
			seen[l] = true
			paths = append(paths, l)
		}
	}
	sort.Strings(paths)
	return paths, nil
}

// ConflictAuthor writes the conflict messages, closes the conversations
// they are in, and resolves the old conflict threads.
const ConflictAuthor = "flai"

var (
	conflictTitlePattern   = regexp.MustCompile(`^(S-\d+) and (S-\d+) conflict when merged$`)
	conflictMessagePattern = regexp.MustCompile(`^` + regexp.QuoteMeta(Prefix) + `S-\d+ and ` + regexp.QuoteMeta(Prefix) + `S-\d+ conflict when merged\.`)
)

// IsConflictTitle reports whether title is a conflict thread's, as syncs
// before ADR-0121 opened them.
func IsConflictTitle(title string) bool { return conflictTitlePattern.MatchString(title) }

// ConflictTitle names the pair's old conflict thread, the same whichever
// story synced.
func ConflictTitle(a, b string) string {
	if b < a {
		a, b = b, a
	}
	return a + " and " + b + " conflict when merged"
}

// ConflictText is the message that tells a pair of its conflicting paths,
// the same whichever story synced, so that a sync that finds nothing new
// writes nothing.
func ConflictText(a, b string, paths []string) string {
	if b < a {
		a, b = b, a
	}
	var list strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&list, "- `%s`\n", p)
	}
	return fmt.Sprintf("%s and %s conflict when merged.\n\n"+
		"A trial merge of the two at flai stream sync conflicts in:\n\n%s\n"+
		"Whichever of %s and %s is accepted second will stop on these paths when it rebases. "+
		"Agree here who changes what: one narrows its change, or names the other in `after:` and waits for it. "+
		"The next sync that finds the two merging cleanly closes this conversation. "+
		"When you do not agree, either of you asks the operator with `flai message escalate` on this conversation, or the MCP tool `message_escalate`, saying what you could not agree.",
		Branch(a), Branch(b), list.String(), a, b)
}

// tellConflicts tells each pair of the story and another open story whose
// branches conflict in the pair's conversation (ADR-0121): a message from
// the story to the other about the conflicting paths, unless the newest
// conflict message there names the same paths. It closes the pair's open
// conversations whose newest message by flai tells of a conflict once the
// two merge cleanly or the other story is no longer in progress or in
// review. It sets each conflicting branch's Conversation. A conversation
// that cannot be read or written is logged and the others are still told.
func tellConflicts(o SyncOptions, res *SyncResult) {
	repo, story := o.Repo, o.Story
	convs, err := openConversations(repo, story.ID)
	if err != nil {
		o.Log.Warn("conflict messages not written", "component", "messages", "story", story.ID, "err", err)
		return
	}
	checked := map[string]bool{}
	for i, b := range res.Branches {
		other := workitem.CanonicalID(b.Story)
		checked[other] = true
		pair := between(convs, other)
		if b.Clean {
			closeConflicts(o, pair, cleanReason(res.Branch, b.Branch, story.ID))
			continue
		}
		id, err := tellConflict(o, b, pair)
		if err != nil {
			o.Log.Warn("conflict message not written", "component", "messages", "story", story.ID, "item", b.Story, "err", err)
			continue
		}
		res.Branches[i].Conversation = id
	}
	// A pair's conversation whose other story is open no longer, sent back
	// out of in progress or review: what is left of the conflict is this
	// story's own rebase to settle. A story accepted, cancelled, or archived
	// already closes its conversations (ADR-0120).
	for _, c := range convs {
		other := workitem.CanonicalID(c.Other(story.ID))
		if checked[other] {
			continue
		}
		it, err := repo.Get(other)
		if err != nil || underWay(repo, it.Status) {
			continue
		}
		closeConflicts(o, []*messages.Conversation{c}, goneReason(other, it.Status, story.ID))
	}
}

// tellConflict adds the conflict message for b to the pair's conversation,
// or starts one, unless the newest conflict message in pair, the pair's open
// conversations, already says it, and logs each message it sends as a trial
// merge's line of the conflict log. It returns the conversation that tells it.
func tellConflict(o SyncOptions, b BranchCheck, pair []*messages.Conversation) (string, error) {
	text := ConflictText(o.Story.ID, b.Story, b.Conflicts)
	for i := len(pair) - 1; i >= 0; i-- {
		if told, _ := toldConflict(pair[i]); told != "" {
			if told == text {
				return pair[i].ID, nil
			}
			break
		}
	}
	c, err := messages.Notify(o.Repo, messages.SendOptions{From: o.Story.ID, To: b.Story, Author: ConflictAuthor, Text: text, About: b.Conflicts, Now: o.Now})
	if err != nil {
		return "", err
	}
	recordConflict(o, Conflict{Story: o.Story.ID, Other: b.Story, Where: WhereTrial, Paths: b.Conflicts})
	return c.ID, nil
}

// closeConflicts closes each of convs whose newest message by flai tells of
// a conflict, with reason; one that cannot be closed is logged.
func closeConflicts(o SyncOptions, convs []*messages.Conversation, reason string) {
	for _, c := range convs {
		if _, newest := toldConflict(c); !newest {
			continue
		}
		if _, err := messages.Close(o.Repo, c.ID, ConflictAuthor, reason, o.Now); err != nil {
			o.Log.Warn("conflict conversation not closed", "component", "messages", "story", o.Story.ID, "conversation", c.ID, "err", err)
		}
	}
}

// toldConflict is the text of the newest conflict message flai wrote in c,
// "" when none, and whether it is the newest message flai wrote there.
func toldConflict(c *messages.Conversation) (text string, newest bool) {
	es := c.Entries()
	newest = true
	for i := len(es) - 1; i >= 0; i-- {
		e := es[i]
		if e.Author != ConflictAuthor || e.Story == "" {
			continue
		}
		if conflictMessagePattern.MatchString(e.Text) {
			return e.Text, newest
		}
		newest = false
	}
	return "", false
}

// openConversations is the story's conversations stored open that read as
// open, in ID order.
func openConversations(repo *workitem.Repo, story string) ([]*messages.Conversation, error) {
	all, err := messages.For(repo, story)
	if err != nil {
		return nil, err
	}
	var out []*messages.Conversation
	for _, c := range all {
		if closed, _ := c.Closed(repo); c.Status == messages.StatusOpen && !closed {
			out = append(out, c)
		}
	}
	return out, nil
}

// between is those of convs that name the other story, in their order.
func between(convs []*messages.Conversation, other string) []*messages.Conversation {
	var out []*messages.Conversation
	for _, c := range convs {
		if c.Names(other) {
			out = append(out, c)
		}
	}
	return out
}

// cleanReason says that two branches merge cleanly at the story's sync.
func cleanReason(mine, theirs, story string) string {
	if theirs < mine {
		mine, theirs = theirs, mine
	}
	return fmt.Sprintf("%s and %s merge cleanly at the sync of %s", mine, theirs, story)
}

// underWay says whether status is a state of the repository's workflow of
// kind active or waiting: a story worked on or awaiting acceptance, whose
// branch is open, whatever the board names the state (ADR-0301).
func underWay(repo *workitem.Repo, status string) bool {
	switch repo.Flow().Kind(status) {
	case workflow.KindActive, workflow.KindWaiting:
		return true
	}
	return false
}

// goneReason says that the other story, in state, is open no longer at the
// story's sync.
func goneReason(other, state, story string) string {
	return fmt.Sprintf("%s is %s, no longer open, at the sync of %s", other, state, story)
}

// resolveConflictThreads resolves the conflict threads syncs opened before
// ADR-0121, one per pair, once the pair merges cleanly or the other story is
// no longer open, setting the clean branch's Thread, and mirrors the
// narratives of the stories they are on. It opens none and adds to none.
func resolveConflictThreads(o SyncOptions, res *SyncResult) error {
	repo, story, now := o.Repo, o.Story, o.Now
	all, err := threads.List(repo)
	if err != nil {
		return err
	}
	open := map[string]*threads.Thread{}
	for _, th := range all {
		if th.Open() && IsConflictTitle(th.Title) {
			open[th.Title] = th
		}
	}
	var changed []*threads.Thread
	for i, b := range res.Branches {
		title := ConflictTitle(story.ID, b.Story)
		th := open[title]
		delete(open, title)
		if !b.Clean || th == nil {
			continue
		}
		if th, err = threads.Resolve(repo, th.ID, ConflictAuthor, cleanReason(res.Branch, b.Branch, story.ID), now); err != nil {
			return err
		}
		res.Branches[i].Thread = th.ID
		changed = append(changed, th)
	}
	// A pair's thread whose other story is no longer open: its branch is
	// merged or dropped, and what is left of the conflict is this story's
	// own rebase to settle.
	for title, th := range open {
		m := conflictTitlePattern.FindStringSubmatch(title)
		other := ""
		switch story.ID {
		case m[1]:
			other = m[2]
		case m[2]:
			other = m[1]
		default:
			continue
		}
		state := "gone"
		if it, err := repo.Get(other); err == nil {
			if underWay(repo, it.Status) {
				continue
			}
			state = it.Status
		}
		if th, err = threads.Resolve(repo, th.ID, ConflictAuthor, goneReason(other, state, story.ID), now); err != nil {
			return err
		}
		changed = append(changed, th)
	}
	for _, th := range changed {
		if s := threads.StoryOf(repo, th); s != "" {
			if err := threads.MirrorNarrative(repo, s); err != nil {
				return err
			}
		}
	}
	return nil
}
