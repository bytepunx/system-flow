package upgrade

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/atomicfile"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/lock"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
)

// finishConflictsFile records, in the session's state, the paths a merge of
// main into the upgrade branch left in conflict, so that the merge commit's
// summary counts their resolution as settled by hand. Clear removes it.
const finishConflictsFile = "merge-conflicts.json"

// FinishOptions is what Finish needs to land a session.
type FinishOptions struct {
	Runner execx.Runner
	Root   string // the main checkout

	// WriteFields rewrites the manifest's template fields in the manifest at
	// the path given, in the worktree; nil leaves the manifest as it is.
	WriteFields func(manifestPath string) error
	// Check runs flai check --strict in the worktree given before the branch
	// lands, and answers an error for an error finding; nil skips it.
	Check func(worktree string) error
	// Trailers are the attribution lines that end the merge commit's message.
	Trailers []string
	By       string
	Now      time.Time
}

// PendingError refuses a finish while files are pending, naming them.
type PendingError struct{ Paths []string }

// Error names the pending files and what to do.
func (e *PendingError) Error() string {
	return fmt.Sprintf("%d file(s) of the template upgrade are pending: %s; approve each with flai upgrade approve <path>, or all with --all, then finish again", len(e.Paths), strings.Join(e.Paths, ", "))
}

// Finished is a session Finish landed on main.
type Finished struct {
	Session  *Session `json:"session"`
	Commit   string   `json:"commit"`  // the merge commit on main
	Message  string   `json:"message"` // the merge commit's message
	Record   string   `json:"record"`  // the finished session's file
	Added    []string `json:"added"`
	Merged   []string `json:"merged"`
	Replaced []string `json:"replaced"`
	Removed  []string `json:"removed"`
	Settled  []string `json:"settled"`
}

// finishRecord is a finished session as FinishedDir keeps it.
type finishRecord struct {
	*Session
	FinishedBy string `json:"finished_by"`
	FinishedAt string `json:"finished_at"`
	Commit     string `json:"commit"`
}

// LayerSubject is the subject of the commit that layers the project's
// changes over template version to on the upgrade branch.
func LayerSubject(to string) string {
	return fmt.Sprintf("chore: layer the project's changes over template v%s", strings.TrimPrefix(to, "v"))
}

// Finish lands the session open in the main checkout (ADR-0398 §7): it
// refuses while a file is pending, and while the main checkout is not on the
// project's main branch, commits the worktree on the upgrade
// branch with the lock's applied time and the manifest's template fields,
// merges main into the branch when main moved since the session started,
// runs the check, merges the branch into main with --no-ff in one commit
// whose message Summary writes, removes the worktree and the branch, keeps
// the session under FinishedDir, and clears the session's state. A merge
// of main that conflicts sends its paths back to pending, saves the
// session, and refuses, leaving the merge in progress in the worktree.
func Finish(o FinishOptions) (*Finished, error) {
	s, err := Load(o.Root)
	if err != nil {
		return nil, err
	}
	to := strings.TrimPrefix(s.To, "v")
	if s.Refresh() {
		if err := Save(o.Root, s); err != nil {
			return nil, err
		}
	}
	if p := finishPending(s); len(p) > 0 {
		return nil, &PendingError{Paths: p}
	}
	r, wt := o.Runner, s.Worktree
	main, err := finishMainBranch(r, o.Root)
	if err != nil {
		return nil, err
	}
	merging, err := finishMerging(r, wt)
	if err != nil {
		return nil, err
	}
	if merging {
		if err := finishConcludeMerge(r, s, main); err != nil {
			return nil, err
		}
	} else if err := finishLayer(o, s); err != nil {
		return nil, err
	}
	if err := finishMergeMain(o, s, main); err != nil {
		return nil, err
	}
	if o.Check != nil {
		if err := o.Check(wt); err != nil {
			return nil, fmt.Errorf("check the template upgrade's worktree %s before landing it: %w; fix the findings there, approve the files you change, and finish again", wt, err)
		}
	}
	settled, err := finishSettled(r, o.Root, s, main)
	if err != nil {
		return nil, err
	}
	msg := Summary(s, settled, o.Trailers)
	commit, err := finishLand(r, o.Root, s, main, msg)
	if err != nil {
		return nil, err
	}
	if err := teardown(r, o.Root, wt, s.Branch); err != nil {
		return nil, fmt.Errorf("the template upgrade to v%s landed on %s as %s, but removing its worktree and branch failed: %w", to, main, commit, err)
	}
	record, err := finishKeep(o, s, commit)
	if err != nil {
		return nil, fmt.Errorf("the template upgrade to v%s landed on %s as %s: %w", to, main, commit, err)
	}
	if err := Clear(o.Root); err != nil {
		return nil, fmt.Errorf("the template upgrade to v%s landed on %s as %s: %w", to, main, commit, err)
	}
	f := &Finished{Session: s, Commit: commit, Message: msg, Record: record, Settled: finishOrdered(s, settled)}
	f.Added, f.Merged, f.Replaced, f.Removed = finishClasses(s)
	return f, nil
}

