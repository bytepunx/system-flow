package serve

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// A stalled rebase merge (ADR-0428 §1, §2): one the merger took while it
// could run and can no longer settle, so that nobody has the rebase waiting
// in the story's worktree. The merger's watch asks a rebase and resolve of
// its story (lookStalled), and the job hands the rebase to the story's agent
// (handStalled), with the story kept where it waits. Both judge the merge
// with mergeStalled, the job again, since the merger may have it back by the
// time the job runs.

// mergeStalled says why the open rebase merge m of project e, read into
// repo, has stalled, "" when it has not (ADR-0428 §1). Only the merge of a
// story waiting before the validating lane, with a file not approved yet and
// no merger run on it, is judged. It has stalled while the rebase-merge host
// action is off; and while a pending file waits on nobody (unsettledFiles)
// and either the merger's agent cannot be started, or its newest run on the
// story was started for this round and has ended with no conversation
// awaiting it. A round no run was started for yet has not stalled: it waits
// its turn for the one merger run, or for the budget state that holds the
// start. Whether flai serve runs is not asked, as MergerCanRun asks it: the
// callers run in it, and its state read at the wrong moment would take the
// merge from a merger that has it. With no o.Agent nothing says whether the
// merger may run, and nothing has stalled.
func mergeStalled(o Options, e Entry, repo *workitem.Repo, m *upgrade.RebaseMerge) (string, error) {
	if o.Agent == nil || len(m.Pending()) == 0 {
		return "", nil
	}
	if !storyWaits(repo, m.Story) {
		return "", nil // its agent's, the lane's, or gone
	}
	own := mergerRunFor(o.Dir.AgentStates()[e.Root], m.Story)
	if own != nil && own.Ended == "" {
		// running, held before its process, or its end not recorded yet,
		// which the launcher's next look does
		return "", nil
	}
	cfg := o.Agent(e.Root)
	if !cfg.RebaseMerge {
		return rebaseMergeOff, nil
	}
	left, err := unsettledFiles(e.Root, m)
	if err != nil || len(left) == 0 {
		return "", err
	}
	if why := mergerOut(o, e.Root, cfg); why != "" {
		return why, nil
	}
	if !startedSince(own, m.StoppedAt) {
		return "", nil
	}
	store := upgrade.RebaseStore(e.Root, m.Story)
	wait, err := awaitingBlocks(filepath.Join(upgrade.RebasePath(e.Root, m.Story), upgrade.ConversationsDir), own.Started,
		func(path string) bool { return m.File(path) != nil },
		func(path string, n int) ([]upgrade.Message, error) { return upgrade.ConversationIn(store, path, n) })
	if err != nil || len(wait) > 0 {
		return "", err
	}
	return fmt.Sprintf("the merger's run for round %d ended %s at %s and left %s unsettled", m.Round, own.Outcome, own.Ended, strings.Join(left, ", ")), nil
}

// storyWaits reports whether story waits before the validating lane in repo;
// false when it cannot be read.
func storyWaits(repo *workitem.Repo, story string) bool {
	it, err := repo.Get(story)
	return err == nil && repo.Flow().WaitsBeforeLane(it.Type, it.Status)
}

// mergerOut is why the merger cannot be started on a story's rebase merge in
// the project at root under cfg, "" when it can: the rebase-merge host
// action is off, or its agent is turned off or cannot be started.
func mergerOut(o Options, root string, cfg AgentConfig) string {
	if !cfg.RebaseMerge {
		return rebaseMergeOff
	}
	if _, _, err := mergerAgent(o, root, cfg); err != nil {
		var no *Refused
		if errors.As(err, &no) {
			return no.Why
		}
		return "the merger cannot be started: " + err.Error()
	}
	return ""
}

// unsettledFiles are the pending files of m's round, in its order, that wait
// on nobody but the merger. A file waits on the operator, and is left out,
// once each of its blocks has a decision on record and one is left open. A
// file with no blocks, such as a binary one, takes no decision of the
// operator's, and one whose blocks are all settled was changed since it was
// approved: neither waits on the operator.
func unsettledFiles(root string, m *upgrade.RebaseMerge) ([]string, error) {
	store := upgrade.RebaseStore(root, m.Story)
	var out []string
	for _, path := range m.Pending() {
		fb, err := upgrade.StartBlocksIn(store, path)
		if err != nil {
			return nil, fmt.Errorf("read the blocks of %s in %s's rebase merge: %w", path, m.Story, err)
		}
		undecided := slices.ContainsFunc(fb.Blocks, func(b upgrade.StartBlock) bool { return b.At == "" })
		open := slices.ContainsFunc(fb.Blocks, func(b upgrade.StartBlock) bool { return b.Decision == upgrade.DecisionOpen })
		if undecided || !open {
			out = append(out, path)
		}
	}
	return out, nil
}

