package serve

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/preview"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// mainGit is resolveGit with a main branch that moves while a lane's state
// job runs: main is at head; the story's branch was last rebased over over,
// which the job's sync sets to head; and main brought in paths since over,
// which git lists only from over, so that a judgement from any other
// commit fails. main is an ancestor of the story's branch while it has not
// moved past over.
type mainGit struct {
	*resolveGit
	mu    sync.Mutex
	head  string
	over  string
	paths []string
}

func (g *mainGit) Run(dir, name string, args ...string) (string, error) {
	g.mu.Lock()
	head, over, paths := g.head, g.over, slices.Clone(g.paths)
	g.mu.Unlock()
	switch cmd := strings.Join(args, " "); {
	case name != "git":
	case cmd == "rev-parse --verify --quiet refs/heads/main^{commit}":
		return head, nil
	case cmd == "merge-base HEAD refs/heads/main":
		return over + "\n", nil
	case strings.HasPrefix(cmd, "merge-base --is-ancestor refs/heads/main "):
		if head != over {
			return "", fmt.Errorf("exit status 1")
		}
		return "", nil
	case cmd == "diff --no-renames --name-only "+over+" main":
		return strings.Join(paths, "\n"), nil
	case strings.HasPrefix(cmd, "diff --no-renames --name-only "):
		return "", fmt.Errorf("mainGit lists main's paths only from %s, not for %s", over, cmd)
	}
	return g.resolveGit.Run(dir, name, args...)
}

func (g *mainGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

// rebased sets the commit the story's branch was rebased over to main's head.
func (g *mainGit) rebased() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.over = g.head
}

// move moves main to head, bringing in paths since the branch's rebase.
func (g *mainGit) move(head string, paths ...string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.head, g.paths = head, paths
}

// laneStoryChange is the Go file the lab's story changes, in a package of
// its own that imports nothing of the project's.
const laneStoryChange = "flai/internal/a/a.go"

// newMainLab is a landing lab whose main branch mainGit moves, at main-0,
// and whose landing judges main's moves as flai serve does
// (preview.LaneMainMove). The story changes laneStoryChange, as its last
// passing flai verify recorded, over a merge base of its own that git cannot
// list main's paths from: the lane's job judges from the commit its rebase
// ran over. Its suites, integration and smoke, select the project's Go
// files. When during is given, the job's integration suite runs it once.
func newMainLab(t *testing.T) (*landLab, *mainGit, func(during func())) {
	t.Helper()
	lab := newLandLab(t)
	git := &mainGit{resolveGit: lab.git, head: "main-0", over: "main-0"}
	lab.pass.o.Git = git
	lab.pass.landing.mainMoved = preview.LaneMainMove
	manifest := "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n" +
		"tests:\n  - name: integration\n    command: [it, \"{files}\"]\n    paths: [\"flai/**/*.go\"]\n  - name: smoke\n    command: [smoke, \"{files}\"]\n    paths: [\"flai/**/*.go\"]\n"
	files := [][2]string{
		{"system-flow.yaml", manifest},
		{"flai/go.mod", "module github.com/bytepunx/system-flow/flai\n"},
		{laneStoryChange, "package a\n\nimport _ \"strings\"\n"},
		{"flai/internal/b/b.go", "package b\n\nimport _ \"strings\"\n"},
	}
	for _, root := range []string{lab.repo.MainRoot, lab.worktree} {
		for _, f := range files {
			if f[0] == "system-flow.yaml" && root == lab.repo.MainRoot {
				continue
			}
			p := filepath.Join(root, filepath.FromSlash(f[0]))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(f[1]), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := verify.SaveReport(lab.repo, verify.Report{Story: lab.story, Commit: "head-a", MergeBase: "old-base", Passed: true, RanAt: time.Now().UTC(),
		Paths: []string{laneStoryChange}, Steps: []verify.Step{
			{Name: "integration", Tier: true, State: verify.Passed},
			{Name: "smoke", Tier: true, State: verify.Passed},
		}}); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var hook func()
	pass := passing(lab.verifyLab)
	lab.fake.answer = func(argv []string, out io.Writer) int {
		switch strings.Join(argv, " ") {
		case syncArgv(lab.story):
			git.rebased()
		case suiteArgv(lab.story, "integration"):
			mu.Lock()
			h := hook
			hook = nil
			mu.Unlock()
			if h != nil {
				h()
			}
		}
		return pass(argv, out)
	}
	return lab, git, func(during func()) {
		mu.Lock()
		defer mu.Unlock()
		hook = during
	}
}

// ADR-0394 choice 6: a lane's state job records the commit of main its
// rebase ran over and goes on over a move of main since it that cannot
// affect the story, as the gate verify_behind_main judges it: a commit that
// changes only wip, a digest entry, an issue file, or a package the story
// neither changes nor imports. Nothing restarts, and the story lands over
// the move.
func TestALaneJobGoesOnOverMainsMovesThatCannotAffectTheStory(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name  string
		paths []string
	}{
		{name: "a wip-only commit", paths: []string{"wip/kanban/stories/S-0099-other.md", "wip/agents/S-0099.md"}},
		{name: "a digest entry", paths: []string{"design/digest/D-0001-a-fact.md"}},
		{name: "an issue file", paths: []string{"design/issues/I-0001-friction.md"}},
		{name: "a package the story neither changes nor imports", paths: []string{"flai/internal/b/b.go"}},
	} {
		paths := c.paths
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			lab, git, during := newMainLab(t)
			during(func() { git.move("main-1", paths...) })
			lab.inLaneWithJob("alex", nil)
			if n := len(lab.laneEntries(laneRestartedMethod)); n != 0 {
				t.Fatalf("main's move by %v restarted the job %d times:\n%s", paths, n, lab.logs.String())
			}
			if status, _ := lab.laneStatus(lab.story); status != workitem.Done || len(lab.landed()) != 1 {
				t.Fatalf("%s is %s after %d landings, want it landed over main's move:\n%s", lab.story, status, len(lab.landed()), lab.logs.String())
			}
			j, _ := lab.stateJob()
			wantSteps := []string{"rebase:passed", "suite integration:passed", "suite smoke:passed", "kluster deploy:skipped", "kluster checks:skipped"}
			if j.Base != "main-0" || j.Outcome != closeout.OutcomeStayedInState || !slices.Equal(outcomes(j), wantSteps) {
				t.Errorf("the job = %+v, steps %v; want it rebased over main-0 and passed: %v", j, outcomes(j), wantSteps)
			}
			if !strings.Contains(lab.logs.String(), "only by paths the gate passes over; the job goes on") {
				t.Errorf("main's move while the job ran was not judged:\n%s", lab.logs.String())
			}
		})
	}
}

