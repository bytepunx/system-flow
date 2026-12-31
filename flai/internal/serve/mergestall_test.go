//go:build !windows

package serve

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// mergeStallWatch is a rebaseLab with a story in review, a merger watch on
// its project whose git reads a rebase waiting where mergeStallRound puts
// one, and the clock of the lab's launcher.
func mergeStallWatch(t *testing.T) (*agentLab, *mergerWatch, *labClock, string) {
	t.Helper()
	lab := rebaseLab(t)
	clock := &labClock{at: time.Now().UTC().Truncate(time.Second)}
	lab.l.now = clock.now
	story := lab.inProgress("Waits in review")
	lab.move(story, workitem.Review)
	o := lab.o
	o.Git = staysInReviewGit{}
	return lab, newMergerWatch(o, Entry{Key: "t", Name: "t", Root: lab.root}, lab.l, &sync.WaitGroup{}), clock, story
}

// mergeStallRound records round of story's rebase merge, stopped at at, with
// each of paths pending on one conflict block, and a rebase waiting in the
// story's worktree.
func mergeStallRound(lab *agentLab, story string, round int, at time.Time, paths ...string) {
	lab.t.Helper()
	lab.openRebase(story, round, at, at, paths...)
	for _, p := range paths {
		writeIn(lab.t, upgrade.RebasePath(lab.root, story), filepath.Join(upgrade.MainDir, p), "main's line\n")
		writeIn(lab.t, upgrade.RebasePath(lab.root, story), filepath.Join(upgrade.StoryDir, p), "the story's line\n")
		writeIn(lab.t, filepath.Join(lab.root, ".flai-cache", "worktrees", story), p, "main's line\n")
	}
	if err := os.MkdirAll(filepath.Join(lab.root, ".flai-cache", "worktrees", story, "rebase-merge"), 0o755); err != nil {
		lab.t.Fatal(err)
	}
}

// mergeStallTaken removes the request of story, as the verify pass takes it.
func mergeStallTaken(lab *agentLab, story string) {
	lab.t.Helper()
	if err := os.Remove(closeout.File(closeout.Dir(filepath.Join(lab.root, ".flai-cache")), story, closeout.RequestSuffix)); err != nil {
		lab.t.Fatal(err)
	}
}

// mergeStallNotAsked looks and fails the test when that asked a rebase and
// resolve of story.
func mergeStallNotAsked(lab *agentLab, w *mergerWatch, story, when string) {
	lab.t.Helper()
	w.look(context.Background())
	if _, asked := staysInReviewAsked(lab, story); asked {
		lab.t.Fatalf("a rebase and resolve of %s was asked %s", story, when)
	}
}

// mergeStallAsked looks and fails the test unless that asked, as flai, a
// rebase and resolve of story and journalled each of says.
func mergeStallAsked(lab *agentLab, w *mergerWatch, story, when string, says ...string) {
	lab.t.Helper()
	w.look(context.Background())
	req, asked := staysInReviewAsked(lab, story)
	if !asked || req.Story != story || req.Kind != closeout.KindResolve || req.By != storygit.SentBackAuthor {
		lab.t.Fatalf("%s the request of %s is %+v, asked %v; want a rebase and resolve by %s", when, story, req, asked, storygit.SentBackAuthor)
	}
	var details []string
	for _, e := range lab.entries() {
		if e.Method == resolveMethod && e.Outcome == autoResolveAsked {
			details = append(details, e.Detail)
		}
	}
	if len(details) == 0 {
		lab.t.Fatalf("%s the request of %s was not journalled", when, story)
	}
	for _, s := range append(says, "the merger can no longer settle "+story+"'s rebase merge", "ADR-0428 §2") {
		if !strings.Contains(details[len(details)-1], s) {
			lab.t.Errorf("%s the journal lacks %q:\n%s", when, s, details[len(details)-1])
		}
	}
	mergeStallTaken(lab, story)
}

