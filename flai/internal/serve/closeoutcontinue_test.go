//go:build !windows

package serve

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/storygit"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// closeOutContinuesMark opens a conflict as git writes it. It is built here,
// so that no line of this file begins with a marker.
const closeOutContinuesMark = "<<<<<<" + "<"

// closeOutContinues is a staysInReviewLab whose rebase stops for the story's
// agent, since the merger cannot run until merger is set, whose agent runs on
// the container harness when made so, and whose job's git is the system's.
// The jobs' other processes are the fake runner's.
type closeOutContinues struct {
	*verifyLab
	fake   *fakeCloseOut
	merger atomic.Bool
	ended  int
}

func closeOutContinuesLab(t *testing.T, container bool) *closeOutContinues {
	t.Helper()
	base, fake := staysInReviewLab(t)
	lab := &closeOutContinues{verifyLab: base, fake: fake}
	lab.agentFallbackOn()
	lab.pass.mergerCan = func() (bool, string) {
		if lab.merger.Load() {
			return true, ""
		}
		return false, rebaseMergeOff
	}
	lab.pass.recordMerge = nil // the merges are recorded for real
	if container {
		runsInContainer(t, lab.verifyLab)
	}
	fake.answer = func(argv []string, out io.Writer) int {
		if strings.Join(argv, " ") != syncArgv(lab.story) {
			return 0
		}
		calls := fake.ran()
		job := envValue(calls[len(calls)-1].env, closeout.JobEnv)
		if lab.merger.Load() {
			return staysInReviewSync(lab.verifyLab, out, job)
		}
		return lab.streamSync(out, job)
	}
	lab.pass.run = func(ctx context.Context, dir string, env []string, out io.Writer, argv []string) (int, error) {
		if argv[0] == "git" {
			_, _ = fake.run(ctx, dir, env, io.Discard, argv)
			return runCloseOut(ctx, dir, env, out, argv)
		}
		return fake.run(ctx, dir, env, out, argv)
	}
	return lab
}

// amend rewrites files, by path, in dir and amends its head commit with
// them; a file whose text is empty is removed.
func (lab *closeOutContinues) amend(dir string, files map[string]string) {
	lab.t.Helper()
	for path, text := range files {
		if text == "" {
			runGit(lab.t, dir, "rm", "-q", "-f", path)
			continue
		}
		writeIn(lab.t, dir, path, text)
		runGit(lab.t, dir, "add", path)
	}
	runGit(lab.t, dir, "commit", "-q", "--amend", "--no-edit")
}

// stop starts the pass and has the operator's rebase and resolve stop on
// paths, left waiting for the story's agent, and answers the thread.
func (lab *closeOutContinues) stop(paths ...string) *threads.Thread {
	lab.t.Helper()
	lab.start()
	if a := lab.askResolve(); !a.Started {
		lab.t.Fatalf("the rebase and resolve did not start: %+v", a)
	}
	job := lab.end()
	if job.Outcome != closeout.OutcomeStayed || job.Settled != "" || !slices.Equal(job.Conflicts, paths) || !slices.Equal(lab.unmerged(), paths) {
		lab.t.Fatalf("the first stop: %+v, unmerged %q\n%s", job, lab.unmerged(), lab.logged())
	}
	return agentFallbackThread(lab.verifyLab)
}

// end waits for the lab's next job to end and answers it.
func (lab *closeOutContinues) end() closeout.Job {
	lab.t.Helper()
	lab.ended++
	lab.awaitVerified(lab.ended)
	waitFor(lab.t, "the job's end counted", func() bool { return lab.jobs() == 0 })
	job, ok, err := closeout.ReadJob(lab.repo.CacheDir(), lab.story)
	if err != nil || !ok || job.Running() {
		lab.t.Fatalf("the ended job: %+v %v %v", job, ok, err)
	}
	return job
}

// closesOut asks for the close-out as the story's agent does with the MCP
// tool verify, and answers the job once it ended and its log.
func (lab *closeOutContinues) closesOut() (closeout.Job, string) {
	lab.t.Helper()
	if a := lab.ask(closeout.Request{Message: "close out"}); !a.Started {
		lab.t.Fatalf("the close-out did not start: %+v", a)
	}
	job := lab.end()
	return job, lab.logged()
}