// finishPending lists the session's pending files in its order.
func finishPending(s *Session) []string {
	var out []string
	for _, f := range s.Files {
		if f.Status != StatusApproved {
			out = append(out, f.Path)
		}
	}
	return out
}

// finishMainBranch is the project's main branch, which the upgrade lands on;
// it refuses while the main checkout at root, where it lands, is not on it.
func finishMainBranch(r execx.Runner, root string) (string, error) {
	b, err := storygit.RequireOnMain(r, root)
	var off *storygit.OffMainError
	if errors.As(err, &off) {
		return "", fmt.Errorf("land the template upgrade: %w, and finish again; the session stays open", err)
	}
	if err != nil {
		return "", fmt.Errorf("land the template upgrade: %w", err)
	}
	return b, nil
}

// finishMerging reports whether a merge is in progress in the worktree.
func finishMerging(r execx.Runner, wt string) (bool, error) {
	if _, err := os.Stat(wt); err != nil {
		return false, fmt.Errorf("open the template upgrade's worktree %s: %w; end the session with flai upgrade abandon and start again", wt, err)
	}
	out, err := r.Run(wt, "git", "rev-parse", "-q", "--verify", "MERGE_HEAD")
	return err == nil && strings.TrimSpace(out) != "", nil
}

// finishUnmerged lists the paths git holds unmerged in dir.
func finishUnmerged(r execx.Runner, dir string) ([]string, error) {
	out, err := r.Run(dir, "git", "-c", "core.quotePath=false", "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, fmt.Errorf("list the unmerged files in %s: %w: %s", dir, err, out)
	}
	return finishLines(out), nil
}

// finishConcludeMerge commits the merge of main left in progress in the
// worktree by an earlier finish. An unmerged path the session holds
// approved counts as resolved, since the operator approved it as it is on
// disk; any other refuses.
func finishConcludeMerge(r execx.Runner, s *Session, main string) error {
	wt := s.Worktree
	unmerged, err := finishUnmerged(r, wt)
	if err != nil {
		return err
	}
	var open []string
	for _, p := range unmerged {
		if f := s.File(p); f == nil || f.Status != StatusApproved {
			open = append(open, p)
		}
	}
	if len(open) > 0 {
		return fmt.Errorf("the merge of %s into the template upgrade's branch has unresolved files: %s; resolve each in %s, approve it, and finish again", main, strings.Join(open, ", "), wt)
	}
	if out, err := r.Run(wt, "git", "add", "-A"); err != nil {
		return fmt.Errorf("stage the merge of %s in %s: %w: %s", main, wt, err, strings.TrimSpace(out))
	}
	if out, err := r.Run(wt, "git", "commit", "-q", "--no-edit"); err != nil {
		return fmt.Errorf("commit the merge of %s on %s: %w: %s; check that git has a user.name and user.email for this repository", main, s.Branch, err, strings.TrimSpace(out))
	}
	return nil
}

// finishLayer writes the lock's applied time and the manifest's template
// fields in the worktree and commits what changed there as the layering
// commit, amending it when the branch's last commit is one already, from a
// finish that stopped later.
func finishLayer(o FinishOptions, s *Session) error {
	r, wt, to := o.Runner, s.Worktree, strings.TrimPrefix(s.To, "v")
	l, err := lock.Load(wt)
	if err != nil {
		return fmt.Errorf("read %s in the template upgrade's worktree %s: %w; repair it and finish again", lock.File, wt, err)
	}
	if l == nil {
		return fmt.Errorf("read %s in the template upgrade's worktree %s: it is missing; restore it with git checkout %s -- %s there and finish again", lock.File, wt, s.AppliedCommit, lock.File)
	}
	l.Template.Applied = o.Now.UTC().Format("2006-01-02T15:04:05Z")
	if err := lock.Save(wt, l); err != nil {
		return fmt.Errorf("write %s in the template upgrade's worktree %s: %w", lock.File, wt, err)
	}
	if o.WriteFields != nil {
		if err := o.WriteFields(filepath.Join(wt, manifest.File)); err != nil {
			return fmt.Errorf("write the template fields of %s in %s: %w", manifest.File, wt, err)
		}
	}
	st, err := r.Run(wt, "git", "status", "--porcelain")
	if err != nil {
		return fmt.Errorf("read the uncommitted files of the template upgrade's worktree %s: %w: %s", wt, err, st)
	}
	if strings.TrimSpace(st) == "" {
		return nil
	}
	if out, err := r.Run(wt, "git", "add", "-A"); err != nil {
		return fmt.Errorf("stage the project's changes in %s: %w: %s", wt, err, strings.TrimSpace(out))
	}
	subject := LayerSubject(to)
	args := []string{"commit", "-q", "-m", subject}
	if last, err := r.Run(wt, "git", "log", "-1", "--format=%s"); err == nil && strings.TrimSpace(last) == subject {
		args = []string{"commit", "-q", "--amend", "--no-edit"}
	}
	if out, err := r.Run(wt, "git", args...); err != nil {
		return fmt.Errorf("commit the project's changes on %s: %w: %s; check that git has a user.name and user.email for this repository", s.Branch, err, strings.TrimSpace(out))
	}
	return nil
}