// ADR-0394 choice 6: a lane's state job over whose run main changes a file
// of the story's change set ends at the step it was seen after, stopped, as
// main moved, naming the two heads and the path, its later steps skipped;
// nothing is sent back or landed, no thread opens, the approval is kept, and
// lane.restarted is journalled once, after the job's own end. The next look
// starts a new job for the same entry, rebased over main's new head, which
// passes and lands, with no second restart.
func TestALaneJobRestartsAtMainsNewHeadOverAMoveThatOverlapsTheStory(t *testing.T) {
	t.Parallel()
	lab, git, during := newMainLab(t)
	during(func() { git.move("main-1", "wip/kanban/stories/S-0099-other.md", laneStoryChange) })
	first := lab.inLaneWithJob("alex", nil)

	wantSteps := []string{"rebase:passed", "suite integration:passed", "suite smoke:skipped", "kluster deploy:skipped", "kluster checks:skipped"}
	moved := "main moved from main-0 to main-1 by paths that overlap " + lab.story + "'s change: " + laneStoryChange
	if first.Base != "main-0" || first.Verdict != closeout.VerdictStopped || first.StoppedAt != "suite integration" || first.Outcome != closeout.OutcomeMainMoved ||
		!slices.Equal(outcomes(first), wantSteps) || !strings.Contains(first.Reason, moved) || first.Thread != "" {
		t.Fatalf("the job = %+v, steps %v; want it stopped after its integration suite as %q, %v", first, outcomes(first), closeout.OutcomeMainMoved, wantSteps)
	}
	if smoke, _ := stepOf(first, "suite smoke"); !strings.Contains(smoke.Reason, "the job ended at suite integration, as "+moved) {
		t.Errorf("the smoke suite's reason %q; want it naming main's move", smoke.Reason)
	}
	states := lab.stateJournal()
	if len(states) != 2 || states[1].Verdict != closeout.VerdictStopped || !strings.Contains(states[1].Detail, closeout.OutcomeMainMoved) {
		t.Errorf("the state job's journal = %+v, want its start and its end, stopped as main moved", states)
	}
	got := lab.laneEntries(laneRestartedMethod)
	wantDetail := lab.story + " job " + first.ID + " step=suite integration: restarted in validating, approval kept: " + moved
	if len(got) != 1 || got[0].By != queueAuthor || got[0].Outcome != "done" || got[0].Action != closeOutAction || got[0].Detail != wantDetail {
		t.Fatalf("lane.restarted = %+v, want one: %q", got, wantDetail)
	}
	lab.mu.Lock()
	ended := slices.IndexFunc(lab.entries, func(e hostapi.Entry) bool { return e.Method == stateMethod && e.Verdict != "" })
	restart := slices.IndexFunc(lab.entries, func(e hostapi.Entry) bool { return e.Method == laneRestartedMethod })
	lab.mu.Unlock()
	if ended < 0 || restart < ended {
		t.Errorf("lane.restarted is entry %d of the journal, the job's end %d; want it after the end", restart, ended)
	}
	if status, _ := lab.laneStatus(lab.story); status != "validating" || len(lab.landed()) != 0 || !lab.approved(lab.story) {
		t.Fatalf("%s is %s after %d landings, approved %v; want it kept in the lane, approved", lab.story, status, len(lab.landed()), lab.approved(lab.story))
	}
	if n := lab.sentBackFromLane() + len(lab.laneEntries(laneSentBackMethod)) + len(lab.threadsOn()); n != 0 {
		t.Errorf("main's move sent back the story or opened threads: %d", n)
	}

	lab.lookOnce()
	again, _ := lab.stateJob()
	if again.Base != "main-1" || !again.Entry.Equal(first.Entry) || again.Outcome != closeout.OutcomeStayedInState {
		t.Fatalf("the job after the restart = %+v, want one for the same entry rebased over main-1 that passed", again)
	}
	if status, _ := lab.laneStatus(lab.story); status != workitem.Done || len(lab.landed()) != 1 {
		t.Fatalf("%s is %s after %d landings, want it landed at main's new head:\n%s", lab.story, status, len(lab.landed()), lab.logs.String())
	}
	if n := len(lab.laneEntries(laneRestartedMethod)); n != 1 {
		t.Errorf("lane.restarted was journalled %d times, want once", n)
	}
}