// ADR-0428 §1, §2, I-0520: with the rebase-merge host action turned off, the
// watch asks, as flai, the rebase and resolve of a story in review whose
// rebase merge is open, once for its round, even with every pending block
// left open for the operator, who cannot settle one then; its next round is
// asked for again, and so is a round that stalls again after the merger had
// it back. The merge of a story in progress, which its agent has, and that of
// a story with no rebase waiting ask for nothing. Before S-1102 nobody was
// told of the merge.
func TestMergeStallOfAnActionTurnedOffIsAskedOncePerRound(t *testing.T) {
	lab, w, clock, story := mergeStallWatch(t)
	working := lab.inProgress("Works")
	idle := lab.inProgress("Rebased already")
	lab.move(idle, workitem.Review)
	lab.cfg.RebaseMerge = false
	mergeStallRound(lab, story, 1, clock.now(), "flai/a.go")
	mergeStallRound(lab, working, 1, clock.now(), "flai/b.go")
	lab.openRebase(idle, 1, clock.now(), clock.now(), "flai/c.go")
	if _, err := upgrade.ResolveIn(upgrade.RebaseStore(lab.root, story), "flai/a.go", 1, "either would do", true, roles.Merger, clock.now()); err != nil {
		t.Fatal(err)
	}
	mergeStallAsked(lab, w, story, "with the action off", rebaseMergeOff, "round 1", "hands the rebase waiting in")
	for _, id := range []string{working, idle} {
		if _, asked := staysInReviewAsked(lab, id); asked {
			t.Errorf("a rebase and resolve of %s was asked", id)
		}
	}
	mergeStallNotAsked(lab, w, story, "twice for one round")
	mergeStallRound(lab, story, 2, clock.add(time.Minute), "flai/a.go")
	mergeStallAsked(lab, w, story, "at the next round", "round 2")

	lab.hold()
	lab.cfg.RebaseMerge = true
	mergeStallNotAsked(lab, w, story, "while the merger has it back")
	lab.release(roles.Merger)
	lab.mergerEnded()
	lab.cfg.RebaseMerge = false
	mergeStallAsked(lab, w, story, "with the action off again", "round 2")
}

// ADR-0428 §1: a merger run that ended with a block it recorded nothing for,
// having failed or not, leaves the merge stalled: the watch asks the rebase
// and resolve once for the round, and starts no other merger. While the run
// is live, and while a message on a block's conversation awaits the merger,
// the merger has it, and nothing is asked.
func TestMergeStallOfAnEndedMergerRunIsAskedOncePerRound(t *testing.T) {
	for _, tc := range []struct{ name, exit, outcome string }{{"failed", "1", OutcomeFailed}, {"recorded nothing", "0", OutcomeWorked}} {
		t.Run(tc.name, func(t *testing.T) {
			lab, w, clock, story := mergeStallWatch(t)
			writeIn(t, lab.outDir, "exit-"+roles.Merger, tc.exit+"\n")
			lab.hold()
			mergeStallRound(lab, story, 1, clock.now(), "flai/a.go", "docs/b.md")
			mergeStallNotAsked(lab, w, story, "before the round's merger ran")
			mergeStallNotAsked(lab, w, story, "while its merger runs")
			// one block settled and one left for the operator settle no more
			// than their own file
			if _, err := upgrade.ResolveIn(upgrade.RebaseStore(lab.root, story), "docs/b.md", 1, "the operator's", true, roles.Merger, clock.now()); err != nil {
				t.Fatal(err)
			}
			lab.release(roles.Merger)
			lab.mergerEnded()
			if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
				t.Fatalf("%d merger runs started, want one", n)
			}

			repo, err := openRepo(w.o, lab.root)
			if err != nil {
				t.Fatal(err)
			}
			lab.sayIn(upgrade.RebasePath(lab.root, story), "flai/a.go", 1, "alex", clock.add(5*time.Second))
			m, err := upgrade.LoadRebase(lab.root, story)
			if err != nil {
				t.Fatal(err)
			}
			if why, err := mergeStalled(w.o, w.e, repo, m); why != "" || err != nil {
				t.Errorf("a merge whose conversation awaits the merger has stalled: %q, %v", why, err)
			}
			if err := os.RemoveAll(filepath.Join(upgrade.RebasePath(lab.root, story), upgrade.ConversationsDir)); err != nil {
				t.Fatal(err)
			}

			mergeStallAsked(lab, w, story, "once its merger ended", "the merger's run for round 1 ended "+tc.outcome, "left flai/a.go unsettled")
			mergeStallNotAsked(lab, w, story, "twice for one round")
			if n := lab.mergerStartsUnder(hostapi.ActionRebaseMerge); n != 1 {
				t.Errorf("%d merger runs started, want no other for the round", n)
			}
		})
	}
}