// finishMergeMain merges main into the upgrade branch in the worktree when
// main moved since the branch last took it. On a conflict it leaves the
// merge in progress, sends each conflicting path back to pending, adding
// one the session lacks as a conflict, records the paths, saves the
// session, and refuses naming them.
func finishMergeMain(o FinishOptions, s *Session, main string) error {
	r, wt := o.Runner, s.Worktree
	if _, err := r.Run(wt, "git", "merge-base", "--is-ancestor", main, "HEAD"); err == nil {
		return nil
	}
	out, mergeErr := r.Run(wt, "git", "merge", "--no-edit", main)
	if mergeErr == nil {
		return nil
	}
	unmerged, err := finishUnmerged(r, wt)
	if err != nil {
		return err
	}
	if len(unmerged) == 0 {
		_, _ = r.Run(wt, "git", "merge", "--abort")
		return fmt.Errorf("merge %s into the template upgrade's branch %s in %s: %w: %s; settle what git reports there and finish again", main, s.Branch, wt, mergeErr, strings.TrimSpace(out))
	}
	for _, p := range unmerged {
		f := s.File(p)
		if f == nil {
			s.Files = append(s.Files, File{Path: p, Class: Conflict, Status: StatusPending})
			continue
		}
		f.Status, f.ApprovedHash, f.ApprovedBy, f.ApprovedAt = StatusPending, "", "", ""
	}
	if err := finishRecordConflicts(o.Root, unmerged); err != nil {
		return err
	}
	if err := Save(o.Root, s); err != nil {
		return err
	}
	return fmt.Errorf("%s changed %s since the session started: resolve each in %s, approve it, and finish again", main, strings.Join(unmerged, ", "), wt)
}

// finishRecordConflicts adds paths to the record of the paths merges of
// main left in conflict.
func finishRecordConflicts(root string, paths []string) error {
	have, err := finishConflicts(root)
	if err != nil {
		return err
	}
	for _, p := range paths {
		if !slices.Contains(have, p) {
			have = append(have, p)
		}
	}
	b, err := json.Marshal(have)
	if err != nil {
		return fmt.Errorf("encode the template upgrade's merge conflicts: %w", err)
	}
	p := filepath.Join(StatePath(root), finishConflictsFile)
	if err := atomicfile.WriteFile(p, append(b, '\n'), 0o644); err != nil {
		return fmt.Errorf("write the template upgrade's merge conflicts %s: %w", p, err)
	}
	return nil
}

// finishConflicts reads the paths merges of main left in conflict.
func finishConflicts(root string) ([]string, error) {
	p := filepath.Join(StatePath(root), finishConflictsFile)
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the template upgrade's merge conflicts %s: %w", p, err)
	}
	var out []string
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("parse the template upgrade's merge conflicts %s: %w; delete the file and finish again", p, err)
	}
	return out, nil
}