// lookStalled asks, as flai, a rebase and resolve of each story whose rebase
// merge has stalled (mergeStalled), whose job hands the rebase to the story's
// agent (ADR-0428 §2). It asks once per round, through askRebaseContinuation;
// a round it could not ask for is looked at again at the next look, and one
// found with the merger again may be asked for once more, should it stall
// later. Merges, or a project, that cannot be read are logged once.
func (w *mergerWatch) lookStalled() {
	merges, err := upgrade.RebaseMerges(w.e.Root)
	if err != nil {
		w.once("rebase merges not read for a stall", "err", err)
		return
	}
	if len(merges) == 0 {
		return
	}
	repo, err := openRepo(w.o, w.e.Root)
	if err != nil {
		w.once("project not read for the rebase merges' stall", "err", err)
		return
	}
	for _, m := range merges {
		key := roundKey(m)
		stall, err := mergeStalled(w.o, w.e, repo, m)
		if err != nil {
			w.once("rebase merge not judged for a stall", "story", m.Story, "round", m.Round, "err", err)
			continue
		}
		if stall == "" {
			delete(w.stalled, key)
			continue
		}
		if w.stalled[key] {
			continue
		}
		asked, why, err := askRebaseContinuation(w.o, w.e, m, fmt.Sprintf("the merger can no longer settle %s: %s; so flai serve asked for its rebase and resolve, which hands the rebase waiting in %s to %s's agent (ADR-0428 §2)",
			m.Waits(), stall, m.Worktree, m.Story))
		switch {
		case err != nil:
			w.once("rebase and resolve of a stalled merge not asked", "story", m.Story, "round", m.Round, "err", err)
		case asked:
			w.stalled[key] = true
		default:
			w.once("rebase and resolve of a stalled merge not asked yet", "story", m.Story, "round", m.Round, "reason", why)
		}
	}
}

// handStalled takes the rebase the job's sync found and left waiting in the
// story's worktree from a merger that can no longer settle it, and answers
// whether it did (ADR-0428 §2): from a merge that has stalled, or, as §4 has
// it, from one whose round is approved and continued when a later stop meets
// a merger that cannot be started. The story's agent has it then, or, when
// it cannot, nobody: the rebase is aborted, and the job sends the story back.
func (r *branchRebase) handStalled(out io.Writer) bool {
	p := r.p
	if p.o.Agent == nil {
		return false
	}
	m, err := upgrade.LoadRebase(p.e.Root, r.story)
	if err != nil {
		return false // none is open, or handToMerger says why it cannot be read
	}
	repo, err := openRepo(p.o, p.e.Root)
	if err != nil {
		return false
	}
	pending := m.Pending()
	var why string
	if len(pending) > 0 {
		if why, err = mergeStalled(p.o, p.e, repo, m); err != nil {
			fmt.Fprintf(out, "%s: %s's rebase merge was not judged for a stall: %v\n", r.source, r.story, err)
			p.o.Logger.Warn("rebase merge not judged for a stall", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "err", err.Error())
		}
	} else if len(r.conflicts) > 0 && storyWaits(repo, r.story) {
		// the sync stages every file of an approved round before it goes on,
		// so what conflicts now is a later stop, as git left it
		why = mergerOut(p.o, p.e.Root, p.o.Agent(p.e.Root))
	}
	if why == "" {
		return false
	}
	fmt.Fprintf(out, "%s: the merger can no longer settle %s: %s\n", r.source, m.Waits(), why)
	if err := r.takeStop(m, pending); err != nil {
		fmt.Fprintf(out, "%s: %s's agent does not take the conflicts either: %v\n", r.source, r.story, err)
		p.o.Logger.Warn("stalled rebase merge not handed to the story's agent; the job aborts the rebase", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "round", m.Round, "err", err.Error())
		r.abortStalled(out)
		return true
	}
	r.toAgent = true
	fmt.Fprintf(out, "%s: %s's agent has the conflicts, on a thread of its own, %s; flai left the rebase waiting in %s\n", r.source, r.story, rebaseStoppedTitle(r.story), r.worktree)
	p.o.Logger.Info("stalled rebase merge handed to the story's agent", "component", "serve", "root", p.e.Root, "story", r.story, "job_id", r.id, "round", m.Round, "reason", why, "paths", r.conflicts, "settled", r.settled)
	return true
}