// ADR-0428 §1: a merge that waits its turn while the merger is busy with
// another, and one whose merger's start the budget state holds, have not
// stalled.
func TestMergeStallIsNotAMergeThatWaitsForTheMerger(t *testing.T) {
	t.Run("busy with another merge", func(t *testing.T) {
		lab, w, clock, story := mergeStallWatch(t)
		lab.hold()
		mergeStallRound(lab, "S-0000", 1, clock.now(), "flai/other.go") // before story's in the watch's order
		w.look(context.Background())
		if run := mergerRun(lab.state()); !run.running() || run.Merge != "S-0000" {
			t.Fatalf("the merger's run = %+v, want one on S-0000", run)
		}
		mergeStallRound(lab, story, 1, clock.now(), "flai/a.go")
		mergeStallNotAsked(lab, w, story, "while the merger is busy with another merge")
		lab.release(roles.Merger)
		lab.mergerEnded()
	})
	t.Run("held by the budget state", func(t *testing.T) {
		lab, w, clock, story := mergeStallWatch(t)
		lab.manifestAdds("roles:\n  merger:\n    agent:\n      harness: claude-code\n")
		lab.claudeStub()
		lab.holdBudget(time.Now().Add(time.Hour))
		mergeStallRound(lab, story, 1, clock.now(), "flai/a.go")
		mergeStallNotAsked(lab, w, story, "while the budget state holds the merger's start")
		if n := lab.logged("merger held"); n != 1 || mergerRun(lab.state()) != nil {
			t.Errorf("the merger's start was held %d times with the run %+v, want held once and none", n, mergerRun(lab.state()))
		}
	})
}

// ADR-0428 §1: while the rebase-merge action is on, a merge whose every
// pending block was left open on record is the operator's, though its
// merger's run has ended, and though the merger's agent is turned off since.
// A block with no decision, or a pending file with no block to decide, has
// nobody once that agent cannot be started. With no agent configuration
// nothing is judged.
func TestMergeStallIsNotABlockLeftOpenForTheOperator(t *testing.T) {
	lab, w, clock, story := mergeStallWatch(t)
	mergeStallRound(lab, story, 1, clock.now(), "flai/a.go")
	w.look(context.Background())
	lab.mergerEnded()
	if _, err := upgrade.ResolveIn(upgrade.RebaseStore(lab.root, story), "flai/a.go", 1, "either would do", true, roles.Merger, clock.now()); err != nil {
		t.Fatal(err)
	}
	mergeStallNotAsked(lab, w, story, "with its block left open for the operator")
	lab.manifestAdds("roles:\n  merger:\n    agent:\n      enabled: false\n")
	mergeStallNotAsked(lab, w, story, "with its block the operator's and the merger's agent off")

	agent := w.o.Agent
	mergeStallRound(lab, story, 2, clock.add(time.Minute), "flai/a.go")
	w.o.Agent = nil
	mergeStallNotAsked(lab, w, story, "with no agent configuration")
	w.o.Agent = agent
	mergeStallAsked(lab, w, story, "with the merger's agent off", "roles.merger.agent.enabled is false")
	mergeStallRound(lab, story, 3, clock.add(time.Minute), "logo.png")
	for _, side := range []string{upgrade.MainDir, upgrade.StoryDir} {
		writeIn(t, upgrade.RebasePath(lab.root, story), filepath.Join(side, "logo.png"), side+"\x00")
	}
	mergeStallAsked(lab, w, story, "with a binary file pending", "round 3")
}

// mergeStallExtra is a second file the rebase of mergeStallJob's story stops
// on, and its text as its merger settles it.
const (
	mergeStallExtra   = "extra.txt"
	mergeStallSettled = "main's extra line\nthe story's extra line\n"
)

// mergeStallGit is the system's git, but that a git checkout -m fails while
// noRestore is set, and a git rebase --abort while noAbort is.
type mergeStallGit struct {
	execx.System
	noRestore, noAbort *atomic.Bool
}

func (g mergeStallGit) Run(dir, name string, args ...string) (string, error) {
	if g.noRestore.Load() && len(args) > 1 && args[0] == "checkout" && args[1] == "-m" {
		return "error: path does not have all necessary versions", errors.New("exit status 1")
	}
	if g.noAbort.Load() && strings.Join(args, " ") == "rebase --abort" {
		return "", errors.New("fatal: the abort is refused")
	}
	return g.System.Run(dir, name, args...)
}