// unmerged are the paths git still has unmerged in the story's worktree.
func (lab *closeOutContinues) unmerged() []string {
	lab.t.Helper()
	return storygit.Conflicts(execx.System{}, lab.worktree)
}

// staged are the git add commands the jobs ran.
func (lab *closeOutContinues) staged() [][]string {
	var out [][]string
	for _, argv := range argvs(lab.fake.ran()) {
		if argv[0] == "git" && slices.Contains(argv, "--literal-pathspecs") {
			out = append(out, argv)
		}
	}
	return out
}

// waits fails the test unless job stopped at its rebase, the rebase still
// waits, and the story stays in review with its approval, and answers what
// flai wrote last on the story's one open thread.
func (lab *closeOutContinues) waits(job closeout.Job) string {
	lab.t.Helper()
	th := agentFallbackThread(lab.verifyLab)
	if job.Kind != closeout.KindResolve || job.Verdict != closeout.VerdictStopped || job.StoppedAt != closeout.StepRebase || job.Outcome != closeout.OutcomeStayed || job.Thread != th.ID {
		lab.t.Errorf("the job did not stop at its rebase with the story kept: %+v\n%s", job, lab.logged())
	}
	if !storygit.RebaseInProgress(execx.System{}, lab.worktree) {
		lab.t.Errorf("the rebase no longer waits:\n%s", lab.logged())
	}
	lab.inReview()
	// two entries of one second read as one
	return th.Body[strings.LastIndex(th.Body, "flai serve's rebase and resolve job "):]
}

// inReview fails the test unless the story is in review, where its agent
// moved it, with its approval.
func (lab *closeOutContinues) inReview() {
	lab.t.Helper()
	if status, by := lab.status(); status != workitem.Review || by != "agent-"+lab.story || !staysInReviewApproved(lab.verifyLab) {
		lab.t.Errorf("the story is %s, last moved by %s, approved %v; want it left in review with its approval", status, by, staysInReviewApproved(lab.verifyLab))
	}
}

// continued fails the test unless job continued the rebase and passed, with
// path holding text at the branch's head, "" for a file that is gone, and the
// story kept in review.
func (lab *closeOutContinues) continued(job closeout.Job, path, text string) {
	lab.t.Helper()
	if job.Kind != closeout.KindResolve || job.Verdict != closeout.VerdictPassed || job.Outcome != closeout.OutcomeStayed || !strings.Contains(job.Reason, "ready to accept") {
		lab.t.Fatalf("the job did not continue the rebase and pass: %+v\n%s", job, lab.logged())
	}
	if storygit.RebaseInProgress(execx.System{}, lab.worktree) {
		lab.t.Error("the rebase still waits")
	}
	if got := runGit(lab.t, lab.worktree, "ls-tree", "--name-only", "HEAD", path); (got == "") != (text == "") {
		lab.t.Errorf("%s at the branch's head is %q, want its text %q", path, got, text)
	} else if text != "" {
		if got := runGit(lab.t, lab.worktree, "show", "HEAD:"+path) + "\n"; got != text {
			lab.t.Errorf("%s at the branch's head:\n%s\nwant:\n%s", path, got, text)
		}
	}
	lab.inReview()
}