// finishSettled lists the session's files settled by hand: those whose
// content on the branch differs from the template as applied, but for the
// lock and the manifest, which finish writes, and a path main changed since
// the session started that merged without conflict, whose change is main's.
func finishSettled(r execx.Runner, root string, s *Session, main string) ([]string, error) {
	changed, err := finishDiff(r, root, s.AppliedCommit, s.Branch)
	if err != nil {
		return nil, err
	}
	fromMain, err := finishDiff(r, root, s.StartCommit, main)
	if err != nil {
		return nil, err
	}
	conflicted, err := finishConflicts(root)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, f := range s.Files {
		p := f.Path
		if p == lock.File || p == manifest.File || !slices.Contains(changed, p) {
			continue
		}
		if slices.Contains(fromMain, p) && !slices.Contains(conflicted, p) {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

// finishDiff lists the paths that differ between two commits, read in the
// repository at root.
func finishDiff(r execx.Runner, root, from, to string) ([]string, error) {
	out, err := r.Run(root, "git", "-c", "core.quotePath=false", "diff", "--name-only", "--no-renames", from, to)
	if err != nil {
		return nil, fmt.Errorf("list the files that differ between %s and %s: %w: %s; check that both are in the repository at %s", from, to, err, out, root)
	}
	return finishLines(out), nil
}

// finishLand merges the upgrade branch into main in the main checkout at
// root with message msg and answers the merge commit. It refuses when an
// uncommitted file there is one the branch changes.
func finishLand(r execx.Runner, root string, s *Session, main, msg string) (string, error) {
	dirty, err := storygit.DirtyFiles(r, root)
	if err != nil {
		return "", err
	}
	dirty = slices.DeleteFunc(dirty, func(p string) bool { return strings.HasPrefix(p, ".flai-cache/") })
	clash, err := storygit.ChangedAmong(r, root, main, s.Branch, dirty)
	if err != nil {
		return "", err
	}
	if len(clash) > 0 {
		return "", fmt.Errorf("land the template upgrade on %s: the main checkout %s has uncommitted changes to files the upgrade changes: %s; commit or stash them and finish again", main, root, strings.Join(clash, ", "))
	}
	if out, err := r.Run(root, "git", "merge", "-q", "--no-ff", "-m", msg, s.Branch); err != nil {
		if m, _ := r.Run(root, "git", "rev-parse", "-q", "--verify", "MERGE_HEAD"); strings.TrimSpace(m) != "" {
			_, _ = r.Run(root, "git", "merge", "--abort")
		}
		return "", fmt.Errorf("merge the template upgrade's branch %s into %s in %s: %w: %s; settle what git reports and finish again", s.Branch, main, root, err, strings.TrimSpace(out))
	}
	head, err := r.Run(root, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", fmt.Errorf("read the merge commit that landed %s on %s: %w", s.Branch, main, err)
	}
	return strings.TrimSpace(head), nil
}

// FinishedPath is where flai upgrade finish keeps the record of the session
// that landed template version to in the main checkout at root.
func FinishedPath(root, to string) string {
	return filepath.Join(StatePath(root), FinishedDir, "v"+strings.TrimPrefix(to, "v")+".json")
}

// finishKeep writes the finished session under FinishedDir and answers its
// path.
func finishKeep(o FinishOptions, s *Session, commit string) (string, error) {
	p := FinishedPath(o.Root, s.To)
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create the folder of finished template upgrades %s: %w", dir, err)
	}
	b, err := json.MarshalIndent(finishRecord{Session: s, FinishedBy: o.By, FinishedAt: o.Now.UTC().Format(time.RFC3339), Commit: commit}, "", "  ")
	if err != nil {
		return "", fmt.Errorf("encode the finished template upgrade to v%s: %w", strings.TrimPrefix(s.To, "v"), err)
	}
	if err := atomicfile.WriteFile(p, append(b, '\n'), 0o644); err != nil {
		return "", fmt.Errorf("write the finished template upgrade %s: %w", p, err)
	}
	return p, nil
}

// finishClasses lists the session's paths added, merged, replaced (the
// classes replace and conflict, both replaced by the template's file), and
// removed, each in the session's order.
func finishClasses(s *Session) (added, merged, replaced, removed []string) {
	for _, f := range s.Files {
		switch f.Class {
		case Add:
			added = append(added, f.Path)
		case Merge:
			merged = append(merged, f.Path)
		case Replace, Conflict:
			replaced = append(replaced, f.Path)
		case Remove:
			removed = append(removed, f.Path)
		}
	}
	return added, merged, replaced, removed
}

// finishOrdered lists paths in the session's order, then any the session
// lacks in their own.
func finishOrdered(s *Session, paths []string) []string {
	var out []string
	for _, f := range s.Files {
		if slices.Contains(paths, f.Path) {
			out = append(out, f.Path)
		}
	}
	for _, p := range paths {
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}

// finishLines splits git's output into its non-empty lines.
func finishLines(out string) []string {
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return lines
}

// Summary is the message of the merge commit that lands session s on main
// (ADR-0398 §7): its subject, a section with a count for each of the paths
// added, merged, replaced, removed, and settled by hand that has any, in
// the session's order, and the trailers.
func Summary(s *Session, settled []string, trailers []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "chore: upgrade the template from v%s to v%s\n", strings.TrimPrefix(s.From, "v"), strings.TrimPrefix(s.To, "v"))
	added, merged, replaced, removed := finishClasses(s)
	for _, sec := range []struct {
		title string
		paths []string
	}{
		{"Added", added},
		{"Merged", merged},
		{"Replaced", replaced},
		{"Removed", removed},
		{"Settled by hand", finishOrdered(s, settled)},
	} {
		if len(sec.paths) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n%s (%d):\n", sec.title, len(sec.paths))
		for _, p := range sec.paths {
			fmt.Fprintf(&b, "- %s\n", p)
		}
	}
	if len(trailers) > 0 {
		b.WriteString("\n")
		for _, t := range trailers {
			b.WriteString(t + "\n")
		}
	}
	return b.String()
}