// mergeStallJobs is a staysInReviewLab whose story and main each add
// mergeStallExtra too, whose pass has a serve folder of its own, and whose
// merger can run, for the pass and for the sync, while on is set.
type mergeStallJobs struct {
	*verifyLab
	on, noRestore, noAbort atomic.Bool
	watch                  *mergerWatch
	ended                  int
}

func mergeStallJob(t *testing.T) *mergeStallJobs {
	t.Helper()
	base, fake := staysInReviewLab(t)
	lab := &mergeStallJobs{verifyLab: base}
	lab.on.Store(true)
	writeIn(t, lab.worktree, mergeStallExtra, "the story's extra line\n")
	runGit(t, lab.worktree, "add", "-A")
	runGit(t, lab.worktree, "commit", "-q", "--amend", "--no-edit")
	writeIn(t, lab.repo.Root, mergeStallExtra, "main's extra line\n")
	runGit(t, lab.repo.Root, "add", mergeStallExtra)
	runGit(t, lab.repo.Root, "commit", "-q", "--amend", "--no-edit")
	lab.pass.o.Dir = Dir(t.TempDir())
	lab.pass.o.Git = mergeStallGit{noRestore: &lab.noRestore, noAbort: &lab.noAbort}
	lab.pass.o.Agent = func(string) AgentConfig {
		return AgentConfig{RebaseMerge: lab.on.Load(), Command: []string{"true"}}
	}
	lab.pass.mergerCan = lab.canRun
	lab.pass.agentCan = func(string) error { return nil }
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") == syncArgv(lab.story) {
			calls := fake.ran()
			return lab.sync(out, envValue(calls[len(calls)-1].env, closeout.JobEnv))
		}
		return 0
	}
	lab.watch = newMergerWatch(lab.pass.o, lab.pass.e, newLauncher(lab.pass.o, lab.pass.e), &sync.WaitGroup{})
	return lab
}

// canRun says whether the merger can run, as MergerCanRun does.
func (lab *mergeStallJobs) canRun() (bool, string) {
	if lab.on.Load() {
		return true, ""
	}
	return false, rebaseMergeOff
}

// sync is staysInReviewSync with the merger the lab's canRun says it has.
func (lab *mergeStallJobs) sync(out io.Writer, job string) int {
	repo, err := workitem.Open(lab.worktree)
	if err != nil {
		fmt.Fprintf(out, "flai stream sync: %v\n", err)
		return 2
	}
	it, err := repo.Get(lab.story)
	if err != nil {
		fmt.Fprintf(out, "flai stream sync: %v\n", err)
		return 2
	}
	git := execx.System{}
	merger := upgrade.SyncMerger(git, lab.repo.Root, lab.story, lab.worktree, storygit.SentBackAuthor, time.Now, lab.canRun)
	res, err := storygit.Sync(storygit.SyncOptions{Runner: git, Repo: repo, Story: it, Now: time.Now(), Files: issues.SyncFiles(repo, it.ID, git, time.Now), Job: job, Merger: merger})
	if err != nil {
		fmt.Fprintf(out, "flai stream sync: %v\n", err)
		return 2
	}
	fmt.Fprintf(out, "flai stream sync: synced %v, resumed %v, conflicts: %s\n", res.Synced, res.Resumed, strings.Join(res.Conflicts, ", "))
	if !res.Synced {
		return 1
	}
	return 0
}

// job waits for the lab's next job to end and answers it.
func (lab *mergeStallJobs) job() closeout.Job {
	lab.t.Helper()
	lab.ended++
	lab.awaitVerified(lab.ended)
	var job closeout.Job
	waitFor(lab.t, "the job ended", func() bool {
		j, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
		job = j
		return err == nil && ok && !j.Running() && (lab.ended == 1 || j.By == storygit.SentBackAuthor)
	})
	return job
}

// recorded starts the pass and has its first job record the story's rebase
// merge; the merger settles mergeStallExtra, which approves it, and leaves
// staysInReviewNotes half written.
func (lab *mergeStallJobs) recorded() {
	lab.t.Helper()
	lab.start()
	lab.askResolve()
	job := lab.job()
	if job.Outcome != closeout.OutcomeStayed || !strings.Contains(job.Reason, "2 of 2 files wait") {
		lab.t.Fatalf("the first job: %+v\n%s", job, lab.logged())
	}
	writeIn(lab.t, lab.worktree, mergeStallExtra, mergeStallSettled)
	lab.settles(mergeStallExtra)
	writeIn(lab.t, lab.worktree, staysInReviewNotes, "the merger wrote half of it\n")
}