// ADR-0428 §4, I-0520's third case: the agent of a story in review, in a
// container that cannot write the main checkout's .git, resolves its rebase's
// stop on disk, stages nothing, and asks for the close-out while its
// container runs. The host stages the path and continues the rebase, the
// close-out runs in the story's container, the story stays in review, and the
// thread is resolved. Before S-1102 the close-out stopped at the unfinished
// rebase and the agent had no way on. An agent on the host has the same.
func TestCloseOutContinuesTheRebaseTheAgentSettled(t *testing.T) {
	t.Parallel()
	for name, container := range map[string]bool{"in a container": true, "on the host": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			lab := closeOutContinuesLab(t, container)
			if container {
				lab.agentContainerRuns()
			}
			th := lab.stop(staysInReviewNotes)
			if text := th.Entries()[0].Text; !strings.Contains(text, "In a container, which cannot write the host's git, do neither: resolve each path, leave no conflict marker, and call `verify`") {
				t.Errorf("the thread does not tell an agent in a container what to do:\n%s", text)
			}
			asked := len(lab.fake.ran())
			resolved := staysInReviewNotesText("main and the story rewrote the first line")
			writeIn(t, lab.worktree, staysInReviewNotes, resolved)
			job, log := lab.closesOut()
			lab.continued(job, staysInReviewNotes, resolved)
			if job.By != "agent-"+lab.story || job.Message != "close out" || job.Settled == "" {
				t.Errorf("the job is not the agent's close-out: %+v", job)
			}
			calls := lab.fake.ran()[asked:]
			at := func(what string, is func([]string) bool) int {
				i := slices.IndexFunc(calls, func(c closeOutCall) bool { return is(c.argv) })
				if i < 0 {
					t.Fatalf("the job ran no %s: %q\n%s", what, argvs(calls), log)
				}
				return i
			}
			add := at("git add", func(a []string) bool { return a[0] == "git" && slices.Contains(a, "--literal-pathspecs") })
			sync := at("sync", func(a []string) bool { return strings.Join(a, " ") == syncArgv(lab.story) })
			closed := at("close-out", func(a []string) bool {
				if container {
					return a[0] == "docker" && a[1] == "run"
				}
				return a[0] == "sh" && a[1] == closeOutScript
			})
			if add > sync || sync > closed || calls[add].argv[len(calls[add].argv)-1] != staysInReviewNotes {
				t.Errorf("the job ran %q, want the path staged, then the sync, then the close-out", argvs(calls))
			}
			if container {
				for _, want := range append(storyGitDir(lab.repo.Root, lab.story, lab.worktree), hostGitConfig(lab.repo.Root)...) {
					if !envHas(calls[add].env, want) {
						t.Errorf("the host's git add lacks %s: %q", want, gitEnvSaid(calls[add].env))
					}
				}
			}

			head := runGit(t, lab.worktree, "rev-parse", "HEAD")
			if err := verify.KeepAt(lab.repo, head, verify.Report{Story: lab.story, Commit: head, Passed: true, RanAt: time.Now().Add(time.Second)}); err != nil {
				t.Fatal(err)
			}
			newLauncher(lab.pass.o, lab.pass.e).resolveRebaseStopped(lab.repo)
			if got, err := threads.Get(lab.repo, th.ID); err != nil || got.Open() {
				t.Errorf("the thread is still open: %+v %v", got, err)
			}
		})
	}
}

// ADR-0428 §4: with a conflict marker left in one of two paths, the job
// stages neither and leaves the rebase with the agent. It stops at its
// rebase, and its entry on the thread names the path that still has one and
// not the other. Asked again once that is settled too, it continues.
func TestCloseOutContinuesNothingWhileAMarkerIsLeft(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	lab.amend(lab.worktree, map[string]string{mergeStallExtra: "the story's extra line\n"})
	lab.amend(lab.repo.Root, map[string]string{mergeStallExtra: "main's extra line\n"})
	both := []string{mergeStallExtra, staysInReviewNotes}
	lab.stop(both...)
	writeIn(t, lab.worktree, mergeStallExtra, mergeStallSettled)
	job, log := lab.closesOut()
	text := lab.waits(job)
	if got := lab.unmerged(); !slices.Equal(got, both) || len(lab.staged()) != 0 {
		t.Errorf("unmerged %q after %q, want both paths and nothing staged", got, lab.staged())
	}
	if !strings.Contains(text, "- `"+staysInReviewNotes+"`: a conflict marker at line 1") || strings.Contains(text, mergeStallExtra) {
		t.Errorf("the thread does not name the path with a marker alone:\n%s", text)
	}
	if !strings.Contains(job.Reason, "flai staged nothing, as not every path is settled: "+staysInReviewNotes) || strings.Contains(log, "synced") {
		t.Errorf("the job's reason %q, its log:\n%s", job.Reason, log)
	}
	resolved := staysInReviewNotesText("main and the story rewrote the first line")
	writeIn(t, lab.worktree, staysInReviewNotes, resolved)
	job, _ = lab.closesOut()
	lab.continued(job, staysInReviewNotes, resolved)
	lab.continued(job, mergeStallExtra, mergeStallSettled)
}