// takeStop makes the stop of m the story's agent's: while flai serve can
// start the agent, it puts git's conflict back in each of pending, dropping
// what the merger wrote there, and then ends the merge as superseded, since
// the rebase still waits. The files come first, so that a path that cannot
// be put back leaves a merge the abort ends as aborted. r.conflicts are then
// every path still unmerged, the approved ones, which stay as they are on
// disk, among them, and r.settled those. An error leaves the stop with
// nobody.
func (r *branchRebase) takeStop(m *upgrade.RebaseMerge, pending []string) error {
	p, git := r.p, gitOf(r.p.o)
	if err := p.agentCanRun(r.story); err != nil {
		r.agentRefused = err
		return fmt.Errorf("it cannot be started: %w", err)
	}
	if len(pending) > 0 {
		if err := putConflictsBack(git, r.worktree, pending); err != nil {
			return fmt.Errorf("git's conflict could not be put back in %s: %w", strings.Join(pending, ", "), err)
		}
		// a pending path staged meanwhile is unmerged again
		r.conflicts = storygit.Conflicts(git, r.worktree)
		for _, path := range r.conflicts {
			if m.File(path) != nil && !slices.Contains(pending, path) {
				r.settled = append(r.settled, path)
			}
		}
	}
	if err := r.endMerge(upgrade.RebaseSuperseded); err != nil {
		return fmt.Errorf("the merge's record could not be ended: %w", err)
	}
	return nil
}

// putConflictsBack puts each of paths in worktree back as git left it when
// the rebase stopped. git checkout -m writes the conflict again, and refuses
// every path given when one of them lacks a side. A path one side deleted has
// no conflict text: git left the other side's file, which is put back whole,
// and a path both sides deleted has no file.
func putConflictsBack(git execx.Runner, worktree string, paths []string) error {
	out, err := git.Run(worktree, "git", append([]string{"ls-files", "-u", "-z", "--"}, paths...)...)
	if err != nil {
		return fmt.Errorf("list their unmerged sides: %w: %s", err, strings.TrimSpace(out))
	}
	stages := map[string]string{}
	for _, rec := range strings.Split(out, "\x00") {
		if meta, path, ok := strings.Cut(rec, "\t"); ok {
			stages[path] += meta[len(meta)-1:]
		}
	}
	args, gone := map[string][]string{}, []string(nil)
	for _, path := range paths {
		has := stages[path]
		ours, theirs := strings.Contains(has, "2"), strings.Contains(has, "3")
		switch {
		case has == "" || ours && theirs:
			// one staged since has no sides listed, and -m finds them again
			args["-m"] = append(args["-m"], path)
		case ours:
			args["--ours"] = append(args["--ours"], path)
		case theirs:
			args["--theirs"] = append(args["--theirs"], path)
		default:
			gone = append(gone, path)
		}
	}
	for _, how := range []string{"-m", "--ours", "--theirs"} {
		if len(args[how]) == 0 {
			continue
		}
		if said, err := git.Run(worktree, "git", append([]string{"checkout", how, "--"}, args[how]...)...); err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(said))
		}
	}
	return removeIn(worktree, gone)
}

// removeIn removes each of paths from worktree, following no link out of it:
// the story's container may have written the folders above them.
func removeIn(worktree string, paths []string) error {
	root, err := os.OpenRoot(worktree)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	for _, path := range paths {
		if err := root.Remove(filepath.FromSlash(path)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// abortStalled aborts the rebase of a stalled merge that nobody can take and
// ends the merge as aborted, so that the story goes back with no rebase
// waiting and no merge open to refuse its agent's next sync (ADR-0428 §2). A
// rebase git cannot abort still waits, as r.waits says, and its merge is
// ended as superseded, so that the agent told of it can continue it.
func (r *branchRebase) abortStalled(out io.Writer) {
	git, branch := gitOf(r.p.o), storygit.Branch(r.story)
	outcome := upgrade.RebaseAborted
	if err := storygit.AbortRebase(git, r.worktree, branch); err != nil {
		r.waits = fmt.Sprintf("flai could not abort the rebase: %v", err)
		fmt.Fprintf(out, "%s: %s\n", r.source, r.waits)
		if storygit.RebaseInProgress(git, r.worktree) {
			outcome = upgrade.RebaseSuperseded
		}
	} else {
		fmt.Fprintf(out, "%s: flai aborted the rebase of %s, so the branch is as it was\n", r.source, branch)
	}
	if err := r.endMerge(outcome); err != nil {
		fmt.Fprintf(out, "%s: %s's rebase merge was not finished as %s: %v\n", r.source, r.story, outcome, err)
		r.p.o.Logger.Warn("stalled rebase merge not finished", "component", "serve", "root", r.p.e.Root, "story", r.story, "job_id", r.id, "outcome", outcome, "err", err.Error())
	}
}