// settles has the merger record block 1 of path merged as it is on disk.
func (lab *mergeStallJobs) settles(path string) {
	lab.t.Helper()
	if _, err := upgrade.ResolveIn(upgrade.RebaseStore(lab.repo.Root, lab.story), path, 1, "kept both", false, roles.Merger, time.Now()); err != nil {
		lab.t.Fatal(err)
	}
}

// failedRun records a merger run on the story's merge that ended failed.
func (lab *mergeStallJobs) failedRun() {
	at := time.Now().UTC().Format(time.RFC3339)
	lab.pass.o.Dir.updateAgent(lab.repo.Root, func(st *AgentState) {
		st.Roles = map[string]map[string]*AgentRun{roles.Merger: {"": {Agent: roles.Merger, RoleName: roles.Merger, Merge: lab.story, Started: at, Ended: at, Outcome: OutcomeFailed}}}
	})
}

// file is the content of path in the story's worktree.
func (lab *mergeStallJobs) file(path string) string {
	lab.t.Helper()
	data, err := os.ReadFile(filepath.Join(lab.worktree, path))
	if err != nil {
		lab.t.Fatal(err)
	}
	return string(data)
}

// noMerge fails the test when the story's rebase merge is open, or when its
// finished record does not say outcome.
func (lab *mergeStallJobs) noMerge(outcome string) {
	lab.t.Helper()
	if _, err := upgrade.LoadRebase(lab.repo.Root, lab.story); !errors.Is(err, upgrade.ErrNoRebaseMerge) {
		lab.t.Errorf("the rebase merge is still open: %v", err)
	}
	found, _ := filepath.Glob(filepath.Join(lab.repo.Root, filepath.FromSlash(upgrade.MergeDir), upgrade.FinishedDir, lab.story, "*", upgrade.SessionFile))
	if len(found) != 1 {
		lab.t.Fatalf("finished merges %v, want one", found)
	}
	if data, err := os.ReadFile(found[0]); err != nil || !strings.Contains(string(data), `"outcome": "`+outcome+`"`) {
		lab.t.Errorf("the finished merge does not say %s: %v\n%s", outcome, err, data)
	}
}

// ADR-0428 §2, I-0520: a rebase merge recorded while the merger could run,
// whose merger then cannot settle it, the action turned off or its run ended
// failed, goes to the story's agent. The watch's next look asks the job,
// which leaves the story in review and approved with the rebase waiting, ends
// the merge as superseded, puts git's conflict back in the pending file,
// keeps the approved one as it is on disk, and opens Rebase stopped: S-nnnn,
// naming both, since git has both unmerged. The agent's resolution, git add,
// and flai stream sync then continue the rebase, with no merge to refuse it.
// Before S-1102 the job sent the story back, with the merge left open.
func TestMergeStallGoesToTheStorysAgentWithTheStoryInReview(t *testing.T) {
	t.Parallel()
	for name, stall := range map[string]func(*mergeStallJobs){
		"the action turned off": func(lab *mergeStallJobs) { lab.on.Store(false) },
		"its run ended failed":  (*mergeStallJobs).failedRun,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lab := mergeStallJob(t)
			lab.recorded()
			stall(lab)
			lab.watch.look(context.Background())
			job := lab.job()
			th := agentFallbackThread(lab.verifyLab)
			both := []string{mergeStallExtra, staysInReviewNotes}
			if job.Outcome != closeout.OutcomeStayed || job.Thread != th.ID || job.StoppedAt != closeout.StepRebase || !slices.Equal(job.Conflicts, both) {
				t.Errorf("the job: %+v\n%s", job, lab.logged())
			}
			if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story || !staysInReviewApproved(lab.verifyLab) {
				t.Errorf("the story is %s, last moved by %s, approved %v; want it left in review with its approval", status, by, staysInReviewApproved(lab.verifyLab))
			}
			if !storygit.RebaseInProgress(execx.System{}, lab.worktree) {
				t.Fatal("the rebase does not wait in the worktree for the story's agent")
			}
			lab.noMerge(upgrade.RebaseSuperseded)
			if got := lab.file(staysInReviewNotes); !strings.Contains(got, "<<<<<<<") || !strings.Contains(got, "main rewrote the first line") || !strings.Contains(got, "the story rewrote the first line") || strings.Contains(got, "half of it") {
				t.Errorf("git's conflict is not back in %s:\n%s", staysInReviewNotes, got)
			}
			if got := lab.file(mergeStallExtra); got != mergeStallSettled {
				t.Errorf("the approved %s was changed:\n%s", mergeStallExtra, got)
			}
			text := th.Entries()[0].Text
			for _, s := range []string{"- `" + mergeStallExtra + "`", "- `" + staysInReviewNotes + "`", "The merger settled `" + mergeStallExtra + "` before it stopped"} {
				if !strings.Contains(text, s) {
					t.Errorf("the thread lacks %q:\n%s", s, text)
				}
			}

			lab.watch.look(context.Background())
			if requestWaits(lab.pass.dir(), lab.story) {
				t.Error("the hand-over was asked twice")
			}

			resolved := staysInReviewNotesText("main and the story rewrote the first line")
			writeIn(t, lab.worktree, staysInReviewNotes, resolved)
			runGit(t, lab.worktree, "add", staysInReviewNotes, mergeStallExtra)
			var out strings.Builder
			if code := staysInReviewSync(lab.verifyLab, &out, ""); code != 0 || !strings.Contains(out.String(), "synced true, resumed true") {
				t.Fatalf("the agent's sync answered %d:\n%s", code, out.String())
			}
			if storygit.RebaseInProgress(execx.System{}, lab.worktree) || lab.file(staysInReviewNotes) != resolved || lab.file(mergeStallExtra) != mergeStallSettled {
				t.Errorf("the rebase was not continued over the agent's files:\n%s\n%s", lab.file(staysInReviewNotes), lab.file(mergeStallExtra))
			}
		})
	}
}