// ADR-0428 §4: a path the agent's resolution deleted is staged as deleted,
// and one whose name git would read as a pattern is staged alone.
func TestCloseOutContinuesOverADeletedPath(t *testing.T) {
	t.Parallel()
	const odd = "*.txt"
	lab := closeOutContinuesLab(t, true)
	lab.amend(lab.worktree, map[string]string{staysInReviewNotes: "", odd: "the story's\n"})
	lab.amend(lab.repo.Root, map[string]string{odd: "main's\n"})
	lab.stop(odd, staysInReviewNotes)
	if err := os.Remove(filepath.Join(lab.worktree, staysInReviewNotes)); err != nil {
		t.Fatal(err)
	}
	writeIn(t, lab.worktree, odd, "both\n")
	job, _ := lab.closesOut()
	lab.continued(job, staysInReviewNotes, "")
	lab.continued(job, odd, "both\n")
}

// closeOutContinuesTwice gives the lab's story a second commit that stops the
// rebase again once the first is continued, and answers the text of the first
// stop's resolution and of the second's.
func closeOutContinuesTwice(lab *closeOutContinues) (first, second string) {
	lab.t.Helper()
	last := func(first, line string) string {
		return strings.Replace(staysInReviewNotesText(first), "the sixth line", line, 1)
	}
	writeIn(lab.t, lab.worktree, staysInReviewNotes, last("the story rewrote the first line", "the story rewrote the last line"))
	runGit(lab.t, lab.worktree, "commit", "-q", "-am", "docs: ["+lab.story+"] the story's last line")
	lab.amend(lab.repo.Root, map[string]string{staysInReviewNotes: last("main rewrote the first line", "main rewrote the last line")})
	return last("both rewrote the first line", "main rewrote the last line"), last("both rewrote the first line", "both rewrote the last line")
}

// ADR-0428 §3, §4: a second stop, after the one the job continued, goes back
// to the agent on the thread while the merger cannot run, and the close-out
// asked for once that is settled continues it too.
func TestCloseOutContinuesASecondStop(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	first, second := closeOutContinuesTwice(lab)
	lab.stop(staysInReviewNotes)
	writeIn(t, lab.worktree, staysInReviewNotes, first)
	job, _ := lab.closesOut()
	text := lab.waits(job)
	if !slices.Equal(job.Conflicts, []string{staysInReviewNotes}) || !slices.Equal(lab.unmerged(), []string{staysInReviewNotes}) || !strings.Contains(text, "the rebase stopped on conflicts") || !strings.Contains(text, "- `"+staysInReviewNotes+"`") {
		t.Errorf("the second stop: %+v, on the thread:\n%s", job, text)
	}
	if got := readText(t, filepath.Join(lab.worktree, staysInReviewNotes)); !strings.Contains(got, closeOutContinuesMark) || !strings.Contains(got, "both rewrote the first line") {
		t.Errorf("the second stop is not git's over the first's resolution:\n%s", got)
	}
	writeIn(t, lab.worktree, staysInReviewNotes, second)
	job, _ = lab.closesOut()
	lab.continued(job, staysInReviewNotes, second)
}

// ADR-0428 §4: a second stop goes to the merger while it can run, with no new
// entry for the agent, whose next close-out then stages nothing of what the
// merger is writing.
func TestCloseOutContinuesToASecondStopTheMergerTakes(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	first, _ := closeOutContinuesTwice(lab)
	th := lab.stop(staysInReviewNotes)
	lab.merger.Store(true)
	writeIn(t, lab.worktree, staysInReviewNotes, first)
	job, log := lab.closesOut()
	if job.Outcome != closeout.OutcomeStayed || job.Thread != "" || !strings.Contains(job.Reason, "which the merger has") {
		t.Fatalf("the merger does not have the second stop: %+v\n%s", job, log)
	}
	if m, err := upgrade.LoadRebase(lab.repo.Root, lab.story); err != nil || len(m.Pending()) != 1 {
		t.Fatalf("the merge: %+v %v", m, err)
	}
	if got := agentFallbackThread(lab.verifyLab); got.Body != th.Body {
		t.Errorf("the thread has a new entry for a stop the merger has:\n%s", got.Body)
	}
	writeIn(t, lab.worktree, staysInReviewNotes, "the merger wrote half of it\n")
	job, log = lab.closesOut()
	if len(lab.staged()) != 1 || !slices.Equal(lab.unmerged(), []string{staysInReviewNotes}) || !strings.Contains(job.Reason, "which the merger has") || !strings.Contains(log, "so flai staged nothing") {
		t.Errorf("staged %q, unmerged %q, the job %+v\n%s", lab.staged(), lab.unmerged(), job, log)
	}
	lab.inReview()
}