// ADR-0428 §2: when the story's agent cannot take a stalled merge, since it
// cannot be started, a path cannot be put back, or the merge's record cannot
// be ended, the job says so in its log, aborts the rebase, ends the merge as
// aborted where it can, and sends the story back, with no stop left waiting
// for nobody. The agent's next sync meets no open merge.
func TestMergeStallTheAgentCannotTakeSendsTheStoryBack(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		breaks func(*testing.T, *mergeStallJobs)
		says   string
		open   bool // the merge's record cannot be ended at all
	}{
		{"its agent cannot be started", func(_ *testing.T, lab *mergeStallJobs) {
			lab.pass.agentCan = func(string) error { return errors.New("the agent host action is off") }
		}, "it cannot be started: the agent host action is off", false},
		{"a path cannot be put back", func(_ *testing.T, lab *mergeStallJobs) { lab.noRestore.Store(true) }, "git's conflict could not be put back in " + staysInReviewNotes, false},
		{"its record cannot be ended", func(t *testing.T, lab *mergeStallJobs) {
			writeIn(t, lab.repo.Root, filepath.Join(filepath.FromSlash(upgrade.MergeDir), upgrade.FinishedDir), "a file where the folder goes\n")
		}, "the merge's record could not be ended", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			lab := mergeStallJob(t)
			head := runGit(t, lab.worktree, "rev-parse", "HEAD")
			tc.breaks(t, lab)
			lab.recorded()
			lab.on.Store(false)
			lab.watch.look(context.Background())
			job := lab.job()
			if job.Outcome != closeout.OutcomeSentBack || !strings.Contains(job.Reason, "which flai aborted, so the branch is as it was") {
				t.Errorf("the job: %+v", job)
			}
			if status, by := lab.status(); status != workitem.InProgress || by != storygit.SentBackAuthor {
				t.Errorf("the story is %s, last moved by %s; want it sent back", status, by)
			}
			if storygit.RebaseInProgress(execx.System{}, lab.worktree) || runGit(t, lab.worktree, "rev-parse", "HEAD") != head {
				t.Error("the rebase was not aborted")
			}
			for _, th := range lab.threadsOn() {
				if isRebaseStopped(th) {
					t.Errorf("a stop with nobody opened %s, %s", th.ID, th.Title)
				}
			}
			if !strings.Contains(lab.logged(), tc.says) {
				t.Errorf("the job's log lacks %q:\n%s", tc.says, lab.logged())
			}
			if tc.open {
				if !strings.Contains(lab.logged(), "rebase merge was not finished as aborted") {
					t.Errorf("the job's log does not say the merge is still open:\n%s", lab.logged())
				}
				return
			}
			lab.noMerge(upgrade.RebaseAborted)
			if err := lab.pass.agentCan(lab.story); err != nil && !strings.Contains(lab.threadsOn()[0].Entries()[0].Text, err.Error()) {
				t.Errorf("the send back does not say why the agent cannot be started:\n%s", lab.threadsOn()[0].Entries()[0].Text)
			}
		})
	}
}