// ADR-0428 §4: a git add that fails ends the job stopped at its rebase with
// git's words on the thread and nothing staged, the rebase waiting with the
// agent; asked again once it can, the job continues.
func TestCloseOutContinuesNothingWhenGitCannotStage(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	lab.stop(staysInReviewNotes)
	resolved := staysInReviewNotesText("main and the story rewrote the first line")
	writeIn(t, lab.worktree, staysInReviewNotes, resolved)
	lock := filepath.Join(lab.repo.Root, ".git", "worktrees", lab.story, "index.lock")
	writeText(t, lock, "")
	job, log := lab.closesOut()
	text := lab.waits(job)
	if !strings.Contains(text, "Git could not stage the paths") || !strings.Contains(text, "index.lock") || !strings.Contains(job.Reason, "index.lock") || strings.Contains(log, "synced") {
		t.Errorf("git's words are not told: the reason %q, the thread:\n%s", job.Reason, text)
	}
	if got := lab.unmerged(); !slices.Equal(got, []string{staysInReviewNotes}) {
		t.Errorf("unmerged %q, want nothing staged", got)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	job, _ = lab.closesOut()
	lab.continued(job, staysInReviewNotes, resolved)
}

// ADR-0428 §4: when git cannot list what changed, the job stages nothing and
// leaves the rebase with the agent, with git's words on the thread.
func TestCloseOutContinuesNothingWhenGitCannotListTheChanges(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	run := lab.pass.run
	lab.pass.run = func(ctx context.Context, dir string, env []string, out io.Writer, argv []string) (int, error) {
		if argv[0] == "git" && slices.Contains(argv, "--name-only") && slices.Contains(argv, "--ignore-submodules=dirty") {
			_, _ = io.WriteString(out, "fatal: the index is corrupt\n")
			return 128, nil
		}
		return run(ctx, dir, env, out, argv)
	}
	lab.stop(staysInReviewNotes)
	writeIn(t, lab.worktree, staysInReviewNotes, "settled\n")
	job, _ := lab.closesOut()
	if text := lab.waits(job); !strings.Contains(text, "git could not list the files that changed") || !strings.Contains(text, "fatal: the index is corrupt") {
		t.Errorf("the thread:\n%s", text)
	}
	if len(lab.staged()) != 0 || !slices.Equal(lab.unmerged(), []string{staysInReviewNotes}) {
		t.Errorf("staged %q, unmerged %q", lab.staged(), lab.unmerged())
	}
}

// ADR-0274, ADR-0428 §4: git pointers the container changed refuse the
// request while its container runs, as they do for any close-out, and
// changed during the job they refuse before the host runs any git to stage.
func TestCloseOutContinuesNothingThroughChangedGitPointers(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	lab.agentContainerRuns()
	lab.stop(staysInReviewNotes)
	writeIn(t, lab.worktree, staysInReviewNotes, "settled\n")
	stop := waitingStop(execx.System{}, lab.worktree)
	ran, right := len(lab.fake.ran()), readText(t, filepath.Join(lab.worktree, ".git"))
	lab.write(".git", "gitdir: "+filepath.Join(lab.worktree, "evil.git")+"\n")
	if a := lab.ask(closeout.Request{Message: "close out"}); !a.Refused() || !strings.Contains(a.Reason, "a container of "+lab.story+" is running, its agent's") {
		t.Errorf("the request was not refused: %+v", a)
	}

	r := newResolveJob(lab.pass, lab.story, lab.story+"-1", lab.worktree, "", true, nil)
	r.agentStop = stop
	var out strings.Builder
	if r.stageStop(context.Background(), &out, nil) || r.staged || r.toAgent || !strings.Contains(r.waits, "only "+lab.story+"'s container could have changed it during the job") {
		t.Errorf("the job did not refuse the changed pointer: %q\n%s", r.waits, out.String())
	}
	if calls := lab.fake.ran(); stop == "" || len(calls) != ran {
		t.Errorf("the host ran %q through a changed pointer", argvs(calls[ran:]))
	}
	lab.write(".git", right)
	if got := lab.unmerged(); !slices.Equal(got, []string{staysInReviewNotes}) {
		t.Errorf("unmerged %q, want nothing staged", got)
	}
}

// ADR-0428 §4: the requests that stay as they were: the operator's rebase and
// resolve over a stop the agent settled on disk stages nothing and leaves it
// with the agent, a close-out of a story in progress with its rebase waiting
// is a close-out, and so is one in review with no rebase waiting.
func TestCloseOutContinuesOnlyForAWaitingStorysAgent(t *testing.T) {
	t.Parallel()
	t.Run("the operator's rebase and resolve", func(t *testing.T) {
		t.Parallel()
		lab := closeOutContinuesLab(t, false)
		lab.stop(staysInReviewNotes)
		writeIn(t, lab.worktree, staysInReviewNotes, "settled\n")
		lab.askResolve()
		job := lab.end()
		lab.waits(job)
		if job.Settled != "" || len(lab.staged()) != 0 || !slices.Equal(lab.unmerged(), []string{staysInReviewNotes}) {
			t.Errorf("the operator's job staged %q: %+v", lab.staged(), job)
		}
	})
	t.Run("a story in progress", func(t *testing.T) {
		t.Parallel()
		lab := closeOutContinuesLab(t, false)
		lab.stop(staysInReviewNotes)
		writeIn(t, lab.worktree, staysInReviewNotes, "settled\n")
		lab.moveStory(workitem.InProgress)
		job, _ := lab.closesOut()
		if job.Kind != "" || job.Settled != "" || len(lab.staged()) != 0 || !slices.Equal(lab.unmerged(), []string{staysInReviewNotes}) || !storygit.RebaseInProgress(execx.System{}, lab.worktree) {
			t.Errorf("the close-out of a story in progress: %+v, staged %q", job, lab.staged())
		}
	})
	t.Run("no rebase waiting", func(t *testing.T) {
		t.Parallel()
		lab := closeOutContinuesLab(t, false)
		lab.stop(staysInReviewNotes)
		runGit(t, lab.worktree, "rebase", "--abort")
		ran := len(lab.fake.ran())
		job, _ := lab.closesOut()
		if got := argvs(lab.fake.ran()[ran:]); job.Kind != "" || job.Settled != "" || len(got) != 1 || got[0][1] != closeOutScript {
			t.Errorf("the close-out with no rebase waiting: %+v ran %q", job, got)
		}
	})
}

// ADR-0428 §4: what the sync refuses beside a conflict does not strand an
// agent that cannot stage. A tracked file it changed for the resolution is
// staged with it. A line of seven equals signs, which flai does not take for a
// marker and git's own check does, is told on the thread, with the story kept,
// and the path is staged again once it is changed.
func TestCloseOutContinuesOverWhatElseTheSyncRefuses(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	lab.stop(staysInReviewNotes)
	script := stubCloseOut + "# the resolution needs this\n"
	writeIn(t, lab.worktree, closeOutScript, script)
	underlined := staysInReviewNotesText("both rewrote the first line\n" + strings.Repeat("=", 7))
	writeIn(t, lab.worktree, staysInReviewNotes, underlined)
	job, _ := lab.closesOut()
	if text := lab.waits(job); !strings.Contains(text, "git still reads these paths as unresolved") || !strings.Contains(text, "- `"+staysInReviewNotes+"`\n") || strings.Contains(text, closeOutScript) {
		t.Errorf("the thread does not name the path git refuses alone:\n%s", text)
	}
	resolved := strings.Replace(underlined, strings.Repeat("=", 7), strings.Repeat("=", 27), 1)
	writeIn(t, lab.worktree, staysInReviewNotes, resolved)
	job, _ = lab.closesOut()
	lab.continued(job, staysInReviewNotes, resolved)
	lab.continued(job, closeOutScript, script)
}

// ADR-0320 §5, ADR-0428 §4: a request held for an upgrade, and the one flai
// serve asks again for an interrupted job, keep the stop the agent settled,
// and the job stages that stop alone: at a later one, whose conflict may
// leave no marker, the agent said nothing.
func TestCloseOutContinuesOnlyTheStopItWasAskedOn(t *testing.T) {
	t.Parallel()
	lab := closeOutContinuesLab(t, true)
	lab.stop(staysInReviewNotes)
	resolved := staysInReviewNotesText("main and the story rewrote the first line")
	writeIn(t, lab.worktree, staysInReviewNotes, resolved)
	stop := waitingStop(execx.System{}, lab.worktree)
	lab.drain.hold("9.9.9")
	if a := lab.ask(closeout.Request{Message: "close out"}); !a.Held {
		t.Fatalf("the request was not held: %+v", a)
	}
	req, _ := lab.held()
	if req.Kind != closeout.KindResolve || req.Settled != stop {
		t.Errorf("the held request lost its stop %q: %+v", stop, req)
	}

	dir := t.TempDir()
	left := closeout.Job{ID: "S-1", Story: lab.story, Kind: closeout.KindResolve, By: "agent-" + lab.story, Settled: "another stop"}
	if !lab.pass.askAgain(lab.repo, dir, left, time.Now()) {
		t.Fatal("the interrupted job was not asked again")
	}
	if text := readText(t, closeout.File(dir, lab.story, closeout.RequestSuffix)); !strings.Contains(text, `"settled": "another stop"`) {
		t.Errorf("the request asked again lost its stop: %s", text)
	}
	r := newResolveJob(lab.pass, lab.story, lab.story+"-1", lab.worktree, "", true, nil)
	r.agentStop = left.Settled
	var out strings.Builder
	if !r.stageStop(context.Background(), &out, nil) || r.staged || len(lab.staged()) != 0 || !strings.Contains(out.String(), "so flai staged nothing") {
		t.Errorf("another stop was staged:\n%s", out.String())
	}

	lab.drain.lift()
	lab.continued(lab.end(), staysInReviewNotes, resolved)
}

// ADR-0428 §4: what holds back a path the agent settled: a marker as git
// writes it, or what flai cannot read as a file of the worktree's own. A
// binary file, a heading's underline, a deleted path, and a link, which is
// never followed, do not.
func TestCloseOutContinuesJudgesEachPath(t *testing.T) {
	t.Parallel()
	worktree, outside := t.TempDir(), t.TempDir()
	writeIn(t, outside, "secret", closeOutContinuesMark+" outside\n")
	long := strings.Repeat("x", 3*binaryProbe)
	files := map[string]string{
		"clean.txt":     "a\nb\n",
		"heading.md":    "Title\n" + strings.Repeat("=", 7) + "\n",
		"inline.txt":    "see " + closeOutContinuesMark + " HEAD\n",
		"binary":        "\x00\n" + closeOutContinuesMark + " HEAD\n",
		"long.txt":      long + closeOutContinuesMark + " HEAD\n",
		"ours.txt":      "a\n" + closeOutContinuesMark + " HEAD\nb\n",
		"base.txt":      strings.Repeat("|", 7) + " base\n",
		"theirs.txt":    "a\r\n" + strings.Repeat(">", 7) + " abc (x)\r\n",
		"after.txt":     long + "\n" + closeOutContinuesMark + " HEAD\n",
		"late-nul.txt":  long + "\x00\n" + closeOutContinuesMark + " HEAD\n",
		"folder/in.txt": "a\n",
		"file":          "a\n",
	}
	for path, text := range files {
		writeIn(t, worktree, path, text)
	}
	for name, to := range map[string]string{"link": filepath.Join(outside, "secret"), "away": outside} {
		if err := os.Symlink(to, filepath.Join(worktree, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := syscall.Mkfifo(filepath.Join(worktree, "pipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"ours.txt": "a conflict marker at line 2", "base.txt": "a conflict marker at line 1", "theirs.txt": "a conflict marker at line 2",
		"after.txt": "a conflict marker at line 2", "late-nul.txt": "a conflict marker at line 2",
		"folder": "flai cannot read it (it is not a regular file)", "pipe": "flai cannot read it (it is not a regular file)",
		"away/secret": "flai cannot read it (",
	}
	paths := []string{"gone.txt", "file/below", "link", "away/secret", "folder", "pipe"}
	for path := range files {
		paths = append(paths, path)
	}
	got, err := unsettledPaths(worktree, paths)
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range got {
		if w, ok := want[u.path]; !ok || !strings.HasPrefix(u.why, w) {
			t.Errorf("%s: %q, want %q", u.path, u.why, w)
		}
		delete(want, u.path)
	}
	if len(want) != 0 {
		t.Errorf("not held back: %v", want)
	}
	if _, err := unsettledPaths(filepath.Join(worktree, "none"), nil); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a worktree that is not there: %v", err)
	}
}