// ADR-0428 §2: a rebase git refuses to abort, with no agent to take it, still
// waits as the story is sent back, and its merge ends as superseded, so that
// the agent told of it can continue it.
func TestMergeStallWhoseRebaseGitCannotAbortStillWaits(t *testing.T) {
	t.Parallel()
	lab := mergeStallJob(t)
	lab.pass.agentCan = func(string) error { return errors.New("the agent host action is off") }
	lab.noAbort.Store(true)
	lab.recorded()
	lab.on.Store(false)
	lab.watch.look(context.Background())
	job := lab.job()
	if job.Outcome != closeout.OutcomeSentBack || !strings.Contains(job.Reason, "which still waits in the worktree: flai could not abort the rebase") {
		t.Errorf("the job: %+v\n%s", job, lab.logged())
	}
	if status, _ := lab.status(); status != workitem.InProgress {
		t.Errorf("the story is %s; want it sent back", status)
	}
	if !storygit.RebaseInProgress(execx.System{}, lab.worktree) {
		t.Error("no rebase waits")
	}
	lab.noMerge(upgrade.RebaseSuperseded)
}

// ADR-0428 §2: a path both sides deleted has no file to put back. What the
// merger left there is removed, but not through a folder the container made a
// link out of the worktree.
func TestMergeStallRemovesNothingOutsideTheWorktree(t *testing.T) {
	t.Parallel()
	worktree, outside := t.TempDir(), t.TempDir()
	writeIn(t, worktree, "sub/gone.txt", "the merger's\n")
	writeIn(t, outside, "kept.txt", "not the story's\n")
	if err := os.Symlink(outside, filepath.Join(worktree, "link")); err != nil {
		t.Skip("no symlinks here")
	}
	if err := removeIn(worktree, []string{"sub/gone.txt", "sub/never.txt"}); err != nil {
		t.Error(err)
	}
	if _, err := os.Stat(filepath.Join(worktree, "sub", "gone.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the file is still there: %v", err)
	}
	if err := removeIn(worktree, []string{"link/kept.txt"}); err == nil {
		t.Error("a path through a link out of the worktree was taken")
	}
	if _, err := os.Stat(filepath.Join(outside, "kept.txt")); err != nil {
		t.Errorf("the file outside the worktree is gone: %v", err)
	}
}

// ADR-0428 §2: the job judges the merge again: one asked for whose merger can
// run once more stays the merger's, its record open and its files untouched.
func TestMergeStallJudgedAgainByTheJobLeavesTheMergeToAMergerThatIsBack(t *testing.T) {
	t.Parallel()
	lab := mergeStallJob(t)
	lab.recorded()
	if asked, why, err := askRebaseContinuation(lab.pass.o, lab.pass.e, &upgrade.RebaseMerge{Story: lab.story, Worktree: lab.worktree, Round: 1}, "asked while the action was off"); !asked || err != nil {
		t.Fatalf("not asked: %s, %v", why, err)
	}
	job := lab.job()
	if job.Outcome != closeout.OutcomeStayed || job.Thread != "" || !strings.Contains(job.Reason, "which the merger has: "+lab.story+"'s rebase merge, round 1, 1 of 2 files wait: "+staysInReviewNotes) {
		t.Errorf("the job: %+v\n%s", job, lab.logged())
	}
	if m, err := upgrade.LoadRebase(lab.repo.Root, lab.story); err != nil || len(m.Pending()) != 1 || lab.file(staysInReviewNotes) != "the merger wrote half of it\n" {
		t.Errorf("the merge %+v, %v, and its file %q; want both as they were", m, err, lab.file(staysInReviewNotes))
	}
}

// ADR-0428 §4: once a round is approved, a later stop of the rebase its
// continuation goes on with goes to the story's agent while the merger
// cannot run, with git's conflict as git left it. Before S-1102 the job sent
// the story back with the rebase waiting and the approved merge left open.
func TestMergeStallOfALaterStopGoesToTheStorysAgent(t *testing.T) {
	t.Parallel()
	lab := mergeStallJob(t)
	last := func(text, line string) string { return strings.Replace(text, "the sixth line", line, 1) }
	writeIn(t, lab.worktree, staysInReviewNotes, last(staysInReviewNotesText("the story rewrote the first line"), "the story rewrote the last line"))
	runGit(t, lab.worktree, "commit", "-q", "-am", "docs: ["+lab.story+"] the story's last line")
	writeIn(t, lab.repo.Root, staysInReviewNotes, last(staysInReviewNotesText("main rewrote the first line"), "main rewrote the last line"))
	runGit(t, lab.repo.Root, "commit", "-q", "--amend", "--no-edit", "-a")
	lab.recorded()
	writeIn(t, lab.worktree, staysInReviewNotes, last(staysInReviewNotesText("both rewrote the first line"), "main rewrote the last line"))
	lab.settles(staysInReviewNotes)
	lab.on.Store(false)
	lab.watch.look(context.Background())
	job := lab.job()
	th := agentFallbackThread(lab.verifyLab)
	if job.Outcome != closeout.OutcomeStayed || job.Thread != th.ID || !slices.Equal(job.Conflicts, []string{staysInReviewNotes}) {
		t.Errorf("the job: %+v\n%s", job, lab.logged())
	}
	lab.noMerge(upgrade.RebaseSuperseded)
	if got := lab.file(staysInReviewNotes); !strings.Contains(got, "<<<<<<<") || !strings.Contains(got, "both rewrote the first line") || !strings.Contains(got, "the story rewrote the last line") {
		t.Errorf("%s at the later stop:\n%s", staysInReviewNotes, got)
	}
	if text := th.Entries()[0].Text; strings.Contains(text, "The merger settled") {
		t.Errorf("the thread says the merger settled a file of an earlier stop:\n%s", text)
	}
	if status, _ := lab.status(); status != workitem.Review || !storygit.RebaseInProgress(execx.System{}, lab.worktree) {
		t.Errorf("the story is %s; want it in review with its rebase waiting", status)
	}
}

// ADR-0428 §2: a pending path one side deleted, for which git checkout -m
// refuses every path it is given, is put back as git left it, with the other
// side's file, beside one both sides changed, whose conflict text is written
// again, and one staged since the stop, which is unmerged again.
func TestMergeStallPutsBackAPathOneSideDeleted(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("needs git")
	}
	root := t.TempDir()
	runGit(t, root, "init", "-q", "-b", "main")
	for _, kv := range [][2]string{{"user.name", "t"}, {"user.email", "t@example.com"}, {"commit.gpgsign", "false"}} {
		runGit(t, root, "config", kv[0], kv[1])
	}
	paths := []string{"both.txt", "main deleted.txt", "staged.txt", "story-deleted.txt"}
	write := func(text string) {
		for _, p := range paths {
			writeIn(t, root, p, text)
		}
	}
	write("base\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	runGit(t, root, "checkout", "-q", "-b", "story")
	write("the story's\n")
	runGit(t, root, "rm", "-q", "-f", "story-deleted.txt")
	runGit(t, root, "commit", "-q", "-am", "story")
	runGit(t, root, "checkout", "-q", "main")
	write("main's\n")
	runGit(t, root, "rm", "-q", "-f", "main deleted.txt")
	runGit(t, root, "commit", "-q", "-am", "main")
	runGit(t, root, "checkout", "-q", "story")
	git := execx.System{}
	if _, err := git.Run(root, "git", "rebase", "main"); err == nil {
		t.Fatal("the rebase did not stop")
	}
	if got := storygit.Conflicts(git, root); !slices.Equal(got, paths) {
		t.Fatalf("the rebase stopped on %q, want %q", got, paths)
	}
	left := map[string]string{}
	read := func(p string) string {
		data, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for _, p := range paths {
		left[p] = read(p)
	}
	write("the merger's\n")
	runGit(t, root, "add", "staged.txt")
	if err := putConflictsBack(git, root, paths); err != nil {
		t.Fatal(err)
	}
	if got := storygit.Conflicts(git, root); !slices.Equal(got, paths) {
		t.Errorf("unmerged after: %q, want %q", got, paths)
	}
	for _, p := range paths {
		got := read(p)
		if strings.Contains(left[p], "<<<<<<<") {
			// git words the marker's label anew
			if !strings.Contains(got, "<<<<<<<") || !strings.Contains(got, "main's") || !strings.Contains(got, "the story's") || strings.Contains(got, "merger") {
				t.Errorf("%s holds:\n%s\nwant git's conflict", p, got)
			}
		} else if got != left[p] {
			t.Errorf("%s holds %q, want %q", p, got, left[p])
		}
	}
}
