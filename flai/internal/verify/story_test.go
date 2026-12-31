package verify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/issues"
	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// scriptGit answers the git commands it is given by their arguments and
// refuses every other, as git refuses a repository it is not run in.
type scriptGit struct {
	out map[string]string
	err map[string]error
	ran []string
}

func (g *scriptGit) Run(dir, name string, args ...string) (string, error) {
	return g.RunInput(dir, name, "", args...)
}

func (g *scriptGit) RunInput(_, name, _ string, args ...string) (string, error) {
	key := strings.Join(args, " ")
	g.ran = append(g.ran, name+" "+key)
	if err, ok := g.err[key]; ok {
		return g.out[key], err
	}
	if out, ok := g.out[key]; ok {
		return out, nil
	}
	return "", errors.New("fatal: not a git repository")
}

func (g *scriptGit) LookPath(name string) (string, error) { return name, nil }

// storyTiers are tiers like this repository's close-out runs: Go's tests
// and the markdown lint by path, the full Go tests and the template's by
// path but only all, and a smoke test for every story.
var storyTiers = []Tier{
	{Name: "go-test", Dir: "flai", Paths: []string{"flai/**/*.go"}, Command: []string{"go", "test", "{packages}"}},
	{Name: "markdown", Paths: []string{"**/*.md"}, Command: []string{"lint-md", "{files}"}},
	{Name: "integration", AllOnly: true, Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "./..."}},
	{Name: "template", AllOnly: true, Paths: []string{"template/**"}, Command: []string{"template-test.sh"}},
	{Name: "smoke", AllOnly: true, Command: []string{"smoke.sh"}},
}

// verifyFixture is a project whose S-004 is in progress with its narrative
// written, checked out at its root, which stands for the story's worktree:
// its branch changed one Go file, contains main, and has no rebase left.
type verifyFixture struct {
	root string
	git  *scriptGit
	proc *fakeProc
	opts StoryOptions
}

func newVerifyFixture(t *testing.T) *verifyFixture {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	git := &scriptGit{out: map[string]string{
		"rev-parse HEAD": "0123abc\n",
		"rev-parse --verify --quiet main^{commit}":     "fedcba9\n",
		"diff --name-only --diff-filter=d main...HEAD": "flai/internal/x/x.go",
		"status --porcelain --untracked-files=all":     "",
		"rev-parse --git-path rebase-merge":            ".git/rebase-merge",
		"rev-parse --git-path rebase-apply":            ".git/rebase-apply",
		"diff --no-renames --name-only HEAD...main":    "",
		"rev-list --abbrev-commit HEAD..main":          "",
	}}
	proc := &fakeProc{steps: map[string]step{
		"go":       {took: 2 * time.Second},
		"smoke.sh": {took: 500 * time.Millisecond},
	}, now: time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)}
	fsys := fstest.MapFS{"flai/go.mod": {}, "flai/internal/x/x.go": {}}
	return &verifyFixture{root: root, git: git, proc: proc, opts: StoryOptions{
		Story: "s-4", Project: repo, Worktree: root, Base: "main", Tiers: storyTiers, Git: git,
		RunOptions: RunOptions{FS: fsys, Proc: proc, Now: proc.clock},
	}}
}

// editNarrative rewrites the story's narrative in the fixture, failing the
// test when old is not in it.
func (f *verifyFixture) editNarrative(t *testing.T, old, new string) {
	t.Helper()
	rel := "wip/agents/S-004.md"
	p := filepath.Join(f.root, rel)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), old) {
		t.Fatalf("%s has no %q", rel, old)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// states are the report's steps as name:state.
func states(rep Report) []string {
	var out []string
	for _, s := range rep.Steps {
		out = append(out, s.Name+":"+string(s.State))
	}
	return out
}

func TestVerifyRunsEveryStepAndTheTiersTheBranchSelects(t *testing.T) {
	f := newVerifyFixture(t)
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:passed", "integration:passed", "smoke:passed"}
	if !rep.Passed || rep.StoppedAt != "" || !reflect.DeepEqual(states(rep), want) {
		t.Fatalf("report %+v, steps %v", rep, states(rep))
	}
	if rep.Story != "S-004" || rep.Commit != "0123abc" || rep.Base != "main" || !reflect.DeepEqual(rep.Paths, []string{"flai/internal/x/x.go"}) ||
		!rep.RanAt.Equal(time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC)) || rep.DurationMS != 4500 || rep.Duration != "4.5s" {
		t.Errorf("report %+v", rep)
	}
	if !reflect.DeepEqual(f.proc.ran, []string{"go test ./internal/x", "go test ./...", "smoke.sh"}) || f.proc.dirs[0] != filepath.Join(f.root, "flai") {
		t.Errorf("ran %q in %q", f.proc.ran, f.proc.dirs)
	}
	for i, env := range f.proc.envs {
		if !slices.Contains(env, "CLOSE_OUT_STORY=S-004") {
			t.Errorf("%s ran with %q, not the story", f.proc.ran[i], env)
		}
	}
	zero := 0
	if got := rep.Steps[4]; !reflect.DeepEqual(got, Step{Name: "go-test", Tier: true, State: Passed, DurationMS: 2000, Duration: "2s",
		Command: []string{"go", "test", "./internal/x"}, Dir: "flai", ExitCode: &zero}) {
		t.Errorf("go-test step %+v", got)
	}
	if rep.Steps[0].Tier || rep.Steps[0].Command != nil {
		t.Errorf("rebase step %+v", rep.Steps[0])
	}
}

// S-0249: a finding outside the story is a note, not a failure: the
// fixture's epic is behind its stories. Another story's branch that was
// never merged is left out, not noted (ADR-0299, I-0371).
func TestVerifyAnswersTheCheckFindingsOutsideTheStoryAsNotes(t *testing.T) {
	f := newVerifyFixture(t)
	refs := filepath.Join(f.root, ".git", "refs", "heads", "story")
	if err := os.MkdirAll(refs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(refs, "S-002"), []byte("0123456789abcdef0123456789abcdef01234567\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Passed || rep.Steps[3].State != Passed || len(rep.Steps[3].Findings) != 0 {
		t.Fatalf("the check failed on findings outside the story: %+v", rep)
	}
	rules := map[string]Note{}
	for _, n := range rep.Notes {
		rules[n.Rule] = n
	}
	if unaccepted, ok := rules["story.unaccepted"]; ok {
		t.Errorf("S-002's unmerged branch should be left out, got the note %+v", unaccepted)
	}
	if _, ok := rules["epic.lags-stories"]; !ok {
		t.Errorf("notes %+v lack the epic behind its stories", rep.Notes)
	}
}

// I-0344: a close-out stopped at its check, "flai check could not run:
// …T-3079-…md: no front matter", while another story's agent had a task file
// written as PLACEHOLDER. The check now runs to its verdict: the file is one
// item.unreadable outside the story, a note, and the close-out passes.
func TestVerifyPassesTheCheckWhileAnotherStorysTaskFileDoesNotParse(t *testing.T) {
	f := newVerifyFixture(t)
	const rel = "wip/kanban/tasks/T-009-another-storys-task.md"
	if err := os.WriteFile(filepath.Join(f.root, rel), []byte("PLACEHOLDER"), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Passed || rep.Steps[3].Name != "check" || rep.Steps[3].State != Passed || len(rep.Steps[3].Findings) != 0 {
		t.Fatalf("the close-out stopped on another story's task file that does not parse: %+v", rep)
	}
	var notes []Note
	for _, n := range rep.Notes {
		if n.Path == rel {
			notes = append(notes, n)
		}
	}
	if len(notes) != 1 || notes[0].Rule != "item.unreadable" || notes[0].Level != "error" || !strings.Contains(notes[0].Message, "does not parse: no front matter") {
		t.Errorf("notes on %s: %+v, want one item.unreadable", rel, notes)
	}
}

// I-0561, ADR-0424: the story uses, on its own item and its task's, a field
// only its branch's flai knows, and the flai that verifies does not. The
// check step passes; a field the branch does not name either fails it.
func TestVerifyPassesTheCheckOnAFieldTheStorysBranchAdds(t *testing.T) {
	const fields = ":flai/internal/workitem/front-matter-fields.txt"
	verify := func(branch string) Report {
		f := newVerifyFixture(t)
		put := func(rel, old, new string) {
			p := filepath.Join(f.root, rel)
			data, err := os.ReadFile(p)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(strings.Replace(string(data), old, new, 1)), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		put("system-flow.yaml", "  wip: wip\n", "  wip: wip\nprojects:\n  - name: flai\n    path: flai\n    kind: go\n")
		if err := os.MkdirAll(filepath.Join(f.root, "flai"), 0o755); err != nil {
			t.Fatal(err)
		}
		for _, item := range []string{"stories/S-004-four.md", "tasks/T-003-t3.md"} {
			put("wip/kanban/"+item, "tags: []\n", "tags: []\ncolour: blue\n")
		}
		f.git.out["show HEAD"+fields] = "item: id title"
		f.git.out["for-each-ref --format=%(refname) refs/heads/story/S-004"] = "refs/heads/story/S-004"
		f.git.out["show refs/heads/story/S-004"+fields] = branch
		rep, err := Verify(context.Background(), f.opts)
		if err != nil {
			t.Fatal(err)
		}
		return rep
	}
	if rep := verify("item: colour id title"); !rep.Passed || rep.Steps[3].Name != "check" || rep.Steps[3].State != Passed {
		t.Errorf("the check failed on a field the story's branch adds: %+v", rep)
	}
	rep := verify("item: id title")
	if rep.Passed || rep.Steps[3].State != Failed || len(rep.Steps[3].Findings) == 0 || rep.Steps[3].Findings[0].Name != "item.unknown-field" {
		t.Errorf("the check passed a field no flai knows: %+v", rep)
	}
}

func TestVerifyStopsAtTheFirstStepThatFails(t *testing.T) {
	notReachedAfter := func(i int) []string {
		all := []string{"rebase", "sync", "narrative", "check", "go-test", "integration", "smoke"}
		var out []string
		for j, n := range all {
			switch {
			case j < i:
				out = append(out, n+":passed")
			case j == i:
				out = append(out, n+":failed")
			default:
				out = append(out, n+":not-reached")
			}
		}
		return out
	}
	for _, tc := range []struct {
		name    string
		setup   func(t *testing.T, f *verifyFixture)
		stopped int
		want    Finding
	}{
		{name: "a rebase left unfinished", stopped: 0, setup: func(t *testing.T, f *verifyFixture) {
			dir := t.TempDir()
			f.git.out["rev-parse --git-path rebase-merge"] = dir
		}, want: Finding{Name: "rebase", Message: "a rebase is in progress; resolve each conflicting path, git add it, and finish it with flai stream sync S-004, which continues it, or undo it with git rebase --abort, then verify again"}},
		{name: "a branch behind main", stopped: 1, setup: func(_ *testing.T, f *verifyFixture) {
			f.git.out["diff --no-renames --name-only HEAD...main"] = "flai/go.mod\nwip/kanban/board.md"
			f.git.out["rev-list --abbrev-commit HEAD..main"] = "c3c3c3c\nb2b2b2b\na1a1a1a"
		}, want: Finding{Name: "sync", Message: "the branch does not contain main, 3 commits behind it, which change paths outside " + flaiFoldersText + ": flai/go.mod; run flai stream sync S-004, resolve what it reports, and verify again"}},
		{name: "a main branch git cannot read", stopped: 1, setup: func(_ *testing.T, f *verifyFixture) {
			delete(f.git.out, "diff --no-renames --name-only HEAD...main")
		}, want: Finding{Name: "sync", Message: "cannot tell whether the branch contains main: list what main changed since the checkout left it: fatal: not a git repository; check that main is a branch of the repository"}},
		{name: "an empty Next steps", stopped: 2, setup: func(t *testing.T, f *verifyFixture) {
			f.editNarrative(t, "## Next steps\n1. n\n", "## Next steps\n1.\n\n")
		}, want: Finding{Name: "narrative", Path: "wip/agents/S-004.md", Line: 17, Message: "## Next steps is empty; write it, then verify again"}},
		{name: "no narrative", stopped: 2, setup: func(t *testing.T, f *verifyFixture) {
			if err := os.Remove(filepath.Join(f.root, "wip/agents/S-004.md")); err != nil {
				t.Fatal(err)
			}
		}, want: Finding{Name: "narrative", Path: "wip/agents/S-004.md"}},
		{name: "a check warning on the story's own narrative", stopped: 3, setup: func(t *testing.T, f *verifyFixture) {
			f.editNarrative(t, "\n## Open questions\n", "\n")
		}, want: Finding{Name: "narrative.section", Path: "wip/agents/S-004.md", Line: 1, Message: `warning: missing "## Open questions" section`}},
		{name: "a failing tier", stopped: 4, setup: func(_ *testing.T, f *verifyFixture) {
			f.proc.steps["go"] = step{stdout: "--- FAIL: TestX\n", exit: 1}
		}, want: Finding{Name: "go-test", Message: "--- FAIL: TestX\nexit status 1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			tc.setup(t, f)
			rep, err := Verify(context.Background(), f.opts)
			if err != nil {
				t.Fatal(err)
			}
			want := notReachedAfter(tc.stopped)
			if rep.Passed || rep.StoppedAt != strings.Split(want[tc.stopped], ":")[0] || !reflect.DeepEqual(states(rep), want) {
				t.Fatalf("stopped at %q, steps %v, want %v", rep.StoppedAt, states(rep), want)
			}
			got := rep.Steps[tc.stopped].Findings
			if len(got) != 1 {
				t.Fatalf("findings %+v", got)
			}
			if tc.want.Message == "" {
				// the message carries the system's own words for a missing file
				if got[0].Name != tc.want.Name || got[0].Path != tc.want.Path || !strings.Contains(got[0].Message, "no narrative for S-004") {
					t.Errorf("finding %+v", got[0])
				}
			} else if !reflect.DeepEqual(got[0], tc.want) {
				t.Errorf("finding\n%+v\nwant\n%+v", got[0], tc.want)
			}
			if tc.stopped < 4 && len(f.proc.ran) != 0 {
				t.Errorf("tiers ran after %s failed: %q", rep.StoppedAt, f.proc.ran)
			}
			for _, s := range rep.Steps[tc.stopped+1:] {
				if s.DurationMS != 0 || s.Findings != nil {
					t.Errorf("a step not reached has a result: %+v", s)
				}
			}
			if s := rep.Steps[len(rep.Steps)-1]; !s.Tier || !reflect.DeepEqual(s.Command, []string{"smoke.sh"}) {
				t.Errorf("a tier not reached does not say what it would run: %+v", s)
			}
		})
	}
}

// S-0342: a tier that another selected tier covers is skipped, naming it,
// whether the steps before the tiers pass or one of them fails, and the
// stored report keeps what covers it.
func TestVerifySkipsATierThatASelectedTierCovers(t *testing.T) {
	covering := slices.Clone(storyTiers)
	covering[2].Covers = []string{"go-test"}
	skipped := Step{Name: "go-test", Tier: true, State: Skipped, Command: []string{"go", "test", "./internal/x"}, Dir: "flai", CoveredBy: "integration"}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, f *verifyFixture)
		want  []string
		ran   []string
	}{
		{name: "every step passes", setup: func(*testing.T, *verifyFixture) {},
			want: []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:skipped", "integration:passed", "smoke:passed"},
			ran:  []string{"go test ./...", "smoke.sh"}},
		{name: "the check fails", setup: func(t *testing.T, f *verifyFixture) {
			f.editNarrative(t, "\n## Open questions\n", "\n")
		}, want: []string{"rebase:passed", "sync:passed", "narrative:passed", "check:failed", "go-test:skipped", "integration:not-reached", "smoke:not-reached"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			f.opts.Tiers = covering
			tc.setup(t, f)
			rep, err := Verify(context.Background(), f.opts)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(states(rep), tc.want) || rep.Passed != (tc.ran != nil) {
				t.Fatalf("passed %v, steps %v, want %v", rep.Passed, states(rep), tc.want)
			}
			if !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Errorf("ran %q, want %q", f.proc.ran, tc.ran)
			}
			if got := rep.Steps[4]; !reflect.DeepEqual(got, skipped) {
				t.Errorf("go-test step\n%+v\nwant\n%+v", got, skipped)
			}
			if rep.Steps[5].CoveredBy != "" {
				t.Errorf("integration step %+v names a tier that covers it", rep.Steps[5])
			}
			if last, ok, err := LastReport(f.opts.Project, "S-004"); err != nil || !ok || !reflect.DeepEqual(last.Steps[4], skipped) {
				t.Errorf("stored go-test step %+v, %v, %v", last.Steps, ok, err)
			}
		})
	}
}

// flaiFoldersText names a fixture's flai folders as the sync step's messages
// and the reuse's note name them.
const flaiFoldersText = "flai's folders (wip/, design/digest/, design/analysis/, design/issues/)"

// ADR-0135, ADR-0342: the sync step passes over commits of main that change
// only paths under flai's folders the branch does not change, and names them
// in its note.
func TestVerifySyncPassesOverCommitsThatChangeOnlyWipPathsTheBranchDoesNotChange(t *testing.T) {
	var twelve []string
	for i := range 12 {
		twelve = append(twelve, fmt.Sprintf("c%06d", i))
	}
	for _, tc := range []struct {
		name, diff, commits, status string
		passed                      bool
		message                     string
	}{
		{name: "one replan", diff: "wip/kanban/stories/S-009-nine.md", commits: "a1a1a1a", passed: true,
			message: "passed over 1 commit of main that changes only paths under " + flaiFoldersText + " the branch does not change: a1a1a1a"},
		{name: "twelve commits, a rename, a deletion", diff: "wip/archive/kanban/stories/S-009-nine.md\nwip/kanban/board.md\nwip/kanban/stories/S-009-nine.md",
			commits: strings.Join(twelve, "\n"), passed: true,
			message: "passed over 12 commits of main that change only paths under " + flaiFoldersText + " the branch does not change: " + strings.Join(twelve[:10], ", ") + " and 2 more"},
		{name: "commits whose changes undo each other", commits: "b2b2b2b\na1a1a1a", passed: true,
			message: "passed over 2 commits of main that change only paths under " + flaiFoldersText + " the branch does not change: b2b2b2b, a1a1a1a"},
		{name: "an acceptance", diff: "flai/a.go\nflai/b.go\nflai/c.go\nflai/d.go\nwip/kanban/board.md", commits: "a1a1a1a",
			message: "the branch does not contain main, 1 commit behind it, which changes paths outside " + flaiFoldersText + ": flai/a.go, flai/b.go, flai/c.go and 1 more; run flai stream sync S-004, resolve what it reports, and verify again"},
		{name: "a path with the folder's name but outside it", diff: "wipe.md", commits: "a1a1a1a",
			message: "the branch does not contain main, 1 commit behind it, which changes paths outside " + flaiFoldersText + ": wipe.md; run flai stream sync S-004, resolve what it reports, and verify again"},
		{name: "a wip path the branch has not committed", diff: "wip/kanban/board.md\nwip/agents/S-004.md", commits: "a1a1a1a", status: "M wip/agents/S-004.md",
			message: "the branch does not contain main, 1 commit behind it, which changes paths under " + flaiFoldersText + " the branch changes too: wip/agents/S-004.md; run flai stream sync S-004, resolve what it reports, and verify again"},
		// I-0444: the curator's digest entries, the analyzer's report, and
		// an issue are flai's writes as wip/ is
		{name: "a digest entry, an analysis report, and an issue", commits: "b2b2b2b\na1a1a1a", passed: true,
			diff:    "design/analysis/2026-12-07-all.md\ndesign/digest/D-0001-a.md\ndesign/issues/I-0001-a.md\ndesign/issues/summary.md\nwip/kanban/board.md",
			message: "passed over 2 commits of main that change only paths under " + flaiFoldersText + " the branch does not change: b2b2b2b, a1a1a1a"},
		{name: "an issue path the branch changes too", diff: "design/digest/D-0001-a.md\ndesign/issues/summary.md", commits: "a1a1a1a", status: "M design/issues/summary.md",
			message: "the branch does not contain main, 1 commit behind it, which changes paths under " + flaiFoldersText + " the branch changes too: design/issues/summary.md; run flai stream sync S-004, resolve what it reports, and verify again"},
		{name: "a design path outside flai's folders", diff: "design/digest/D-0001-a.md\ndesign/digestion.md\ndesign/system/a.md", commits: "a1a1a1a",
			message: "the branch does not contain main, 1 commit behind it, which changes paths outside " + flaiFoldersText + ": design/digestion.md, design/system/a.md; run flai stream sync S-004, resolve what it reports, and verify again"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			f.git.out["diff --no-renames --name-only HEAD...main"] = tc.diff
			f.git.out["rev-list --abbrev-commit HEAD..main"] = tc.commits
			f.git.out["status --porcelain --untracked-files=all"] = tc.status
			rep, err := Verify(context.Background(), f.opts)
			if err != nil {
				t.Fatal(err)
			}
			sync := rep.Steps[1]
			if rep.Passed != tc.passed || sync.Name != StepSync {
				t.Fatalf("passed %v, steps %v", rep.Passed, states(rep))
			}
			if tc.passed {
				if sync.State != Passed || sync.Note != tc.message || len(sync.Findings) != 0 {
					t.Errorf("sync step %+v; want the note %q", sync, tc.message)
				}
				for _, n := range rep.Notes {
					if n.Message == tc.message {
						t.Errorf("the step's note is a check note too: %+v", n)
					}
				}
				return
			}
			if sync.State != Failed || sync.Note != "" || len(sync.Findings) != 1 || sync.Findings[0].Message != tc.message {
				t.Errorf("sync step %+v\nwant the finding %q", sync, tc.message)
			}
		})
	}
}

func TestSyncOnlyRunsOnlyTheRebaseAndSyncStepsAndStoresNoReport(t *testing.T) {
	f := newVerifyFixture(t)
	f.git.out["diff --no-renames --name-only HEAD...main"] = "wip/kanban/board.md"
	f.git.out["rev-list --abbrev-commit HEAD..main"] = "a1a1a1a"
	rep, err := SyncOnly(f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Passed || rep.Story != "S-004" || rep.Commit != "0123abc" || !reflect.DeepEqual(states(rep), []string{"rebase:passed", "sync:passed"}) ||
		!strings.Contains(rep.Steps[1].Note, "a1a1a1a") {
		t.Errorf("report %+v", rep)
	}
	if len(f.proc.ran) != 0 {
		t.Errorf("tiers ran: %q", f.proc.ran)
	}
	if _, ok, err := LastReport(f.opts.Project, "S-004"); ok || err != nil {
		t.Errorf("SyncOnly stored a report: %v, %v", ok, err)
	}

	f.git.out["rev-parse --git-path rebase-merge"] = t.TempDir()
	rep, err = SyncOnly(f.opts)
	if err != nil || rep.Passed || rep.StoppedAt != StepRebase || !reflect.DeepEqual(states(rep), []string{"rebase:failed", "sync:not-reached"}) {
		t.Errorf("report %+v, %v", rep, err)
	}
	if _, err := SyncOnly(StoryOptions{Story: "S-004"}); err == nil {
		t.Error("SyncOnly without a project answered no error")
	}
}

// I-0119: a close-out verified the branch, and while it ran flai committed
// wip/ on main; the last check, that the branch contains main, failed though
// nothing the run verified had changed. This runs the close-out's last
// check, SyncOnly, on a real repository with the story's worktree.
func TestSyncOnlyPassesOverWipCommitsOnMainDuringACloseOut(t *testing.T) {
	root := realRepo(t)
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".gitignore", ".flai-cache/\n")
	writeFile(t, root, "flai/x.go", "package x\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	worktree := repo.WorktreePath("S-004")
	runGit(t, root, "worktree", "add", "-q", "-b", "story/S-004", worktree)
	writeFile(t, worktree, "flai/x.go", "package x // S-004\n")
	runGit(t, worktree, "commit", "-q", "-am", "S-004's change")
	opts := StoryOptions{Story: "S-004", Project: repo, Base: "main", Git: execx.System{}}
	sync := func(t *testing.T) Step {
		t.Helper()
		rep, err := SyncOnly(opts)
		if err != nil {
			t.Fatal(err)
		}
		return rep.Steps[1]
	}
	if s := sync(t); s.State != Passed || s.Note != "" {
		t.Fatalf("the branch contains main, yet sync %+v", s)
	}

	// flai replans on main while the close-out runs
	writeFile(t, root, "wip/kanban/board.md", "replanned\n")
	runGit(t, root, "commit", "-q", "-am", "chore: replan forecasts")
	replan := runGit(t, root, "rev-parse", "--short", "HEAD")
	if s := sync(t); s.State != Passed || !strings.Contains(s.Note, "passed over 1 commit of main") || !strings.HasSuffix(s.Note, ": "+replan) {
		t.Errorf("after a replan on main, sync %+v; want it passed with a note naming %s", s, replan)
	}

	// the story's own narrative changed in its worktree and on main
	writeFile(t, worktree, "wip/agents/S-004.md", "the story's\n")
	writeFile(t, root, "wip/agents/S-004.md", "main's\n")
	runGit(t, root, "commit", "-q", "-am", "chore: narrative")
	if s := sync(t); s.State != Failed || !strings.Contains(s.Findings[0].Message, "the branch changes too: wip/agents/S-004.md") {
		t.Errorf("after main changed a wip path the branch changes, sync %+v", s)
	}
	runGit(t, worktree, "checkout", "-q", "--", "wip/agents/S-004.md")
	if s := sync(t); s.State != Passed || !strings.Contains(s.Note, "2 commits") {
		t.Errorf("once the branch no longer changes it, sync %+v", s)
	}

	// another story is accepted on main
	writeFile(t, root, "flai/y.go", "package x\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "merge: S-0005")
	if s := sync(t); s.State != Failed || !strings.Contains(s.Findings[0].Message, "outside "+flaiFoldersText+": flai/y.go; run flai stream sync S-004") {
		t.Errorf("after an acceptance on main, sync %+v", s)
	}
	if _, ok, err := LastReport(repo, "S-004"); ok || err != nil {
		t.Errorf("SyncOnly stored a report: %v, %v", ok, err)
	}
}

func TestVerifyCapsTheFailingStepsFindings(t *testing.T) {
	f := newVerifyFixture(t)
	f.editNarrative(t, "## Current state\ns\n\n## Next steps\n1. n\n", "## Current state\n\n## Next steps\n-\n")
	f.opts.Max = 1
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if s := rep.Steps[2]; len(s.Findings) != 1 || s.Omitted != 1 || !strings.Contains(s.Findings[0].Message, "Current state") {
		t.Errorf("narrative step %+v", s)
	}
}

func TestVerifyRefusesWhatIsNotAStoryWithAWorktree(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		change     func(f *verifyFixture)
	}{
		{"no such story", "S-0099", func(f *verifyFixture) { f.opts.Story = "S-0099" }},
		{"a task", "it is a task", func(f *verifyFixture) { f.opts.Story = "T-003" }},
		{"no worktree", "flai stream open S-004", func(f *verifyFixture) { f.opts.Worktree = filepath.Join(f.root, "nowhere") }},
		{"a worktree git cannot read", "read the commit", func(f *verifyFixture) { delete(f.git.out, "rev-parse HEAD") }},
		{"no project", "no project", func(f *verifyFixture) { f.opts.Project = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			tc.change(f)
			if _, err := Verify(context.Background(), f.opts); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error %v, want one naming %q", err, tc.want)
			}
			if f.opts.Project == nil {
				return
			}
			if _, ok, err := LastReport(f.opts.Project, "S-004"); ok || err != nil {
				t.Errorf("a refused run stored a report: %v, %v", ok, err)
			}
		})
	}
}

func TestVerifyStoresTheLastReportForTheStory(t *testing.T) {
	f := newVerifyFixture(t)
	if _, ok, err := LastReport(f.opts.Project, "S-004"); ok || err != nil {
		t.Fatalf("a story never verified has a report: %v, %v", ok, err)
	}
	f.proc.steps["go"] = step{stdout: "boom\n", exit: 2}
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(f.root, ".flai-cache", "verify", "S-004.json"); ReportPath(f.opts.Project, "S-004") != want {
		t.Errorf("report path %s, want %s", ReportPath(f.opts.Project, "S-004"), want)
	}
	last, ok, err := LastReport(f.opts.Project, "s-4")
	if err != nil || !ok || !reflect.DeepEqual(last, rep) {
		t.Errorf("last report %+v, %v, %v\nwant %+v", last, ok, err, rep)
	}
	if err := os.WriteFile(ReportPath(f.opts.Project, "S-004"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LastReport(f.opts.Project, "S-004"); err == nil || !strings.Contains(err.Error(), "delete it and verify again") {
		t.Errorf("a report that does not read: %v", err)
	}
}

// S-0341: a run at the same head, base, and tiers as the last one runs the
// steps before the tiers and then only from the tier that failed, and a run
// after that names the run that ran each tier it reuses.
func TestVerifyResumesAtTheTierTheLastRunFailed(t *testing.T) {
	f := newVerifyFixture(t)
	f.proc.steps["smoke.sh"] = step{stdout: "network down\n", exit: 1, took: time.Second}
	first, err := Verify(context.Background(), f.opts)
	if err != nil || first.StoppedAt != "smoke" || first.BaseCommit != "fedcba9" || first.Fingerprint == "" {
		t.Fatalf("first run %+v, %v", first, err)
	}
	if n, _ := first.Reused(); n != 0 {
		t.Errorf("a first run reused %d tiers", n)
	}
	f.proc.steps["smoke.sh"] = step{took: time.Second}
	f.proc.ran, f.proc.now = nil, f.proc.now.Add(time.Minute)
	second, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:reused", "integration:reused", "smoke:passed"}
	if !second.Passed || !reflect.DeepEqual(states(second), want) || !reflect.DeepEqual(f.proc.ran, []string{"smoke.sh"}) {
		t.Fatalf("second run steps %v, ran %q", states(second), f.proc.ran)
	}
	zero := 0
	if got := second.Steps[4]; !reflect.DeepEqual(got, Step{Name: "go-test", Tier: true, State: Reused, DurationMS: 2000, Duration: "2s",
		Command: []string{"go", "test", "./internal/x"}, Dir: "flai", ExitCode: &zero, ReusedFrom: &first.RanAt}) {
		t.Errorf("reused step %+v", got)
	}
	if n, from := second.Reused(); n != 2 || !from.Equal(first.RanAt) {
		t.Errorf("reused %d from %v, want 2 from %v", n, from, first.RanAt)
	}
	if last, _, err := LastReport(f.opts.Project, "S-004"); err != nil || !reflect.DeepEqual(last, second) {
		t.Errorf("the stored report is not the whole run: %+v, %v", last, err)
	}
	// something uncommitted, so that the record does not answer the
	// second run's verdict and the run reuses its tiers (ADR-0229)
	f.git.out["status --porcelain --untracked-files=all"] = " M flai/internal/x/x.go"
	f.proc.ran = nil
	third, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	want = []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:reused", "integration:reused", "smoke:reused"}
	if !third.Passed || !reflect.DeepEqual(states(third), want) || len(f.proc.ran) != 0 {
		t.Fatalf("third run steps %v, ran %q", states(third), f.proc.ran)
	}
	for _, s := range third.Steps[4:] {
		wantFrom := first.RanAt
		if s.Name == "smoke" {
			wantFrom = second.RanAt
		}
		if s.ReusedFrom == nil || !s.ReusedFrom.Equal(wantFrom) {
			t.Errorf("%s reused from %v, want the run that ran it at %v", s.Name, s.ReusedFrom, wantFrom)
		}
	}
}

// S-0341, S-0342: a tier another selected tier covers does not stop a resumed
// run from reusing the tiers after it, and stays skipped rather than reused.
func TestVerifyResumesPastATierASelectedTierCovers(t *testing.T) {
	f := newVerifyFixture(t)
	f.opts.Tiers = slices.Clone(storyTiers)
	f.opts.Tiers[2].Covers = []string{"go-test"}
	f.proc.steps["smoke.sh"] = step{exit: 1}
	if first, err := Verify(context.Background(), f.opts); err != nil || first.StoppedAt != "smoke" {
		t.Fatalf("first run %+v, %v", first, err)
	}
	f.proc.steps["smoke.sh"] = step{}
	f.proc.ran = nil
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:skipped", "integration:reused", "smoke:passed"}
	if !rep.Passed || !reflect.DeepEqual(states(rep), want) || !reflect.DeepEqual(f.proc.ran, []string{"smoke.sh"}) {
		t.Fatalf("steps %v, ran %q", states(rep), f.proc.ran)
	}
	if s := rep.Steps[4]; s.CoveredBy != "integration" || s.ReusedFrom != nil {
		t.Errorf("go-test step %+v", s)
	}
	if n, _ := rep.Reused(); n != 1 {
		t.Errorf("reused %d tiers, want 1", n)
	}
}

// queueTiers are storyTiers with integration and smoke marked queue, as this
// repository marks them (ADR-0174).
func queueTiers() []Tier {
	tiers := slices.Clone(storyTiers)
	tiers[2].Queue, tiers[4].Queue = true, true
	return tiers
}

// ADR-0174: with LeaveToQueue, the selected tiers marked queue are not run
// but reported queued after the rest, whether the steps before the tiers
// pass or one fails, and the run passes without them; without it they run.
func TestVerifyLeavesTheQueueTiersToTheMergeQueue(t *testing.T) {
	queued := func(name string, argv ...string) Step {
		s := Step{Name: name, Tier: true, State: Queued, Command: argv}
		if name == "integration" {
			s.Dir = "flai"
		}
		return s
	}
	for _, tc := range []struct {
		name  string
		leave bool
		setup func(t *testing.T, f *verifyFixture)
		want  []string
		ran   []string
	}{
		{name: "left to the queue", leave: true, setup: func(*testing.T, *verifyFixture) {},
			want: []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:passed", "integration:queued", "smoke:queued"},
			ran:  []string{"go test ./internal/x"}},
		{name: "left to the queue after the check fails", leave: true, setup: func(t *testing.T, f *verifyFixture) {
			f.editNarrative(t, "\n## Open questions\n", "\n")
		}, want: []string{"rebase:passed", "sync:passed", "narrative:passed", "check:failed", "go-test:not-reached", "integration:queued", "smoke:queued"}},
		{name: "run without LeaveToQueue", setup: func(*testing.T, *verifyFixture) {},
			want: []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:passed", "integration:passed", "smoke:passed"},
			ran:  []string{"go test ./internal/x", "go test ./...", "smoke.sh"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			f.opts.Tiers, f.opts.LeaveToQueue = queueTiers(), tc.leave
			tc.setup(t, f)
			rep, err := Verify(context.Background(), f.opts)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(states(rep), tc.want) || rep.Passed != (tc.ran != nil) {
				t.Fatalf("passed %v, steps %v, want %v", rep.Passed, states(rep), tc.want)
			}
			if !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Errorf("ran %q, want %q", f.proc.ran, tc.ran)
			}
			if !tc.leave {
				return
			}
			want := []Step{queued("integration", "go", "test", "./..."), queued("smoke", "smoke.sh")}
			if !reflect.DeepEqual(rep.Steps[5:], want) {
				t.Errorf("queued steps\n%+v\nwant\n%+v", rep.Steps[5:], want)
			}
			if n, _ := rep.Reused(); n != 0 {
				t.Errorf("a first run reused %d tiers", n)
			}
		})
	}
}

// ADR-0174: a tier that a queue tier covers is not skipped for it while the
// queue tier is left out, since the covering tier does not run.
func TestVerifyRunsATierWhoseCoverIsLeftToTheMergeQueue(t *testing.T) {
	f := newVerifyFixture(t)
	f.opts.Tiers, f.opts.LeaveToQueue = queueTiers(), true
	f.opts.Tiers[2].Covers = []string{"go-test"}
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:passed", "integration:queued", "smoke:queued"}
	if !rep.Passed || !reflect.DeepEqual(states(rep), want) || !reflect.DeepEqual(f.proc.ran, []string{"go test ./internal/x"}) {
		t.Fatalf("steps %v, ran %q", states(rep), f.proc.ran)
	}
	if s := rep.Steps[4]; s.CoveredBy != "" {
		t.Errorf("go-test step %+v names a tier that covers it", s)
	}
}

// ADR-0174, I-0203: a run reuses the tiers the last run passed whether
// either left the queue tiers to the merge queue or ran them, since leaving
// them does not change the fingerprint, and runs what the last left queued:
// after a close-out that left them, flai verify --all runs only them.
func TestVerifyReusesAcrossLeavingToTheQueue(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after bool
		covers        bool
		want          []string
		ran           []string
	}{
		{name: "left, then left again", before: true, after: true,
			want: []string{"go-test:reused", "integration:queued", "smoke:queued"}},
		{name: "left, then run", before: true, after: false,
			want: []string{"go-test:reused", "integration:passed", "smoke:passed"}, ran: []string{"go test ./...", "smoke.sh"}},
		{name: "run, then left", before: false, after: true,
			want: []string{"go-test:reused", "integration:queued", "smoke:queued"}},
		// go-test was skipped for the queue tier that covers it, which a run
		// that leaves the queue tiers does not run, so go-test runs
		{name: "run with a queue tier covering, then left", before: false, after: true, covers: true,
			want: []string{"go-test:passed", "integration:queued", "smoke:queued"}, ran: []string{"go test ./internal/x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			f.opts.Tiers, f.opts.LeaveToQueue = queueTiers(), tc.before
			if tc.covers {
				f.opts.Tiers[2].Covers = []string{"go-test"}
			}
			first, err := Verify(context.Background(), f.opts)
			if err != nil || !first.Passed {
				t.Fatalf("first run %+v, %v", first, err)
			}
			f.opts.LeaveToQueue = tc.after
			// something uncommitted, so that the record does not answer the
			// first run's verdict and the run reuses its tiers (ADR-0229)
			f.git.out["status --porcelain --untracked-files=all"] = " M flai/internal/x/x.go"
			f.proc.ran, f.proc.now = nil, f.proc.now.Add(time.Minute)
			rep, err := Verify(context.Background(), f.opts)
			if err != nil || !rep.Passed {
				t.Fatalf("report %+v, %v", rep, err)
			}
			if rep.Fingerprint != first.Fingerprint {
				t.Errorf("the fingerprint changed with LeaveToQueue: %s, then %s", first.Fingerprint, rep.Fingerprint)
			}
			if got := tierStates(rep); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("tiers %v, want %v", got, tc.want)
			}
			if !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Errorf("ran %q, want %q", f.proc.ran, tc.ran)
			}
			if s := rep.Steps[4]; s.State == Reused && (s.ReusedFrom == nil || !s.ReusedFrom.Equal(first.RanAt)) {
				t.Errorf("go-test reused from %v, want the first run's %v", s.ReusedFrom, first.RanAt)
			}
		})
	}
}

// ADR-0174, I-0203: a change to a tier's command after a run that left the
// queue tiers to the merge queue changes the fingerprint, whether the tier
// ran or was left, so the next run reuses nothing.
func TestVerifyReusesNothingAcrossLeavingToTheQueueWhenATiersCommandChanges(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(tiers []Tier)
		ran    []string
	}{
		{"a tier that ran", func(tiers []Tier) { tiers[0].Command = []string{"go", "test", "-race", "{packages}"} },
			[]string{"go test -race ./internal/x", "go test ./...", "smoke.sh"}},
		{"a tier left to the queue", func(tiers []Tier) { tiers[4].Command = []string{"smoke.sh", "--full"} },
			[]string{"go test ./internal/x", "go test ./...", "smoke.sh --full"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			f.opts.Tiers, f.opts.LeaveToQueue = queueTiers(), true
			first, err := Verify(context.Background(), f.opts)
			if err != nil || !first.Passed {
				t.Fatalf("first run %+v, %v", first, err)
			}
			tc.change(f.opts.Tiers)
			f.opts.LeaveToQueue = false
			f.proc.ran = nil
			rep, err := Verify(context.Background(), f.opts)
			if err != nil || !rep.Passed {
				t.Fatalf("report %+v, %v", rep, err)
			}
			if rep.Fingerprint == first.Fingerprint {
				t.Errorf("the fingerprint %s did not change with the command", rep.Fingerprint)
			}
			if n, _ := rep.Reused(); n != 0 || !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Errorf("reused %d, ran %q, want %q", n, f.proc.ran, tc.ran)
			}
		})
	}
}

// I-0203: QueueTiersNotRun says why a story's queue tiers cannot be taken as
// run at its head, and names those its last report at head did not run.
func TestQueueTiersNotRun(t *testing.T) {
	tier := func(name string, state State) Step { return Step{Name: name, Tier: true, State: state} }
	report := func(commit string, passed bool, steps ...Step) Report {
		rep := Report{Commit: commit, Passed: passed, Steps: append([]Step{{Name: StepCheck, State: Passed}}, steps...)}
		if !passed {
			rep.StoppedAt = "go-test"
		}
		return rep
	}
	const head = "0123abcdef0123abcdef"
	for _, tc := range []struct {
		name  string
		rep   Report
		ok    bool
		names []string
		why   string
	}{
		{"no report", Report{}, false, nil, "no flai verify has run on it"},
		{"at another commit", report("4567def0123", true, tier("go-test", Passed), tier("integration", Passed)), true,
			nil, "its last flai verify ran at 4567def, not at its head 0123abc"},
		{"failed at head", report(head, false, tier("go-test", Failed), tier("integration", Queued), tier("smoke", Queued)), true,
			[]string{"integration", "smoke"}, "its last flai verify stopped at go-test"},
		{"left to the queue at head", report(head, true, tier("go-test", Passed), tier("integration", Queued), tier("smoke", Queued)), true,
			[]string{"integration", "smoke"}, "its last flai verify did not run tiers integration and smoke, marked queue"},
		{"one left to the queue at head", report(head, true, tier("go-test", Reused), tier("smoke", Queued)), true,
			[]string{"smoke"}, "its last flai verify did not run tier smoke, marked queue"},
		{"all run at head", report(head, true, tier("go-test", Passed), tier("integration", Reused), tier("smoke", Passed)), true, nil, ""},
		{"a queue tier skipped for its cover at head", report(head, true, tier("go-test", Passed), tier("integration", Skipped), tier("smoke", Passed)), true, nil, ""},
		{"no queue tier selected at head", report(head, true, tier("markdown", Passed)), true, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			names, why := QueueTiersNotRun(tc.rep, tc.ok, head, queueTiers())
			if !reflect.DeepEqual(names, tc.names) || why != tc.why {
				t.Errorf("answered %q, %q; want %q, %q", names, why, tc.names, tc.why)
			}
		})
	}
	t.Run("a close-out that left them", func(t *testing.T) {
		f := newVerifyFixture(t)
		f.opts.Tiers, f.opts.LeaveToQueue = queueTiers(), true
		rep, err := Verify(context.Background(), f.opts)
		if err != nil || !rep.Passed {
			t.Fatalf("report %+v, %v", rep, err)
		}
		names, why := QueueTiersNotRun(rep, true, "0123abc", f.opts.Tiers)
		if !reflect.DeepEqual(names, []string{"integration", "smoke"}) || why == "" {
			t.Errorf("answered %q, %q", names, why)
		}
	})
}

// I-0384: a story's last report read against its branch's head says when it
// is from before the head moved, as by a sync, and which close-out job runs
// at the new head; neither is stored with the report.
func TestLastReportAtSaysTheHeadMovedAndTheCloseOutRunning(t *testing.T) {
	const reportAt, head = "aaaa111122223333", "bbbb444455556666"
	started := time.Date(2026, 11, 16, 2, 0, 0, 0, time.UTC)
	setup := func(t *testing.T, job *closeout.Job, log string) *workitem.Repo {
		t.Helper()
		repo := newVerifyFixture(t).opts.Project
		rep := Report{Story: "S-004", Commit: reportAt, StoppedAt: "go-test", Steps: []Step{{Name: "go-test", Tier: true, State: Failed}}}
		if err := SaveReport(repo, rep); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(closeout.Dir(repo.CacheDir()), 0o755); err != nil {
			t.Fatal(err)
		}
		if job != nil {
			if err := closeout.WriteJob(closeout.Dir(repo.CacheDir()), *job); err != nil {
				t.Fatal(err)
			}
		}
		if log != "" {
			if err := os.WriteFile(closeout.LogPath(repo.CacheDir(), "S-004"), []byte(log), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return repo
	}
	running := func(jobHead string) *closeout.Job {
		return &closeout.Job{ID: "j-1", Story: "S-004", By: "agent", Started: started, Head: jobHead}
	}
	const verifying = "close-out: flai verify S-004 --message x\n"
	atHead := &closeout.Progress{ID: "j-1", Started: started, Head: head, Step: closeout.StepVerify}

	for _, tc := range []struct {
		name    string
		job     *closeout.Job
		log     string
		head    string
		moved   bool
		running *closeout.Progress
		why     string
	}{
		{"failed before a sync moved the head", nil, "", head, true, nil,
			"its last flai verify ran at aaaa111, not at its head bbbb444"},
		{"a close-out runs at the new head", running(head), verifying, head, true, atHead,
			"its last flai verify ran at aaaa111, not at its head bbbb444, where close-out job j-1 runs, at its step flai verify"},
		{"a close-out that has not written its head", running(""), "", head, true, &closeout.Progress{ID: "j-1", Started: started},
			"its last flai verify ran at aaaa111, not at its head bbbb444, where close-out job j-1 runs"},
		{"a close-out at a third commit", running("cccc777788889999"), verifying, head, true,
			&closeout.Progress{ID: "j-1", Started: started, Head: "cccc777788889999", Step: closeout.StepVerify},
			"its last flai verify ran at aaaa111, not at its head bbbb444, and close-out job j-1 runs at cccc777, at its step flai verify"},
		{"a close-out that ended", func() *closeout.Job { j := running(head); j.Ended = started.Add(time.Minute); return j }(), "", head, true, nil,
			"its last flai verify ran at aaaa111, not at its head bbbb444"},
		{"the report at the head", nil, "", reportAt, false, nil, "its last flai verify stopped at go-test"},
		{"the report at the head with a close-out there", running(reportAt), verifying, reportAt, false, nil, "its last flai verify stopped at go-test"},
		{"a close-out with the head unknown to it and the report at the head", running(""), "", reportAt, false, nil, "its last flai verify stopped at go-test"},
		{"no head given", running(head), verifying, "", false, atHead, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := setup(t, tc.job, tc.log)
			rep, ok, err := LastReportAt(repo, "s-4", tc.head)
			if err != nil || !ok || rep.Commit != reportAt {
				t.Fatalf("answered %+v, %v, %v", rep, ok, err)
			}
			if rep.Moved != tc.moved || !reflect.DeepEqual(rep.Running, tc.running) {
				t.Errorf("moved %v, running %+v; want %v, %+v", rep.Moved, rep.Running, tc.moved, tc.running)
			}
			if tc.head != "" {
				if _, why := QueueTiersNotRun(rep, ok, tc.head, queueTiers()); why != tc.why {
					t.Errorf("QueueTiersNotRun says %q, want %q", why, tc.why)
				}
			}
			last, _, err := LastReport(repo, "S-004")
			if err != nil || last.Moved || last.Running != nil {
				t.Errorf("LastReport answered moved %v, running %+v, %v", last.Moved, last.Running, err)
			}
			if err := SaveReport(repo, rep); err != nil {
				t.Fatal(err)
			}
			data, err := os.ReadFile(ReportPath(repo, "S-004"))
			if err != nil || strings.Contains(string(data), `"moved"`) || strings.Contains(string(data), `"running"`) {
				t.Errorf("stored %s, %v", data, err)
			}
		})
	}

	t.Run("no report while a close-out runs", func(t *testing.T) {
		repo := newVerifyFixture(t).opts.Project
		if err := os.MkdirAll(closeout.Dir(repo.CacheDir()), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := closeout.WriteJob(closeout.Dir(repo.CacheDir()), *running(head)); err != nil {
			t.Fatal(err)
		}
		rep, ok, err := LastReportAt(repo, "s-4", head)
		want := &closeout.Progress{ID: "j-1", Started: started, Head: head}
		if err != nil || ok || rep.Story != "S-004" || rep.Moved || !reflect.DeepEqual(rep.Running, want) {
			t.Fatalf("answered %+v, %v, %v", rep, ok, err)
		}
		const why = "no flai verify has run on it, and close-out job j-1 runs at its head bbbb444"
		if _, got := QueueTiersNotRun(rep, ok, head, queueTiers()); got != why {
			t.Errorf("QueueTiersNotRun says %q, want %q", got, why)
		}
	})
}

// S-0341: a run reuses nothing when what its tiers read or run may differ
// from the last run's, or when it is told not to.
func TestVerifyRunsEveryTierWhenTheLastRunIsNotTheSame(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, f *verifyFixture)
	}{
		{"a new head", func(_ *testing.T, f *verifyFixture) { f.git.out["rev-parse HEAD"] = "4567def\n" }},
		{"a new base commit", func(_ *testing.T, f *verifyFixture) {
			f.git.out["rev-parse --verify --quiet main^{commit}"] = "9abcdef\n"
		}},
		{"a base git cannot read", func(_ *testing.T, f *verifyFixture) { delete(f.git.out, "rev-parse --verify --quiet main^{commit}") }},
		{"a new tier in the manifest", func(_ *testing.T, f *verifyFixture) {
			f.opts.Tiers = append(slices.Clone(storyTiers), Tier{Name: "vitest", Paths: []string{"flaiover/**"}, Command: []string{"vitest"}})
		}},
		{"a tier's new command", func(_ *testing.T, f *verifyFixture) {
			f.opts.Tiers = slices.Clone(storyTiers)
			f.opts.Tiers[0].Command = []string{"go", "test", "-race", "{packages}"}
		}},
		{"a report without fingerprints", func(t *testing.T, f *verifyFixture) {
			last, _, err := LastReport(f.opts.Project, "S-004")
			if err != nil {
				t.Fatal(err)
			}
			last.Fingerprint = ""
			for i := range last.SuiteRuns {
				last.SuiteRuns[i].Fingerprint = ""
			}
			if err := SaveReport(f.opts.Project, last); err != nil {
				t.Fatal(err)
			}
		}},
		{"a report from before suites were recorded", func(t *testing.T, f *verifyFixture) {
			last, _, err := LastReport(f.opts.Project, "S-004")
			if err != nil {
				t.Fatal(err)
			}
			last.SuiteRuns = nil
			data, err := json.Marshal(last)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(ReportPath(f.opts.Project, "S-004"), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{"fresh", func(_ *testing.T, f *verifyFixture) { f.opts.Fresh = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			f.proc.steps["smoke.sh"] = step{exit: 1}
			if first, err := Verify(context.Background(), f.opts); err != nil || first.StoppedAt != "smoke" {
				t.Fatalf("first run %+v, %v", first, err)
			}
			tc.change(t, f)
			f.proc.steps["smoke.sh"] = step{}
			f.proc.ran = nil
			rep, err := Verify(context.Background(), f.opts)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range rep.Steps {
				if s.State == Reused || s.ReusedFrom != nil {
					t.Errorf("reused %s: %+v", s.Name, s)
				}
			}
			if len(f.proc.ran) < 3 || !strings.HasPrefix(f.proc.ran[0], "go test") {
				t.Errorf("ran %q, not every tier", f.proc.ran)
			}
		})
	}
}

// S-0341: a run that stopped before the tiers leaves nothing to reuse.
func TestVerifyResumedAfterAStepBeforeTheTiersRunsEveryTier(t *testing.T) {
	f := newVerifyFixture(t)
	f.git.out["diff --no-renames --name-only HEAD...main"] = "flai/internal/y/y.go"
	f.git.out["rev-list --abbrev-commit HEAD..main"] = "a1a1a1a"
	if first, err := Verify(context.Background(), f.opts); err != nil || first.StoppedAt != "sync" {
		t.Fatalf("first run %+v, %v", first, err)
	}
	f.git.out["diff --no-renames --name-only HEAD...main"] = ""
	f.git.out["rev-list --abbrev-commit HEAD..main"] = ""
	rep, err := Verify(context.Background(), f.opts)
	if err != nil || !rep.Passed {
		t.Fatalf("report %+v, %v", rep, err)
	}
	if n, _ := rep.Reused(); n != 0 || !reflect.DeepEqual(f.proc.ran, []string{"go test ./internal/x", "go test ./...", "smoke.sh"}) {
		t.Errorf("reused %d, ran %q", n, f.proc.ran)
	}
}

func TestVerifyReportsTheContextEndingDuringATier(t *testing.T) {
	f := newVerifyFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	f.opts.Proc = &cancellingProc{cancel: cancel}
	rep, err := Verify(ctx, f.opts)
	if !errors.Is(err, context.Canceled) || rep.Passed || rep.StoppedAt != "go-test" {
		t.Errorf("report %+v, %v", rep, err)
	}
}

func TestUnwrittenReadsSectionsAsTheCloseOutDoes(t *testing.T) {
	sections := []string{"Current state", "Next steps"}
	for _, tc := range []struct {
		name, narrative string
		want            []Finding
	}{
		{name: "both written", narrative: "## Current state\nworking\n## Next steps\n1. ship\n"},
		{name: "text after blank lines and a list marker", narrative: "## Current state\n\n  \n- x\n## Next steps\n  12.   y\n"},
		{name: "a subheading is content", narrative: "## Current state\n### Detail\n## Next steps\n* z\n"},
		{name: "bare markers and blanks are empty", narrative: "# T\n## Current state\n1.\n -\n*\n\n## Next steps\nn\n",
			want: []Finding{{Name: "narrative", Line: 2, Message: "## Current state is empty; write it, then verify again"}}},
		{name: "a section with nothing before the next", narrative: "## Current state\nc\n## Next steps\n## Log\nl\n",
			want: []Finding{{Name: "narrative", Line: 3, Message: "## Next steps is empty; write it, then verify again"}}},
		{name: "a missing section", narrative: "## Current state\r\nc\r\n",
			want: []Finding{{Name: "narrative", Message: "the narrative has no ## Next steps section; add it and write it, then verify again"}}},
		{name: "a heading with more after it is another section", narrative: "## Current state now\nc\n## Next steps\nn\n",
			want: []Finding{{Name: "narrative", Message: "the narrative has no ## Current state section; add it and write it, then verify again"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := Unwritten(tc.narrative, sections); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

// rebaseTiers are tiers a real repository's story selects by its Go file:
// unit and, after docs, which it does not select, integration and smoke;
// integration is selected by lib/ too.
var rebaseTiers = []Tier{
	{Name: "unit", Paths: []string{"flai/**/*.go"}, Command: []string{"unit", "{files}"}},
	{Name: "docs", Paths: []string{"docs/**"}, Command: []string{"docs", "{files}"}},
	{Name: "integration", AllOnly: true, Paths: []string{"flai/**", "lib/**"}, Command: []string{"integration"}},
	{Name: "smoke", AllOnly: true, Paths: []string{"flai/**"}, Command: []string{"smoke"}},
}

// wipTiers are rebaseTiers with an integration tier that the paths of flai's
// folders select too, as a markdown tier selects their markdown.
var wipTiers = []Tier{
	{Name: "unit", Paths: []string{"flai/**/*.go"}, Command: []string{"unit", "{files}"}},
	{Name: "integration", AllOnly: true, Paths: []string{"flai/**", "wip/**", "design/**"}, Command: []string{"integration"}},
	{Name: "smoke", AllOnly: true, Paths: []string{"flai/**"}, Command: []string{"smoke"}},
}

// rebaseFixture is a real repository whose S-004 has a worktree, on a
// branch that changed flai/x.go, and the options that verify it.
type rebaseFixture struct {
	root, worktree string
	proc           *fakeProc
	opts           StoryOptions
}

func newRebaseFixture(t *testing.T) *rebaseFixture {
	t.Helper()
	root := realRepo(t)
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".gitignore", ".flai-cache/\n")
	writeFile(t, root, "flai/x.go", "package x\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	worktree := repo.WorktreePath("S-004")
	runGit(t, root, "worktree", "add", "-q", "-b", "story/S-004", worktree)
	writeFile(t, worktree, "flai/x.go", "package x // S-004\n")
	runGit(t, worktree, "commit", "-q", "-am", "S-004's change")
	proc := &fakeProc{now: time.Date(2026, 10, 14, 9, 0, 0, 0, time.UTC)}
	return &rebaseFixture{root: root, worktree: worktree, proc: proc, opts: StoryOptions{
		Story: "S-004", Project: repo, Base: "main", Tiers: rebaseTiers, Git: execx.System{},
		RunOptions: RunOptions{Proc: proc, Now: proc.clock},
	}}
}

// verify runs Verify and answers its report, failing the test on an error;
// what the tiers ran is reset first.
func (f *rebaseFixture) verify(t *testing.T) Report {
	t.Helper()
	f.proc.ran = nil
	f.proc.now = f.proc.now.Add(time.Minute)
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// commitOnMain commits a file on main, as an acceptance does while the
// story's close-out runs.
func (f *rebaseFixture) commitOnMain(t *testing.T, rel string) {
	t.Helper()
	writeFile(t, f.root, rel, "main's\n")
	runGit(t, f.root, "add", "-A")
	runGit(t, f.root, "commit", "-q", "-m", "merge: another story")
}

// rebase rebases the story's branch onto main, as flai stream sync does.
func (f *rebaseFixture) rebase(t *testing.T) {
	t.Helper()
	runGit(t, f.worktree, "rebase", "-q", "main")
}

// tierStates are the report's tiers as name:state.
func tierStates(rep Report) []string {
	var out []string
	for _, s := range rep.Steps {
		if s.Tier {
			out = append(out, s.Name+":"+string(s.State))
		}
	}
	return out
}

// I-0136: every tier passed, another story was accepted on main while they
// ran, and the branch rebased onto it cleanly; the run after the rebase ran
// every tier again, though main's commit changed nothing they test.
func TestVerifyReusesTheTiersAcrossACleanRebaseWhenMainsPathsSelectNone(t *testing.T) {
	f := newRebaseFixture(t)
	first := f.verify(t)
	if !first.Passed || !reflect.DeepEqual(f.proc.ran, []string{"unit flai/x.go", "integration", "smoke"}) {
		t.Fatalf("first run %v, ran %q: %+v", states(first), f.proc.ran, first)
	}
	if first.MergeBase == "" || first.Patch == "" {
		t.Fatalf("the first run recorded merge base %q and patch %q", first.MergeBase, first.Patch)
	}
	f.commitOnMain(t, "other/notes.txt")
	f.rebase(t)
	second := f.verify(t)
	want := []string{"unit:reused", "integration:reused", "smoke:reused"}
	if !second.Passed || !reflect.DeepEqual(tierStates(second), want) || len(f.proc.ran) != 0 {
		t.Fatalf("after a clean rebase, tiers %v, ran %q; want %v and nothing run", tierStates(second), f.proc.ran, want)
	}
	if second.Commit == first.Commit || second.MergeBase == first.MergeBase || second.Patch != first.Patch {
		t.Errorf("commit %s, merge base %s, patch %s after the rebase; first %s, %s, %s",
			second.Commit, second.MergeBase, second.Patch, first.Commit, first.MergeBase, first.Patch)
	}
	note := "reused across the rebase onto main: the branch's own change is the same as at " + first.Commit[:7] +
		", and the 1 path main brought in selects none of the tiers reused"
	if s := second.Steps[4]; s.Note != note || !s.ReusedFrom.Equal(first.RanAt) {
		t.Errorf("first reused tier %+v; want the note %q", s, note)
	}
	for _, s := range second.Steps[5:] {
		if s.Note != "" {
			t.Errorf("%s has a note: %q", s.Name, s.Note)
		}
	}
	// an ask after it, at the same clean head and base, answers the second
	// run's verdict from the record and runs nothing (ADR-0229)
	third := f.verify(t)
	if !third.FromRecord || !third.RanAt.Equal(second.RanAt) || len(f.proc.ran) != 0 {
		t.Errorf("third ask %+v, ran %q; want the second run's verdict from the record", third, f.proc.ran)
	}
}

// ADR-0156, ADR-0342 §5: a tier that main's new paths select runs again after
// the rebase, and a tier they do not select is reused wherever it stands, the
// tiers after one run again included; the first tier run again names those
// main's paths select.
func TestVerifyRunsAgainOnlyTheTiersMainsNewPathsSelect(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		want, ran  []string
		noteAt     string
		note       string
	}{
		{name: "a path integration selects", path: "lib/y.txt",
			want: []string{"unit:reused", "integration:passed", "smoke:reused"}, ran: []string{"integration"},
			noteAt: "integration", note: "run again: the 1 path main brought in since the last run selects integration: lib/y.txt"},
		{name: "a Go file of another package", path: "flai/y/y.go",
			want: []string{"unit:passed", "integration:passed", "smoke:passed"}, ran: []string{"unit flai/x.go", "integration", "smoke"},
			noteAt: "unit", note: "run again: the 1 path main brought in since the last run selects unit, integration, smoke: flai/y/y.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRebaseFixture(t)
			if first := f.verify(t); !first.Passed {
				t.Fatalf("first run %v", states(first))
			}
			f.commitOnMain(t, tc.path)
			f.rebase(t)
			rep := f.verify(t)
			if !rep.Passed || !reflect.DeepEqual(tierStates(rep), tc.want) || !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Fatalf("tiers %v, ran %q; want %v, %q", tierStates(rep), f.proc.ran, tc.want, tc.ran)
			}
			for _, s := range rep.Steps[4:] {
				if s.State != Reused && s.Name != tc.noteAt && s.Note != "" {
					t.Errorf("%s, run again, has a note: %q", s.Name, s.Note)
				}
				if s.Name == tc.noteAt && s.Note != tc.note {
					t.Errorf("first tier run again %+v; want the note %q", s, tc.note)
				}
			}
		})
	}
}

// I-0444, ADR-0342 §5: the markdown tier selects every Markdown file and
// stands before the slow tiers. An acceptance on main that changes only a
// document sent back markdown and, with it, integration and smoke, which no
// path of main's selects; now markdown alone runs again, and the slow tiers
// are reused and told to it as passed (S-0610).
func TestVerifyReusesTheSlowTiersAfterAMarkdownTierMainsNewPathsSelect(t *testing.T) {
	f := newMarkdownRebaseFixture(t)
	f.commitOnMain(t, "docs/guide.md")
	f.rebase(t)
	f.proc.envs = nil
	rep := f.verify(t)
	want := []string{"unit:reused", "markdown:passed", "integration:reused", "smoke:reused"}
	if !rep.Passed || !reflect.DeepEqual(tierStates(rep), want) || !reflect.DeepEqual(f.proc.ran, []string{"markdown docs/s-004.md"}) {
		t.Fatalf("tiers %v, ran %q; want %v and markdown alone run", tierStates(rep), f.proc.ran, want)
	}
	if got := toldPassed(f.proc); !reflect.DeepEqual(got, []string{"markdown docs/s-004.md: step:check unit integration:all smoke:all"}) {
		t.Errorf("markdown was told %q; want the reused tiers passed", got)
	}
	reused := "reused across the rebase onto main: the branch's own change is the same as at " + f.first.Commit[:7] +
		", and the 1 path main brought in selects none of the tiers reused"
	again := "run again: the 1 path main brought in since the last run selects markdown: docs/guide.md"
	if got := notesOf(rep); !reflect.DeepEqual(got, []string{reused, again}) || rep.Steps[5].Note != again {
		t.Errorf("notes %q; want %q under unit and %q under markdown", got, reused, again)
	}
	for _, s := range rep.Steps[6:] {
		if s.ReusedFrom == nil || !s.ReusedFrom.Equal(f.first.RanAt) {
			t.Errorf("%s reused from %v, want the first run's %v", s.Name, s.ReusedFrom, f.first.RanAt)
		}
	}
}

// ADR-0342 §5: a tier main's new paths send back fails, so the run stops
// there; the tiers after it that the paths do not select stay reused, since
// their pass at the same patch stands, and the record keeps them so: the run
// after the fix runs the failed tier alone.
func TestVerifyKeepsTheTiersReusedAfterASentBackTierThatFails(t *testing.T) {
	f := newMarkdownRebaseFixture(t)
	f.commitOnMain(t, "docs/guide.md")
	f.rebase(t)
	f.proc.steps = map[string]step{"markdown": {stdout: "docs/s-004.md:1 MD041\n", exit: 1}}
	rep := f.verify(t)
	want := []string{"unit:reused", "markdown:failed", "integration:reused", "smoke:reused"}
	if rep.Passed || rep.StoppedAt != "markdown" || !reflect.DeepEqual(tierStates(rep), want) || !reflect.DeepEqual(f.proc.ran, []string{"markdown docs/s-004.md"}) {
		t.Fatalf("passed %v at %q, tiers %v, ran %q; want %v", rep.Passed, rep.StoppedAt, tierStates(rep), f.proc.ran, want)
	}
	for _, s := range rep.SuiteRuns {
		if tier, _ := s.Tier(s.Name); s.Name != "markdown" && (tier.State != verifyrecord.Reused || !s.Passed) {
			t.Errorf("the record of %s %+v; want it reused and passed", s.Name, s)
		}
	}
	f.proc.steps = nil
	fixed := f.verify(t)
	want[1] = "markdown:passed"
	if !fixed.Passed || !reflect.DeepEqual(tierStates(fixed), want) || !reflect.DeepEqual(f.proc.ran, []string{"markdown docs/s-004.md"}) {
		t.Errorf("after the fix, tiers %v, ran %q; want %v and markdown alone run", tierStates(fixed), f.proc.ran, want)
	}
}

// ADR-0156: across a rebase, a run reuses nothing when the branch's own
// change is not the same, when it is told not to, or when the last report
// had uncommitted changes, which its patch id would not cover.
func TestVerifyReusesNothingAcrossARebaseWhenTheBranchsChangeMayDiffer(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after func(t *testing.T, f *rebaseFixture)
	}{
		{name: "another commit on the branch", after: func(t *testing.T, f *rebaseFixture) {
			writeFile(t, f.worktree, "flai/notes.txt", "more\n")
			runGit(t, f.worktree, "add", "-A")
			runGit(t, f.worktree, "commit", "-q", "-m", "S-004's notes")
		}},
		{name: "fresh", after: func(_ *testing.T, f *rebaseFixture) { f.opts.Fresh = true }},
		{name: "a report with an uncommitted change", before: func(t *testing.T, f *rebaseFixture) {
			writeFile(t, f.worktree, "scratch.txt", "draft\n")
		}, after: func(t *testing.T, f *rebaseFixture) {
			if err := os.Remove(filepath.Join(f.worktree, "scratch.txt")); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRebaseFixture(t)
			if tc.before != nil {
				tc.before(t, f)
			}
			first := f.verify(t)
			if !first.Passed {
				t.Fatalf("first run %v", states(first))
			}
			if tc.before != nil && first.Patch != "" {
				t.Errorf("a run with an uncommitted change recorded the patch %q", first.Patch)
			}
			f.commitOnMain(t, "other/notes.txt")
			tc.after(t, f)
			f.rebase(t)
			rep := f.verify(t)
			want := []string{"unit:passed", "integration:passed", "smoke:passed"}
			if !rep.Passed || !reflect.DeepEqual(tierStates(rep), want) || len(f.proc.ran) != 3 {
				t.Errorf("tiers %v, ran %q; want every tier run", tierStates(rep), f.proc.ran)
			}
		})
	}
}

// ADR-0135, ADR-0156: a commit on main that changes only wip/ paths the
// branch does not change is passed over by the sync step, and since the
// branch was not rebased, its tiers are reused; the last run stopped at a
// tier, so the record does not answer it (ADR-0229). An ask after the run
// passed, with main ahead only by such a commit, answers from the record.
func TestVerifyReusesTheTiersWhenMainGainsOnlyWipCommits(t *testing.T) {
	f := newRebaseFixture(t)
	f.proc.steps = map[string]step{"smoke": {exit: 1}}
	first := f.verify(t)
	if first.StoppedAt != "smoke" {
		t.Fatalf("first run %v", states(first))
	}
	f.proc.steps = nil
	f.commitOnMain(t, "wip/notes.txt")
	rep := f.verify(t)
	want := []string{"unit:reused", "integration:reused", "smoke:passed"}
	if !rep.Passed || rep.FromRecord || !reflect.DeepEqual(tierStates(rep), want) || !reflect.DeepEqual(f.proc.ran, []string{"smoke"}) {
		t.Fatalf("steps %v, ran %q; want %v", states(rep), f.proc.ran, want)
	}
	if s := rep.Steps[1]; s.State != Passed || !strings.Contains(s.Note, "passed over 1 commit of main") {
		t.Errorf("sync step %+v", s)
	}
	note := "reused though main moved on: the branch's own change is the same as at " + first.Commit[:7] + ", and it was not rebased"
	if rep.Commit != first.Commit || rep.BaseCommit == first.BaseCommit || rep.Steps[4].Note != note {
		t.Errorf("commit %s, base %s, note %q; first %s, %s; want the note %q", rep.Commit, rep.BaseCommit, rep.Steps[4].Note, first.Commit, first.BaseCommit, note)
	}
	f.commitOnMain(t, "wip/more-notes.txt")
	again := f.verify(t)
	if !again.FromRecord || !again.RanAt.Equal(rep.RanAt) || len(f.proc.ran) != 0 {
		t.Errorf("an ask with main ahead by a wip commit %+v, ran %q; want the record's verdict", again, f.proc.ran)
	}
}

// markdownTiers are tiers laid out as this repository's manifest lays them
// out: a markdown tier that selects every Markdown file, before the slow
// tiers that only flai's files select.
var markdownTiers = []Tier{
	{Name: "unit", Paths: []string{"flai/**/*.go"}, Command: []string{"unit", "{files}"}},
	{Name: "markdown", Paths: []string{"**/*.md"}, Command: []string{"markdown", "{files}"}},
	{Name: "integration", AllOnly: true, Paths: []string{"flai/**"}, Command: []string{"integration"}},
	{Name: "smoke", AllOnly: true, Paths: []string{"flai/**"}, Command: []string{"smoke"}},
}

// markdownRebaseFixture is a rebaseFixture with markdownTiers, whose branch
// changes a document as well as flai/x.go, so that it selects every tier,
// and its first run, which ran and passed them all.
type markdownRebaseFixture struct {
	*rebaseFixture
	first Report
}

// newMarkdownRebaseFixture is a markdownRebaseFixture after its first run.
func newMarkdownRebaseFixture(t *testing.T) markdownRebaseFixture {
	t.Helper()
	f := newRebaseFixture(t)
	f.opts.Tiers = markdownTiers
	writeFile(t, f.worktree, "docs/s-004.md", "---\ntitle: S-004\nupdated: 2026-10-14\n---\n\n# S-004\n")
	runGit(t, f.worktree, "add", "-A")
	runGit(t, f.worktree, "commit", "-q", "-m", "S-004's docs")
	first := f.verify(t)
	if !first.Passed || len(f.proc.ran) != 4 {
		t.Fatalf("first run %v, ran %q; want every tier run", states(first), f.proc.ran)
	}
	return markdownRebaseFixture{rebaseFixture: f, first: first}
}

// I-0444, ADR-0342: a close-out passed, and while it ran main gained a commit
// of flai's that changes only the curator's digest entry, the analyzer's
// report, or an issue; its last check stopped at sync, and the round after
// the rebase ran markdown, integration, and smoke again, though the branch
// changes none of those paths. The last check passes over the commit, a full
// run reuses every tier, and so does a run after the rebase.
func TestVerifyPassesOverAndReusesAcrossMainsCommitsUnderFlaiFolders(t *testing.T) {
	for _, tc := range []struct {
		name   string
		commit func(t *testing.T, f *rebaseFixture)
	}{
		{name: "a digest entry", commit: func(t *testing.T, f *rebaseFixture) { f.commitOnMain(t, "design/digest/D-0001-a.md") }},
		{name: "an analysis report", commit: func(t *testing.T, f *rebaseFixture) { f.commitOnMain(t, "design/analysis/2026-12-07-all.md") }},
		{name: "an issue", commit: func(t *testing.T, f *rebaseFixture) {
			if _, err := issues.New(f.opts.Project, issues.NewOptions{Title: "Main friction", Class: "defect", Now: f.proc.now}); err != nil {
				t.Fatal(err)
			}
			if _, err := issues.WriteSummary(f.opts.Project, f.proc.now); err != nil {
				t.Fatal(err)
			}
			runGit(t, f.root, "add", "-A")
			runGit(t, f.root, "commit", "-q", "-m", "chore: record an issue")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMarkdownRebaseFixture(t).rebaseFixture
			tc.commit(t, f)
			last, err := SyncOnly(f.opts)
			if err != nil {
				t.Fatal(err)
			}
			if s := last.Steps[1]; !last.Passed || s.State != Passed || !strings.HasPrefix(s.Note, "passed over 1 commit of main that changes only paths under "+flaiFoldersText) {
				t.Errorf("the last check: %v, sync %+v; want it passed over the commit", states(last), s)
			}
			want := []string{"unit:reused", "markdown:reused", "integration:reused", "smoke:reused"}
			full := f.verify(t)
			if !full.Passed || len(f.proc.ran) != 0 || (!full.FromRecord && !reflect.DeepEqual(tierStates(full), want)) {
				t.Errorf("a full run: steps %v, ran %q; want every tier reused or the record's verdict", states(full), f.proc.ran)
			}
			f.rebase(t)
			rebased := f.verify(t)
			if !rebased.Passed || !reflect.DeepEqual(tierStates(rebased), want) || len(f.proc.ran) != 0 {
				t.Fatalf("after the rebase: tiers %v, ran %q; want %v and nothing run", tierStates(rebased), f.proc.ran, want)
			}
			note := "and main brought in only paths under " + flaiFoldersText + " the branch does not change"
			if s := rebased.Steps[4]; !strings.HasPrefix(s.Note, "reused across the rebase onto main") || !strings.HasSuffix(s.Note, note) {
				t.Errorf("first reused tier %+v; want a note ending %q", s, note)
			}
			for _, s := range append(full.Steps, rebased.Steps...) {
				if strings.HasPrefix(s.Note, "run again") {
					t.Errorf("%s was sent back: %q", s.Name, s.Note)
				}
			}
		})
	}
}

// I-0196: the branch and main each recorded an issue, so the rebase stopped
// on the issues summary, which the sync wrote again; the branch's summary
// differs after it, but its patch id leaves the summary out, and main's
// issue paths select no tier, so every tier is reused.
func TestVerifyReusesTheTiersAcrossARebaseThatWritesTheSummaryAgain(t *testing.T) {
	f := newRebaseFixture(t)
	record := func(root, title string) {
		t.Helper()
		r, err := workitem.Open(root)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := issues.New(r, issues.NewOptions{Title: title, Class: "defect", Now: f.proc.now}); err != nil {
			t.Fatal(err)
		}
		if _, err := issues.WriteSummary(r, f.proc.now); err != nil {
			t.Fatal(err)
		}
		runGit(t, root, "add", "-A")
		runGit(t, root, "commit", "-q", "-m", "record "+title)
	}
	record(f.worktree, "Branch friction")
	first := f.verify(t)
	if !first.Passed || first.Patch == "" {
		t.Fatalf("first run %v, patch %q", states(first), first.Patch)
	}
	f.proc.now = f.proc.now.Add(time.Hour)
	record(f.root, "Main friction")
	if _, err := f.opts.Git.Run(f.worktree, "git", "rebase", "-q", "main"); err == nil {
		t.Fatal("the rebase did not stop on the summary")
	}
	// the sync writes the summary again in the story's worktree
	wt := *f.opts.Project
	wt.Root = f.worktree
	for _, g := range issues.Generated(&wt, "", func() time.Time { return f.proc.now }) {
		if err := g.Regenerate(); err != nil {
			t.Fatal(err)
		}
		runGit(t, f.worktree, "add", g.Path)
	}
	runGit(t, f.worktree, "-c", "core.editor=true", "rebase", "--continue")

	rep := f.verify(t)
	want := []string{"unit:reused", "integration:reused", "smoke:reused"}
	if !rep.Passed || !reflect.DeepEqual(tierStates(rep), want) || len(f.proc.ran) != 0 {
		t.Fatalf("after a rebase that wrote the summary again, steps %v, ran %q; want tiers %v and nothing run", states(rep), f.proc.ran, want)
	}
	if rep.MergeBase == first.MergeBase || rep.Patch != first.Patch {
		t.Errorf("merge base %s, patch %s after the rebase; first %s, %s", rep.MergeBase, rep.Patch, first.MergeBase, first.Patch)
	}
	if note := rep.Steps[4].Note; !strings.Contains(note, "reused across the rebase onto main") {
		t.Errorf("first reused tier's note %q", note)
	}
}

// patchDiff is the git diff BranchPatch runs for a fixture's branch from the
// merge base mb: the generated files, the issues summary and the ADR index,
// left out (ADR-0192, ADR-0228).
func patchDiff(mb string) string {
	return "diff --no-color --no-ext-diff --full-index " + mb + " HEAD -- :(top,exclude)design/issues/summary.md :(top,exclude)design/adrs/README.md"
}

// ADR-0156, ADR-0342 §5, without real git: what a run after a rebase reuses,
// by what git answers for the branch's merge base, its patch id, and main's
// new paths: every tier but those main's new paths select, and those that
// cover one they select, wherever it stands.
func TestVerifyAcrossARebaseReusesWhatMainsNewPathsDoNotSelect(t *testing.T) {
	covering := []Tier{
		{Name: "lint", Paths: []string{"flai/**/*.go"}, Command: []string{"lint", "{files}"}, Covers: []string{"check-y"}},
		{Name: "unit", Paths: []string{"flai/**/*.go"}, Command: []string{"unit", "{files}"}},
		{Name: "check-y", Paths: []string{"flai/**", "lib/**"}, Command: []string{"check-y"}},
	}
	every := []string{"unit flai/internal/x/x.go", "integration", "smoke"}
	for _, tc := range []struct {
		name   string
		tiers  []Tier
		change func(f *verifyFixture)
		want   []string
		ran    []string
		notes  []string
	}{
		{name: "main's paths select no tier", want: []string{"unit:reused", "integration:reused", "smoke:reused"},
			notes: []string{"reused across the rebase onto main: the branch's own change is the same as at 0123abc, and the 1 path main brought in selects none of the tiers reused"}},
		{name: "main's paths select integration", change: func(f *verifyFixture) { f.git.out["diff --no-renames --name-only mb1 mb2"] = "lib/y.txt" },
			want: []string{"unit:reused", "integration:passed", "smoke:reused"}, ran: []string{"integration"},
			notes: []string{"reused across the rebase onto main: the branch's own change is the same as at 0123abc, and the 1 path main brought in selects none of the tiers reused", "run again: the 1 path main brought in since the last run selects integration: lib/y.txt"}},
		{name: "main's paths select a tier that one before it covers", tiers: covering,
			change: func(f *verifyFixture) { f.git.out["diff --no-renames --name-only mb1 mb2"] = "lib/y.txt" },
			want:   []string{"lint:passed", "unit:reused", "check-y:skipped"}, ran: []string{"lint flai/internal/x/x.go"},
			notes: []string{"run again: the 1 path main brought in since the last run selects lint, check-y: lib/y.txt", "reused across the rebase onto main: the branch's own change is the same as at 0123abc, and the 1 path main brought in selects none of the tiers reused"}},
		{name: "main's paths are wip paths the branch does not change", tiers: wipTiers,
			change: func(f *verifyFixture) { f.git.out["diff --no-renames --name-only mb1 mb2"] = "wip/kanban/notes.md" },
			want:   []string{"unit:reused", "integration:reused", "smoke:reused"},
			notes:  []string{"reused across the rebase onto main: the branch's own change is the same as at 0123abc, and main brought in only paths under " + flaiFoldersText + " the branch does not change"}},
		{name: "main's paths are digest, analysis, and issues paths the branch does not change", tiers: wipTiers,
			change: func(f *verifyFixture) {
				f.git.out["diff --no-renames --name-only mb1 mb2"] = "design/analysis/a.md\ndesign/digest/D-0001-a.md\ndesign/issues/summary.md"
			},
			want:  []string{"unit:reused", "integration:reused", "smoke:reused"},
			notes: []string{"reused across the rebase onto main: the branch's own change is the same as at 0123abc, and main brought in only paths under " + flaiFoldersText + " the branch does not change"}},
		{name: "another patch", change: func(f *verifyFixture) { f.git.out["patch-id --stable"] = "p2 4567def" },
			want: []string{"unit:passed", "integration:passed", "smoke:passed"}, ran: every},
		{name: "fresh", change: func(f *verifyFixture) { f.opts.Fresh = true },
			want: []string{"unit:passed", "integration:passed", "smoke:passed"}, ran: every},
		{name: "main's new paths git cannot list", change: func(f *verifyFixture) { delete(f.git.out, "diff --no-renames --name-only mb1 mb2") },
			want: []string{"unit:passed", "integration:passed", "smoke:passed"}, ran: every},
		{name: "a merge base git cannot read", change: func(f *verifyFixture) { delete(f.git.out, "merge-base HEAD main") },
			want: []string{"unit:passed", "integration:passed", "smoke:passed"}, ran: every},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			f.opts.Tiers = rebaseTiers
			if tc.tiers != nil {
				f.opts.Tiers = tc.tiers
			}
			diff := "diff --git a/flai/internal/x/x.go b/flai/internal/x/x.go"
			f.git.out["merge-base HEAD main"] = "mb1"
			f.git.out[patchDiff("mb1")] = diff
			f.git.out["patch-id --stable"] = "p1 0123abc"
			first, err := Verify(context.Background(), f.opts)
			if err != nil || !first.Passed || first.MergeBase != "mb1" || first.Patch != "p1" {
				t.Fatalf("first run %+v, %v", first, err)
			}
			// the branch is rebased onto main, which gained a commit
			f.git.out["rev-parse HEAD"] = "4567def"
			f.git.out["rev-parse --verify --quiet main^{commit}"] = "9abcdef"
			f.git.out["merge-base HEAD main"] = "mb2"
			f.git.out[patchDiff("mb2")] = diff
			f.git.out["patch-id --stable"] = "p1 4567def"
			f.git.out["diff --no-renames --name-only mb1 mb2"] = "other/notes.txt"
			if tc.change != nil {
				tc.change(f)
			}
			f.proc.ran = nil
			rep, err := Verify(context.Background(), f.opts)
			if err != nil || !rep.Passed {
				t.Fatalf("report %+v, %v", rep, err)
			}
			if !reflect.DeepEqual(tierStates(rep), tc.want) || !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Fatalf("tiers %v, ran %q; want %v, %q", tierStates(rep), f.proc.ran, tc.want, tc.ran)
			}
			var notes []string
			for _, s := range rep.Steps[4:] {
				if s.Note != "" {
					notes = append(notes, s.Note)
				}
			}
			if !reflect.DeepEqual(notes, tc.notes) {
				t.Errorf("notes %q, want %q", notes, tc.notes)
			}
		})
	}
}

// ADR-0156: a report taken with something uncommitted records no patch id,
// so the run after a rebase reuses nothing.
func TestVerifyRecordsNoPatchWithAnUncommittedChange(t *testing.T) {
	f := newVerifyFixture(t)
	f.opts.Tiers = rebaseTiers
	f.git.out["status --porcelain --untracked-files=all"] = "?? scratch.txt"
	f.git.out["merge-base HEAD main"] = "mb1"
	f.git.out[patchDiff("mb1")] = "diff --git a/flai/internal/x/x.go b/flai/internal/x/x.go"
	f.git.out["patch-id --stable"] = "p1 0123abc"
	first, err := Verify(context.Background(), f.opts)
	if err != nil || !first.Passed || first.MergeBase != "mb1" || first.Patch != "" {
		t.Fatalf("first run %+v, %v", first, err)
	}
	f.git.out["status --porcelain --untracked-files=all"] = ""
	f.git.out["rev-parse HEAD"] = "4567def"
	f.git.out["merge-base HEAD main"] = "mb2"
	f.git.out[patchDiff("mb2")] = "diff --git a/flai/internal/x/x.go b/flai/internal/x/x.go"
	f.git.out["diff --no-renames --name-only mb1 mb2"] = "other/notes.txt"
	f.proc.ran = nil
	rep, err := Verify(context.Background(), f.opts)
	if err != nil || rep.Patch != "p1" {
		t.Fatalf("report %+v, %v", rep, err)
	}
	if n, _ := rep.Reused(); n != 0 || len(f.proc.ran) != 3 {
		t.Errorf("reused %d, ran %q; want every tier run", n, f.proc.ran)
	}
}

// ADR-0312 §7, ADR-0342 §5: a run reuses the tiers of a suite whose entry
// has the same fingerprint and tiers, though the paths now select a tier of
// another suite that the last run did not select; that tier runs, and so does
// the tier the last run failed, but the tier between them it passed is
// reused.
func TestVerifyReusesASuiteThoughAnotherSuiteGainsATier(t *testing.T) {
	f := newVerifyFixture(t)
	f.proc.steps["smoke.sh"] = step{exit: 1}
	if first, err := Verify(context.Background(), f.opts); err != nil || first.StoppedAt != "smoke" {
		t.Fatalf("first run %+v, %v", first, err)
	}
	f.proc.steps["smoke.sh"] = step{}
	f.git.out["diff --name-only --diff-filter=d main...HEAD"] = "flai/internal/x/x.go\ndocs/a.md"
	rep := f.verifyAgain(t)
	want := []string{"go-test:reused", "markdown:passed", "integration:reused", "smoke:passed"}
	if !rep.Passed || !reflect.DeepEqual(tierStates(rep), want) || !reflect.DeepEqual(f.proc.ran, []string{"lint-md docs/a.md", "smoke.sh"}) {
		t.Fatalf("tiers %v, ran %q; want %v and markdown and smoke alone run", tierStates(rep), f.proc.ran, want)
	}
}

// labelled are rebaseTiers in two suites: unit and docs are static, and
// integration and smoke behavior.
func labelled() []Tier {
	tiers := slices.Clone(rebaseTiers)
	for i, suite := range []string{"static", "static", "behavior", "behavior"} {
		tiers[i].Suite = suite
	}
	return tiers
}

// suiteNamed is the report's entry of the suite, failing the test without
// one.
func suiteNamed(t *testing.T, rep Report, name string) verifyrecord.Suite {
	t.Helper()
	for _, s := range rep.SuiteRuns {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("the report records no suite %s: %+v", name, rep.SuiteRuns)
	return verifyrecord.Suite{}
}

// ADR-0312 §7, ADR-0156, ADR-0342 §5: the report records each suite's tiers
// and the head and base they passed at; after a clean rebase a suite whose
// tiers main's new paths do not select is reused, and in one whose tiers
// they select those tiers run again and the rest are reused, recorded at the
// new head.
func TestVerifyReusesASuiteAcrossACleanRebaseButTheTiersMainsNewPathsSelect(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		want, ran  []string
	}{
		{name: "main's paths select no tier", path: "other/notes.txt",
			want: []string{"unit:reused", "integration:reused", "smoke:reused"}},
		{name: "main's paths select a behavior tier", path: "lib/y.txt",
			want: []string{"unit:reused", "integration:passed", "smoke:reused"}, ran: []string{"integration"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newRebaseFixture(t)
			f.opts.Tiers = labelled()
			first := f.verify(t)
			if !first.Passed || len(first.SuiteRuns) != 2 {
				t.Fatalf("first run %v, suites %+v", states(first), first.SuiteRuns)
			}
			for name, tiers := range map[string][]string{"static": {"unit"}, "behavior": {"integration", "smoke"}} {
				s := suiteNamed(t, first, name)
				if !s.Passed || !s.Clean || s.Commit != first.Commit || s.Base != "main" || s.BaseCommit != first.BaseCommit ||
					s.MergeBase != first.MergeBase || s.Patch != first.Patch || s.Fingerprint == "" || !s.RanAt.Equal(first.RanAt) ||
					!reflect.DeepEqual(s.TierNames(), tiers) {
					t.Errorf("suite %s %+v; want %v passed at the first run's head and base", name, s, tiers)
				}
			}
			f.commitOnMain(t, tc.path)
			f.rebase(t)
			rep := f.verify(t)
			if !rep.Passed || !reflect.DeepEqual(tierStates(rep), tc.want) || !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Fatalf("tiers %v, ran %q; want %v, %q", tierStates(rep), f.proc.ran, tc.want, tc.ran)
			}
			static := suiteNamed(t, rep, "static")
			if tier, _ := static.Tier("unit"); static.Commit != rep.Commit || !static.Passed || tier.State != verifyrecord.Reused || !tier.ReusedFrom.Equal(first.RanAt) {
				t.Errorf("static after the rebase %+v; want unit reused from the first run at the new head", static)
			}
			if behavior := suiteNamed(t, rep, "behavior"); behavior.Commit != rep.Commit || !behavior.Passed || behavior.MergeBase != rep.MergeBase {
				t.Errorf("behavior after the rebase %+v; want it passed at the new head", behavior)
			}
		})
	}
}

// tierOptions are the options that verify the fixture's checkout with
// Tiers, against main, with its tiers, git, and processes, keeping the
// tiers each callback is called with.
func (f *verifyFixture) tierOptions(started, ended *[]string) TierOptions {
	return TierOptions{
		Dir: f.root, Base: "main", Tiers: f.opts.Tiers, Git: f.git, RunOptions: f.opts.RunOptions,
		Started: func(tier string) { *started = append(*started, tier) },
		Ended:   func(s Step) { *ended = append(*ended, s.Name+":"+string(s.State)) },
	}
}

// S-0399: Tiers runs the tiers flai verify's tier step selects for
// what the checkout changed against the base, with none of the steps before
// them and no CLOSE_OUT_STORY, calls back as each starts and ends, and
// leaves the story's last report as it was.
func TestVerifyTiersRunsTheTiersTheChangesSelectAndStoresNoReport(t *testing.T) {
	f := newVerifyFixture(t)
	before := Report{Story: "S-004", Commit: "aaaa", Passed: false, StoppedAt: "check", Steps: []Step{}}
	if err := SaveReport(f.opts.Project, before); err != nil {
		t.Fatal(err)
	}
	var started, ended []string
	rep, err := Tiers(context.Background(), f.tierOptions(&started, &ended))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"go-test:passed", "integration:passed", "smoke:passed"}
	if !rep.Passed || rep.StoppedAt != "" || !reflect.DeepEqual(states(rep), want) {
		t.Fatalf("report %+v, steps %v, want %v", rep, states(rep), want)
	}
	if rep.Story != "" || rep.Commit != "0123abc" || rep.Base != "main" || rep.BaseCommit != "fedcba9" || rep.Fingerprint == "" ||
		!reflect.DeepEqual(rep.Paths, []string{"flai/internal/x/x.go"}) || rep.DurationMS != 4500 {
		t.Errorf("report %+v", rep)
	}
	if !reflect.DeepEqual(f.proc.ran, []string{"go test ./internal/x", "go test ./...", "smoke.sh"}) {
		t.Errorf("ran %q", f.proc.ran)
	}
	if !reflect.DeepEqual(started, []string{"go-test", "integration", "smoke"}) || !reflect.DeepEqual(ended, want) {
		t.Errorf("started %v, ended %v", started, ended)
	}
	for _, env := range f.proc.envs {
		if slices.ContainsFunc(env, func(e string) bool { return strings.HasPrefix(e, StoryEnv+"=") }) {
			t.Errorf("a tier ran with %q, want no %s", env, StoryEnv)
		}
	}
	for _, ran := range f.git.ran {
		if strings.Contains(ran, "rebase-merge") || strings.Contains(ran, "HEAD...main") {
			t.Errorf("git ran %q, a step before the tiers", ran)
		}
	}
	if last, ok, err := LastReport(f.opts.Project, "S-004"); err != nil || !ok || last.Commit != "aaaa" || last.StoppedAt != "check" {
		t.Errorf("the story's last report %+v, %v, %v; want it as it was", last, ok, err)
	}
}

// S-0399: Tiers stops at the first tier that fails, leaves the tiers
// after it not reached and calls back for none of them, and skips a tier a
// selected tier covers, as Verify does.
func TestVerifyTiersStopsAtTheFirstTierThatFails(t *testing.T) {
	f := newVerifyFixture(t)
	f.proc.steps["go"] = step{stdout: "", stderr: "x_test.go:3: boom\n", exit: 1, took: time.Second}
	var started, ended []string
	rep, err := Tiers(context.Background(), f.tierOptions(&started, &ended))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"go-test:failed", "integration:not-reached", "smoke:not-reached"}; rep.Passed || rep.StoppedAt != "go-test" || !reflect.DeepEqual(states(rep), want) {
		t.Errorf("passed %v at %q, steps %v, want %v", rep.Passed, rep.StoppedAt, states(rep), want)
	}
	if len(rep.Steps[0].Findings) == 0 || !reflect.DeepEqual(started, []string{"go-test"}) || !reflect.DeepEqual(ended, []string{"go-test:failed"}) {
		t.Errorf("findings %+v, started %v, ended %v", rep.Steps[0].Findings, started, ended)
	}

	covered := newVerifyFixture(t)
	covered.opts.Tiers = slices.Clone(storyTiers)
	covered.opts.Tiers[2].Covers = []string{"go-test"}
	started, ended = nil, nil
	rep, err = Tiers(context.Background(), covered.tierOptions(&started, &ended))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"go-test:skipped", "integration:passed", "smoke:passed"}; !rep.Passed || !reflect.DeepEqual(states(rep), want) || rep.Steps[0].CoveredBy != "integration" {
		t.Errorf("steps %v, want %v, covered by integration", states(rep), want)
	}
	if !reflect.DeepEqual(started, []string{"integration", "smoke"}) {
		t.Errorf("started %v, want the tiers that ran", started)
	}
}

// ADR-0312: Tiers given suites runs only the tiers of them that the paths
// select, a tier that only a tier of a suite left out covers among them, and
// never a manual one, and its report names the suites; given nil it runs
// what SelectStory selects and names none; given an empty list it runs none.
func TestVerifyTiersRunsOnlyTheTiersOfTheSuites(t *testing.T) {
	tiers := slices.Clone(storyTiers)
	tiers[0].Suite = "behavior"
	tiers[2].Covers = []string{"go-test"}
	tiers = append(tiers, Tier{Name: "race", Suite: "behavior", Manual: true, Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "-race", "{packages}"}})
	for _, tc := range []struct {
		name   string
		suites []string
		steps  []string
		ran    []string
	}{
		{"every suite", nil, []string{"go-test:skipped", "integration:passed", "smoke:passed"}, []string{"go test ./...", "smoke.sh"}},
		{"behavior and smoke", []string{"behavior", "smoke"}, []string{"go-test:passed", "smoke:passed"}, []string{"go test ./internal/x", "smoke.sh"}},
		{"none", []string{}, nil, nil},
	} {
		f := newVerifyFixture(t)
		f.opts.Tiers = tiers
		opts := f.tierOptions(new([]string), new([]string))
		opts.Suites = tc.suites
		rep, err := Tiers(context.Background(), opts)
		if err != nil {
			t.Fatal(err)
		}
		if !rep.Passed || !reflect.DeepEqual(states(rep), tc.steps) || !reflect.DeepEqual(f.proc.ran, tc.ran) {
			t.Errorf("%s: passed %v, steps %v, ran %q; want steps %v, ran %q", tc.name, rep.Passed, states(rep), f.proc.ran, tc.steps, tc.ran)
		}
		if !reflect.DeepEqual(rep.Suites, tc.suites) {
			t.Errorf("%s: the report names the suites %#v, want %#v", tc.name, rep.Suites, tc.suites)
		}
		if tc.suites == nil {
			var got []string
			for _, s := range rep.Steps {
				got = append(got, coverage([]Selected{{Tier: Tier{Name: s.Name}, CoveredBy: s.CoveredBy}})...)
			}
			if want := coverage(SelectStory(f.opts.FS, tiers, rep.Paths)); !reflect.DeepEqual(got, want) {
				t.Errorf("every suite: steps %q, want SelectStory's %q", got, want)
			}
			data, err := json.Marshal(rep)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(data), `"suites"`) {
				t.Errorf("a report of every suite names suites: %s", data)
			}
		}
	}
}

// suitedTiers are storyTiers in suites, as a workflow's verify names them:
// go-test in behavior, integration, which covers go-test, and template in
// integration, and smoke its own; integration and smoke are marked queue.
func suitedTiers() []Tier {
	tiers := queueTiers()
	tiers[0].Suite, tiers[2].Suite, tiers[3].Suite = "behavior", "integration", "integration"
	tiers[2].Covers = []string{"go-test"}
	return tiers
}

// ADR-0312 §2: Verify given the suites a story's next moves need runs the
// steps before the tiers and only the tiers of those suites the branch
// selects, a tier that only a tier of a suite left out covers among them,
// leaves no tier of another suite to the merge queue, and names the suites
// in its report; given nil, as --all and a workflow without verify give it,
// it runs every suite's, as it did before suites, and names none.
func TestVerifyRunsOnlyTheTiersOfTheSuitesItIsGiven(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name         string
		suites       []string
		leaveToQueue bool
		tiers, ran   []string
	}{
		{"behavior alone", []string{"behavior"}, false, []string{"go-test:passed"}, []string{"go test ./internal/x"}},
		{"behavior and smoke, smoke left to the queue", []string{"behavior", "smoke"}, true, []string{"go-test:passed", "smoke:queued"}, []string{"go test ./internal/x"}},
		{"integration, which covers go-test", []string{"integration"}, false, []string{"integration:passed"}, []string{"go test ./..."}},
		{"every suite", nil, false, []string{"go-test:skipped", "integration:passed", "smoke:passed"}, []string{"go test ./...", "smoke.sh"}},
		{"every suite, the queue tiers left to it", nil, true, []string{"go-test:passed", "integration:queued", "smoke:queued"}, []string{"go test ./internal/x"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newVerifyFixture(t)
			f.opts.Tiers, f.opts.Suites, f.opts.LeaveToQueue = suitedTiers(), tc.suites, tc.leaveToQueue
			rep, err := Verify(context.Background(), f.opts)
			if err != nil {
				t.Fatal(err)
			}
			if !rep.Passed || !reflect.DeepEqual(tierStates(rep), tc.tiers) || !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Errorf("passed %v, tiers %v, ran %q; want tiers %v, ran %q", rep.Passed, tierStates(rep), f.proc.ran, tc.tiers, tc.ran)
			}
			if got := states(rep)[:4]; !reflect.DeepEqual(got, []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed"}) {
				t.Errorf("the steps before the tiers %v", got)
			}
			if !reflect.DeepEqual(rep.Suites, tc.suites) {
				t.Errorf("the report names the suites %#v, want %#v", rep.Suites, tc.suites)
			}
		})
	}
}

// ADR-0312 §2, ADR-0229 §5: an ask is answered from the record only when it
// holds a passing verdict at the head for every suite the ask selects tiers
// of: a run of behavior answers a later ask for behavior, but not one for
// integration, nor one for every suite, which runs smoke and reuses the
// rest; the record then answers an ask for every suite, and one for
// behavior with behavior alone.
func TestVerifyAnswersFromTheRecordOnlyForEverySuiteItNeeds(t *testing.T) {
	t.Parallel()
	f := newVerifyFixture(t)
	f.opts.Tiers, f.opts.Suites = suitedTiers(), []string{"behavior"}
	if first, err := Verify(context.Background(), f.opts); err != nil || !first.Passed || first.FromRecord {
		t.Fatalf("the run of behavior %+v, %v", first, err)
	}
	if again := f.verifyAgain(t); !again.FromRecord || !reflect.DeepEqual(again.Suites, []string{"behavior"}) || len(f.proc.ran) != 0 {
		t.Errorf("behavior again %+v ran %q; want it from the record, naming behavior", again, f.proc.ran)
	}
	f.opts.Suites = []string{"integration"}
	if rep := f.verifyAgain(t); rep.FromRecord || !reflect.DeepEqual(f.proc.ran, []string{"go test ./..."}) {
		t.Errorf("integration %+v ran %q; want integration run, not answered from behavior's record", rep, f.proc.ran)
	}
	f.opts.Suites = nil
	every := f.verifyAgain(t)
	if every.FromRecord || !reflect.DeepEqual(f.proc.ran, []string{"smoke.sh"}) {
		t.Errorf("every suite %+v ran %q; want smoke run, which no run recorded, and the rest reused", every, f.proc.ran)
	}
	if rep, ok, err := Recorded(f.opts); err != nil || !ok || rep.Suites != nil || len(rep.SuiteRuns) != 3 {
		t.Errorf("every suite from the record %+v, %v, %v; want all three suites", rep, ok, err)
	}
	f.opts.Suites = []string{"behavior"}
	rep, ok, err := Recorded(f.opts)
	if err != nil || !ok || !reflect.DeepEqual(rep.Suites, []string{"behavior"}) || len(rep.SuiteRuns) != 1 || rep.SuiteRuns[0].Name != "behavior" {
		t.Errorf("behavior from the record %+v, %v, %v; want behavior alone", rep, ok, err)
	}
}

// ADR-0312 §4: Verify given suites runs the steps before the tiers and then
// only the tiers of the suites, a tier only a left-out suite's tier covers
// among them, as flai verify --all --suite runs them for a state's job, and
// names the suites; with NoStore it stores no last report and no record, so
// the full run before it stays the story's last and the record holds nothing.
func TestVerifyGivenSuitesRunsTheirTiersAndWithNoStoreStoresNothing(t *testing.T) {
	f := newVerifyFixture(t)
	tiers := queueTiers()
	tiers[0].Suite = "behavior"
	tiers[2].Covers = []string{"go-test"}
	f.opts.Tiers = tiers
	before := Report{Story: "S-004", Commit: "aaaa", Passed: true, Steps: []Step{}}
	if err := SaveReport(f.opts.Project, before); err != nil {
		t.Fatal(err)
	}
	f.opts.Suites, f.opts.NoStore = []string{"behavior", "smoke"}, true
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed", "go-test:passed", "smoke:passed"}
	if !rep.Passed || !reflect.DeepEqual(states(rep), want) || !reflect.DeepEqual(f.proc.ran, []string{"go test ./internal/x", "smoke.sh"}) {
		t.Errorf("passed %v, steps %v, ran %q; want steps %v", rep.Passed, states(rep), f.proc.ran, want)
	}
	if !reflect.DeepEqual(rep.Suites, []string{"behavior", "smoke"}) {
		t.Errorf("the report names the suites %q, want behavior and smoke", rep.Suites)
	}
	if last, ok, err := LastReport(f.opts.Project, "S-004"); err != nil || !ok || last.Commit != "aaaa" {
		t.Errorf("the last report is %+v (%v, %v), want the one before, at aaaa", last, ok, err)
	}
	if _, err := os.Stat(RecordPath(f.opts.Project, "S-004", "0123abc")); !os.IsNotExist(err) {
		t.Errorf("a run with NoStore kept a record at its head: %v", err)
	}
	f.opts.NoStore = false
	if _, err := Verify(context.Background(), f.opts); err != nil {
		t.Fatal(err)
	}
	if last, ok, err := LastReport(f.opts.Project, "S-004"); err != nil || !ok || last.Commit != "0123abc" || !reflect.DeepEqual(last.Suites, []string{"behavior", "smoke"}) {
		t.Errorf("without NoStore the last report is %+v (%v, %v), want this run's, naming its suites", last, ok, err)
	}
}

// S-0399: a context that ends during a tier stops Tiers there, with
// the report so far and the context's error; the tiers after it are not
// reached.
func TestVerifyTiersReportsTheContextEnding(t *testing.T) {
	f := newVerifyFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	opts := f.tierOptions(new([]string), new([]string))
	opts.Proc = &cancellingProc{cancel: cancel}
	rep, err := Tiers(ctx, opts)
	if want := []string{"go-test:failed", "integration:not-reached", "smoke:not-reached"}; !errors.Is(err, context.Canceled) || rep.Passed || !reflect.DeepEqual(states(rep), want) {
		t.Errorf("report %v, %v", states(rep), err)
	}
}

// S-0399: a checkout whose HEAD git cannot read is an error with no report.
func TestVerifyTiersRefusesACheckoutGitCannotRead(t *testing.T) {
	f := newVerifyFixture(t)
	delete(f.git.out, "rev-parse HEAD")
	if rep, err := Tiers(context.Background(), f.tierOptions(new([]string), new([]string))); err == nil || !strings.Contains(err.Error(), f.root) || len(rep.Steps) != 0 {
		t.Errorf("report %+v, %v; want an error naming the checkout", rep, err)
	}
}

// I-0221: a branch that changes only a callee package, so that the test of a
// caller package of the same module breaks, fails the close-out at a go-test
// tier that runs {importers}; the same tier running {packages} tests the
// callee alone and passes, as this repository's go-test does by choice, leaving
// the caller to the validating lane (ADR-0411).
func TestVerifyFailsAGoTestTierAtTheCallerTheBranchBreaks(t *testing.T) {
	t.Parallel()
	for _, tool := range []string{"git", "go"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not installed", tool)
		}
	}
	root := t.TempDir()
	runGit(t, root, "init", "-q", "-b", "main")
	runGit(t, root, "config", "user.email", "t@t")
	runGit(t, root, "config", "user.name", "t")
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".gitignore", ".flai-cache/\n")
	writeFile(t, root, "flai/go.mod", "module example.com/m\n\ngo 1.21\n")
	writeFile(t, root, "flai/callee/callee.go", "package callee\n\n// N is a number.\nfunc N() int { return 1 }\n")
	writeFile(t, root, "flai/caller/caller.go", "package caller\n\nimport \"example.com/m/callee\"\n\n// N is callee's number.\nfunc N() int { return callee.N() }\n")
	writeFile(t, root, "flai/caller/caller_test.go", "package caller\n\nimport \"testing\"\n\nfunc TestN(t *testing.T) {\n\tif got := N(); got != 1 {\n\t\tt.Fatalf(\"N() = %d, want 1\", got)\n\t}\n}\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	worktree := repo.WorktreePath("S-004")
	runGit(t, root, "worktree", "add", "-q", "-b", "story/S-004", worktree)
	writeFile(t, worktree, "flai/callee/callee.go", "package callee\n\n// N is a number.\nfunc N() int { return 2 }\n")
	runGit(t, worktree, "commit", "-q", "-am", "S-004's change")

	verify := func(arg string) Report {
		t.Helper()
		rep, err := Verify(context.Background(), StoryOptions{
			Story: "S-004", Project: repo, Base: "main", Git: execx.System{}, Fresh: true,
			Tiers: []Tier{{Name: "go-test", Dir: "flai", Paths: []string{"flai/**/*.go"},
				Command: []string{"go", "test", "-json", "-count=1", arg}, Format: FormatGoTestJSON}},
		})
		if err != nil {
			t.Fatal(err)
		}
		return rep
	}
	rep := verify("{importers}")
	if want := []string{"go-test:failed"}; rep.Passed || rep.StoppedAt != "go-test" || !reflect.DeepEqual(tierStates(rep), want) {
		t.Fatalf("with {importers}, passed %v at %q, tiers %v; want %v: %+v", rep.Passed, rep.StoppedAt, tierStates(rep), want, rep)
	}
	findings := rep.Steps[len(rep.Steps)-1].Findings
	if !slices.ContainsFunc(findings, func(f Finding) bool { return strings.HasPrefix(f.Path, "flai/caller/") }) {
		t.Errorf("with {importers}, findings %+v; want one in flai/caller", findings)
	}
	if rep := verify("{packages}"); !rep.Passed || !reflect.DeepEqual(tierStates(rep), []string{"go-test:passed"}) {
		t.Errorf("with {packages}, passed %v at %q, tiers %v; want it to pass, testing the callee alone", rep.Passed, rep.StoppedAt, tierStates(rep))
	}
}

// touch gives the fixture's item at rel, under wip/kanban, the touches
// entries in its front matter.
func (f *verifyFixture) touch(t *testing.T, rel string, entries ...string) {
	t.Helper()
	p := filepath.Join(f.root, "wip", "kanban", rel)
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	touches := "touches:\n"
	for _, e := range entries {
		touches += "  - " + e + "\n"
	}
	if !strings.Contains(string(data), "\ntags: []\n") {
		t.Fatalf("%s has no tags line", rel)
	}
	if err := os.WriteFile(p, []byte(strings.Replace(string(data), "\ntags: []\n", "\n"+touches+"tags: []\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// whenTiers are queueTiers with integration run in the close-out for what
// touches docs, and smoke for what touches template (ADR-0233).
func whenTiers() []Tier {
	tiers := queueTiers()
	tiers[2].When, tiers[4].When = []string{"docs/**"}, []string{"template/**"}
	return tiers
}

// ADR-0233: with LeaveToQueue, a queue tier whose when matches the story's
// claim, its own touches or an open task's, runs with the rest, its step
// saying why, and one whose when matches nothing is left to the merge queue;
// the run that ran it counts as having run it at the head, and a run of every
// tier at the same head reuses it.
func TestVerifyRunsAQueueTierWhoseWhenMatchesTheStorysClaim(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		item string
	}{
		{"the story's touch", "stories/S-004-four.md"},
		{"an open task's touch", "tasks/T-003-t3.md"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := newVerifyFixture(t)
			f.touch(t, tc.item, "docs/users")
			f.opts.Tiers, f.opts.LeaveToQueue = whenTiers(), true
			rep, err := Verify(context.Background(), f.opts)
			if err != nil {
				t.Fatal(err)
			}
			want := []string{"go-test:passed", "integration:passed", "smoke:queued"}
			if got := tierStates(rep); !rep.Passed || !reflect.DeepEqual(got, want) {
				t.Fatalf("passed %v, tiers %v, want %v; steps %+v", rep.Passed, got, want, rep.Steps)
			}
			if ran := []string{"go test ./internal/x", "go test ./..."}; !reflect.DeepEqual(f.proc.ran, ran) {
				t.Errorf("ran %q, want %q", f.proc.ran, ran)
			}
			if got, want := rep.Steps[5].RanFor, "its when docs/** matches docs/users"; got != want {
				t.Errorf("integration ran for %q, want %q", got, want)
			}
			if got := rep.Steps[4].RanFor + rep.Steps[6].RanFor; got != "" {
				t.Errorf("go-test and smoke ran for %q, want nothing", got)
			}
			if names, _ := QueueTiersNotRun(rep, true, "0123abc", f.opts.Tiers); !reflect.DeepEqual(names, []string{"smoke"}) {
				t.Errorf("tiers not run at the head %q, want smoke alone", names)
			}

			// a run of every tier at the same head reuses integration
			f.opts.LeaveToQueue = false
			f.proc.ran, f.proc.now = nil, f.proc.now.Add(time.Minute)
			all, err := Verify(context.Background(), f.opts)
			if err != nil || !all.Passed {
				t.Fatalf("run of every tier %+v, %v", all, err)
			}
			if all.Fingerprint != rep.Fingerprint {
				t.Errorf("the fingerprint changed with LeaveToQueue: %s, then %s", rep.Fingerprint, all.Fingerprint)
			}
			if got, want := tierStates(all), []string{"go-test:reused", "integration:reused", "smoke:passed"}; !reflect.DeepEqual(got, want) {
				t.Errorf("tiers %v, want %v", got, want)
			}
			if !reflect.DeepEqual(f.proc.ran, []string{"smoke.sh"}) {
				t.Errorf("ran %q, want smoke.sh alone", f.proc.ran)
			}
			if got := all.Steps[5].RanFor; got != "" {
				t.Errorf("integration reused by a run of every tier ran for %q, want nothing", got)
			}
		})
	}
}

// ADR-0233: with LeaveToQueue, a queue tier whose when matches neither the
// story's claim nor a changed path is left to the merge queue, as one with
// no when is, and one whose when matches a changed path runs.
func TestVerifyLeavesAQueueTierWhoseWhenMatchesNothing(t *testing.T) {
	t.Parallel()
	f := newVerifyFixture(t)
	f.touch(t, "stories/S-004-four.md", "design/system")
	f.opts.Tiers, f.opts.LeaveToQueue = whenTiers(), true
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tierStates(rep), []string{"go-test:passed", "integration:queued", "smoke:queued"}; !rep.Passed || !reflect.DeepEqual(got, want) {
		t.Fatalf("passed %v, tiers %v, want %v", rep.Passed, got, want)
	}

	// a new when changes the tiers, and so the fingerprint: nothing is reused
	f.opts.Tiers[2].When = []string{"flai/internal/**"}
	f.proc.ran, f.proc.now = nil, f.proc.now.Add(time.Minute)
	if rep, err = Verify(context.Background(), f.opts); err != nil {
		t.Fatal(err)
	}
	if got, want := tierStates(rep), []string{"go-test:passed", "integration:passed", "smoke:queued"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("tiers %v, want %v", got, want)
	}
	if got, want := rep.Steps[5].RanFor, "its when flai/internal/** matches flai/internal/x/x.go"; got != want {
		t.Errorf("integration ran for %q, want %q", got, want)
	}
}

// passedOf is the FLAI_VERIFY_PASSED a command run with env, added to its
// own, sees: the last one, as exec takes it.
func passedOf(env []string) string {
	got := ""
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, PassedEnv+"="); ok {
			got = v
		}
	}
	return got
}

// toldPassed are the commands the fake ran, each with the
// FLAI_VERIFY_PASSED it ran with.
func toldPassed(p *fakeProc) []string {
	out := make([]string, 0, len(p.ran))
	for i, ran := range p.ran {
		out = append(out, ran+": "+passedOf(p.envs[i]))
	}
	return out
}

// S-0610: a close-out tells its tiers that the check step passed, and the
// tiers before each, and a run that reuses tiers tells the tiers it runs
// that the reused ones passed; so does the merge queue's batch, of the
// tiers that passed earlier in it, with no check step of its own.
func TestVerifyTellsTheTiersTheCheckAndTheTiersThatPassed(t *testing.T) {
	f := newVerifyFixture(t)
	if _, err := Verify(context.Background(), f.opts); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"go test ./internal/x: step:check",
		"go test ./...: step:check go-test",
		"smoke.sh: step:check go-test integration:all",
	}
	if got := toldPassed(f.proc); !reflect.DeepEqual(got, want) {
		t.Errorf("told %q\nwant %q", got, want)
	}

	f = newVerifyFixture(t)
	f.proc.steps["smoke.sh"] = step{stdout: "network down\n", exit: 1, took: time.Second}
	if _, err := Verify(context.Background(), f.opts); err != nil {
		t.Fatal(err)
	}
	f.proc.steps["smoke.sh"] = step{took: time.Second}
	f.proc.ran, f.proc.envs, f.proc.now = nil, nil, f.proc.now.Add(time.Minute)
	rep, err := Verify(context.Background(), f.opts)
	if err != nil || !rep.Passed {
		t.Fatalf("second run %+v, %v", rep, err)
	}
	if got := toldPassed(f.proc); !reflect.DeepEqual(got, []string{"smoke.sh: step:check go-test integration:all"}) {
		t.Errorf("after reusing two tiers, told %q", got)
	}

	f = newVerifyFixture(t)
	var started, ended []string
	if _, err := Tiers(context.Background(), f.tierOptions(&started, &ended)); err != nil {
		t.Fatal(err)
	}
	want = []string{
		"go test ./internal/x: ",
		"go test ./...: go-test",
		"smoke.sh: go-test integration:all",
	}
	if got := toldPassed(f.proc); !reflect.DeepEqual(got, want) {
		t.Errorf("the batch told %q\nwant %q", got, want)
	}
}

// ADR-0291, ADR-0342: the paths main brought in since a report's merge base,
// or its base commit when it recorded none, leave out those under flai's
// folders the branch does not change; a report with neither, and a diff git
// cannot make, are errors.
func TestMainPathsSince(t *testing.T) {
	mainPaths := "wip/kanban/stories/S-0002.md\nwip/agents/S-0001.md\nflai/internal/roles/conditions.go\ndocs/users/flai.md\n" +
		"design/digest/D-0001-a.md\ndesign/analysis/2026-12-07-all.md\ndesign/issues/I-0001-a.md\ndesign/issues/summary.md\ndesign/system/a.md"
	git := &fakeGit{
		out: map[string]string{
			"diff --no-renames --name-only mb main":   mainPaths,
			"diff --no-renames --name-only base main": "flai/a.go",
		},
		err: map[string]error{"diff --no-renames --name-only gone main": errors.New("bad revision")},
	}
	folders := []string{"wip", "design/digest", "design/analysis", "design/issues"}
	rep := Report{Story: "S-0001", MergeBase: "mb", BaseCommit: "base", Paths: []string{"wip/agents/S-0001.md", "design/issues/summary.md", "flai/internal/guard/roles_test.go"}}
	got, err := MainPathsSince(git, "/repo", rep, "main", folders)
	if want := []string{"design/issues/summary.md", "design/system/a.md", "docs/users/flai.md", "flai/internal/roles/conditions.go", "wip/agents/S-0001.md"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("from the merge base: %q, %v; want %q", got, err, want)
	}
	rep.MergeBase = ""
	if got, err := MainPathsSince(git, "/repo", rep, "main", folders); err != nil || !reflect.DeepEqual(got, []string{"flai/a.go"}) {
		t.Errorf("from the base commit: %q, %v; want flai/a.go", got, err)
	}
	rep.BaseCommit, rep.Commit = "", "head"
	git.out["merge-base head main"] = "met\n"
	git.out["diff --no-renames --name-only met main"] = "flai/b.go"
	if got, err := MainPathsSince(git, "/repo", rep, "main", folders); err != nil || !reflect.DeepEqual(got, []string{"flai/b.go"}) {
		t.Errorf("from where its commit and main meet: %q, %v; want flai/b.go", got, err)
	}
	rep.Commit = ""
	if _, err := MainPathsSince(git, "/repo", rep, "main", folders); err == nil || !strings.Contains(err.Error(), "records no merge base") {
		t.Errorf("with none, error %v; want one saying the report records no merge base", err)
	}
	rep.MergeBase = "gone"
	if _, err := MainPathsSince(git, "/repo", rep, "main", folders); err == nil || !strings.Contains(err.Error(), "bad revision") {
		t.Errorf("with a diff git cannot make, error %v; want git's", err)
	}
}

// ADR-0291: the tiers a report ran, passed or reused, that main's new paths
// select are stale, and so is the tier a report ran in place of one they
// select; a tier left to the queue, failed, or skipped ran nothing to be
// stale. I-0229: main reworded flai/internal/roles, and the guard's report had
// run go-test, so go-test is stale.
func TestStaleTiers(t *testing.T) {
	tier := func(name string, state State) Step { return Step{Name: name, Tier: true, State: state} }
	ran := Report{Steps: []Step{
		{Name: StepCheck, State: Passed},
		tier("go-test", Passed), tier("markdown", Passed), tier("integration", Reused), tier("smoke", Passed),
	}}
	fsys := fstest.MapFS{"flai/go.mod": {Data: []byte("module x\n")}, "flai/a.go": {Data: []byte("package x\n")}, "flai/internal/roles/conditions.go": {Data: []byte("package roles\n")}}
	for _, tc := range []struct {
		name  string
		rep   Report
		paths []string
		want  []string
	}{
		{"main brought in nothing", ran, nil, nil},
		{"I-0229: main changed a package", ran, []string{"flai/internal/roles/conditions.go"}, []string{"go-test", "integration", "smoke"}},
		{"main changed only documents", ran, []string{"docs/users/flai.md"}, []string{"markdown", "smoke"}},
		{"a tier left to the queue or failed", Report{Steps: []Step{tier("go-test", Failed), tier("integration", Queued), tier("smoke", Queued)}}, []string{"flai/a.go"}, nil},
		{"a tier main does not select", Report{Steps: []Step{tier("markdown", Passed)}}, []string{"flai/a.go"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := StaleTiers(fsys, storyTiers, tc.rep, tc.paths); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("StaleTiers = %q; want %q", got, tc.want)
			}
		})
	}
	t.Run("the tier that covered one main selects", func(t *testing.T) {
		tiers := []Tier{
			{Name: "vet", Paths: []string{"flai/**/*.go"}, Command: []string{"vet"}},
			{Name: "full", Paths: []string{"flaiover/**"}, Command: []string{"full"}},
		}
		rep := Report{Steps: []Step{{Name: "vet", Tier: true, State: Skipped, CoveredBy: "full"}, tier("full", Passed)}}
		if got := StaleTiers(fstest.MapFS{}, tiers, rep, []string{"flai/a.go"}); !reflect.DeepEqual(got, []string{"full"}) {
			t.Errorf("StaleTiers = %q; want full, which ran in place of vet", got)
		}
	})
}

// hooked sets the fixture's progress hooks to keep what each is told, in
// order, as "started <step>", "started tier <tier>", "ended <step> <state>",
// and "ended tier <tier> <state>".
func (f *verifyFixture) hooked() *[]string {
	var told []string
	f.opts.StepStarted = func(step string) { told = append(told, "started "+step) }
	f.opts.Started = func(tier string) { told = append(told, "started tier "+tier) }
	f.opts.Ended = func(s Step) {
		name := s.Name
		if s.Tier {
			name = "tier " + name
		}
		told = append(told, "ended "+name+" "+string(s.State))
	}
	return &told
}

// S-0804: Verify tells its hooks as each step before the tiers and each tier
// that runs starts and ends, in order, and as each tier that does not run
// ends: a reused tier, one skipped for the tier that covers it, and one left
// to the merge queue, with no start; a step or tier not reached tells
// nothing. SyncOnly tells its two steps.
func TestVerifyTellsItsHooksAsEachStepAndTierStartsAndEnds(t *testing.T) {
	steps := []string{"started rebase", "ended rebase passed", "started sync", "ended sync passed", "started narrative", "ended narrative passed", "started check"}

	f := newVerifyFixture(t)
	f.opts.Tiers, f.opts.LeaveToQueue = queueTiers(), true
	told := f.hooked()
	if rep, err := Verify(context.Background(), f.opts); err != nil || !rep.Passed {
		t.Fatalf("first run %+v, %v", rep, err)
	}
	queued := []string{"ended tier integration queued", "ended tier smoke queued"}
	if want := slices.Concat(steps, []string{"ended check passed", "started tier go-test", "ended tier go-test passed"}, queued); !reflect.DeepEqual(*told, want) {
		t.Errorf("a first run told\n%q\nwant\n%q", *told, want)
	}
	// something uncommitted, so that the record does not answer and the run
	// reuses go-test (ADR-0229)
	f.git.out["status --porcelain --untracked-files=all"] = " M flai/internal/x/x.go"
	*told = nil
	if rep, err := Verify(context.Background(), f.opts); err != nil || !rep.Passed {
		t.Fatalf("second run %+v, %v", rep, err)
	}
	if want := slices.Concat(steps, []string{"ended check passed", "ended tier go-test reused"}, queued); !reflect.DeepEqual(*told, want) {
		t.Errorf("a resumed run told\n%q\nwant\n%q", *told, want)
	}

	f = newVerifyFixture(t)
	f.opts.Tiers = slices.Clone(storyTiers)
	f.opts.Tiers[2].Covers = []string{"go-test"}
	f.editNarrative(t, "\n## Open questions\n", "\n")
	told = f.hooked()
	if rep, err := Verify(context.Background(), f.opts); err != nil || rep.StoppedAt != StepCheck {
		t.Fatalf("a run whose check fails %+v, %v", rep, err)
	}
	if want := slices.Concat(steps, []string{"ended check failed", "ended tier go-test skipped"}); !reflect.DeepEqual(*told, want) {
		t.Errorf("a run whose check fails told\n%q\nwant\n%q", *told, want)
	}

	f = newVerifyFixture(t)
	f.git.out["rev-parse --git-path rebase-merge"] = t.TempDir()
	told = f.hooked()
	if rep, err := SyncOnly(f.opts); err != nil || rep.StoppedAt != StepRebase {
		t.Fatalf("a sync check whose rebase is unfinished %+v, %v", rep, err)
	}
	if want := []string{"started rebase", "ended rebase failed"}; !reflect.DeepEqual(*told, want) {
		t.Errorf("a sync check told %q, want %q", *told, want)
	}
}

// gateTiers are queueTiers with go-test in suite behavior and markdown in
// suite static; integration, template, and smoke are each their own suite.
func gateTiers() []Tier {
	tiers := queueTiers()
	tiers[0].Suite, tiers[1].Suite = "behavior", "static"
	return tiers
}

// needList is a list of suites, as a transition's verify gives it.
func needList(names ...string) *workflow.Suites { return &workflow.Suites{Names: names} }

// ADR-0312 §3: of the tiers main's new paths send back, only those of the
// suites the acceptance needs are stale, and the tier that ran in place of
// one of them; none when it needs none, and StaleTiers' answer under all.
func TestStaleTiersOfKeepsTheNeededSuites(t *testing.T) {
	tier := func(name string, state State) Step { return Step{Name: name, Tier: true, State: state} }
	ran := Report{Steps: []Step{
		{Name: StepCheck, State: Passed},
		tier("go-test", Passed), tier("markdown", Passed), tier("integration", Reused), tier("smoke", Passed),
	}}
	fsys := fstest.MapFS{"flai/go.mod": {Data: []byte("module x\n")}, "flai/internal/roles/conditions.go": {Data: []byte("package roles\n")}}
	paths := []string{"flai/internal/roles/conditions.go"}
	for _, tc := range []struct {
		name string
		need *workflow.Suites
		want []string
	}{
		{"all", &workflow.Suites{All: true}, []string{"go-test", "integration", "smoke"}},
		{"a list that leaves integration's suite out", needList("behavior", "smoke"), []string{"go-test", "smoke"}},
		{"a list whose tiers main does not select", needList("static"), nil},
		{"none needed", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := StaleTiersOf(fsys, gateTiers(), ran, paths, tc.need); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("StaleTiersOf = %q; want %q", got, tc.want)
			}
		})
	}
	t.Run("the tier that covered one of a listed suite", func(t *testing.T) {
		tiers := []Tier{
			{Name: "vet", Suite: "static", Paths: []string{"flai/**/*.go"}, Command: []string{"vet"}},
			{Name: "full", Suite: "behavior", Paths: []string{"flaiover/**"}, Command: []string{"full"}},
		}
		rep := Report{Steps: []Step{{Name: "vet", Tier: true, State: Skipped, CoveredBy: "full"}, tier("full", Passed)}}
		if got := StaleTiersOf(fstest.MapFS{}, tiers, rep, []string{"flai/a.go"}, needList("static")); !reflect.DeepEqual(got, []string{"full"}) {
			t.Errorf("StaleTiersOf = %q; want full, which ran in place of vet", got)
		}
		if got := StaleTiersOf(fstest.MapFS{}, tiers, rep, []string{"flaiover/a.ts"}, needList("static")); got != nil {
			t.Errorf("with only full selected, StaleTiersOf = %q; want none, as behavior is not needed", got)
		}
	})
}

// ADR-0312 §3: QueueTiersNotRunOf names only the queue tiers of the suites
// the acceptance needs, keeps the reasons of no report and one not at head,
// counts a stop only at a step before the tiers or a tier of a listed suite,
// answers nothing when no suite is needed, and QueueTiersNotRun's answer
// under all.
func TestQueueTiersNotRunOfReadsTheNeededSuites(t *testing.T) {
	tier := func(name string, state State) Step { return Step{Name: name, Tier: true, State: state} }
	const head = "0123abcdef0123abcdef"
	report := func(commit, stopped string, steps ...Step) Report {
		check := Step{Name: StepCheck, State: Passed}
		if stopped == StepCheck {
			check.State = Failed
		}
		return Report{Commit: commit, Passed: stopped == "", StoppedAt: stopped, Steps: append([]Step{check}, steps...)}
	}
	leftToQueue := report(head, "", tier("go-test", Passed), tier("integration", Queued), tier("smoke", Queued))
	goTestFailed := report(head, "go-test", tier("go-test", Failed), tier("integration", Queued), tier("smoke", Queued))
	checkFailed := report(head, StepCheck, tier("go-test", NotReached), tier("smoke", Queued))
	for _, tc := range []struct {
		name  string
		rep   Report
		ok    bool
		need  *workflow.Suites
		names []string
		why   string
	}{
		{"none needed, no report", Report{}, false, nil, nil, ""},
		{"none needed, left to the queue", leftToQueue, true, nil, nil, ""},
		{"a list, no report", Report{}, false, needList("behavior"), nil, "no flai verify has run on it"},
		{"a list, at another commit", report("4567def0123", ""), true, needList("behavior"),
			nil, "its last flai verify ran at 4567def, not at its head 0123abc"},
		{"a list without the queue tiers' suites", leftToQueue, true, needList("behavior"), nil, ""},
		{"a list with one queue tier's suite", leftToQueue, true, needList("behavior", "smoke"),
			[]string{"smoke"}, "its last flai verify did not run tier smoke, marked queue"},
		{"a failed tier of a suite not listed", goTestFailed, true, needList("smoke"),
			[]string{"smoke"}, "its last flai verify did not run tier smoke, marked queue"},
		{"a failed tier of a listed suite", goTestFailed, true, needList("behavior"), nil, "its last flai verify stopped at go-test"},
		{"a failed step before the tiers", checkFailed, true, needList("static"), nil, "its last flai verify stopped at check"},
		{"all, a failed tier", goTestFailed, true, &workflow.Suites{All: true},
			[]string{"integration", "smoke"}, "its last flai verify stopped at go-test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			names, why := QueueTiersNotRunOf(tc.rep, tc.ok, head, gateTiers(), tc.need)
			if !reflect.DeepEqual(names, tc.names) || why != tc.why {
				t.Errorf("answered %q, %q; want %q, %q", names, why, tc.names, tc.why)
			}
		})
	}
}

// ADR-0312 §3: the suites an acceptance lists that the last flai verify did
// not select are named, every listed one with no report; none under all or
// nil, after a run of every suite, or for a suite selected whose tiers the
// paths did not select.
func TestSuitesNotRun(t *testing.T) {
	static := Report{Suites: []string{"static"}, SuiteRuns: []verifyrecord.Suite{{Name: "static"}}}
	for _, tc := range []struct {
		name string
		rep  Report
		ok   bool
		need *workflow.Suites
		want []string
	}{
		{"a listed suite the run did not select", static, true, needList("static", "behavior"), []string{"behavior"}},
		{"every listed suite selected", static, true, needList("static"), nil},
		{"no report", Report{}, false, needList("static", "behavior"), []string{"static", "behavior"}},
		{"all", static, true, &workflow.Suites{All: true}, nil},
		{"none needed", static, true, nil, nil},
		{"a run of every suite", Report{}, true, needList("behavior"), nil},
		{"a suite selected with no tier run", Report{Suites: []string{"static", "behavior"}, SuiteRuns: static.SuiteRuns}, true, needList("behavior"), nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := SuitesNotRun(tc.rep, tc.ok, tc.need); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("SuitesNotRun = %q; want %q", got, tc.want)
			}
		})
	}
}

// ADR-0312 §3: the refusal names the story, the suites it did not run, and
// the close-out that runs them.
func TestSuitesNotRunTextNamesTheSuitesAndTheCloseOut(t *testing.T) {
	one := SuitesNotRunText("S-0042", []string{"behavior"})
	for _, want := range []string{"S-0042's last flai verify did not run suite behavior, which its acceptance needs", "flai verify S-0042 --job", "ADR-0312 §3"} {
		if !strings.Contains(one, want) {
			t.Errorf("SuitesNotRunText = %q; want it to say %q", one, want)
		}
	}
	if two := SuitesNotRunText("S-0042", []string{"static", "behavior"}); !strings.Contains(two, "did not run suites static, behavior,") {
		t.Errorf("SuitesNotRunText = %q; want it to name suites static, behavior", two)
	}
}

// whenFixture is verifyFixture in a project whose own workflow file's move
// to review gives when: {integration: ["flai/**"]}, with an integration tier
// that gives no queue and that scripts/integration.sh selects too, as this
// repository's does (I-0429), and whose branch changed the path given.
func whenFixture(t *testing.T, changed string) *verifyFixture {
	t.Helper()
	f := newVerifyFixture(t)
	board := edited(t, toReview, `    verify: {suites: all, severity: warn, when: {integration: ["flai/**"]}}`)
	path := filepath.Join(f.root, "design", "workflows", "board.md")
	if err := os.WriteFile(path, []byte(board), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(f.root)
	if err != nil {
		t.Fatal(err)
	}
	f.opts.Project = repo
	tiers := slices.Clone(storyTiers)
	tiers[2].Paths = []string{"flai/**", "scripts/integration.sh"}
	f.opts.Tiers = tiers
	f.git.out["diff --name-only --diff-filter=d main...HEAD"] = changed
	return f
}

// ADR-0359 §2, I-0429: while the merge queue can batch, the close-out of a
// story that changed flai/x.go runs integration, which the move to review's
// verify names with when flai/**, its step saying why; one that changed only
// scripts/integration.sh leaves integration to the batch, queued, its note
// saying why, and passes without it. While the queue cannot batch, it runs
// integration for either. The tiers given are not changed.
func TestVerifyRunsASuiteVerifysWhenNamesOnlyForAStoryItMatches(t *testing.T) {
	t.Parallel()
	f := whenFixture(t, "flai/internal/x/x.go")
	f.opts.LeaveToQueue = true
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tierStates(rep), []string{"go-test:passed", "integration:passed", "smoke:passed"}; !rep.Passed || !reflect.DeepEqual(got, want) {
		t.Fatalf("flai/x.go: passed %v, tiers %v, want %v; steps %+v", rep.Passed, got, want, rep.Steps)
	}
	if got, want := rep.Steps[5].RanFor, "its when flai/** matches flai/internal/x/x.go"; got != want {
		t.Errorf("flai/x.go: integration ran for %q, want %q", got, want)
	}
	if f.opts.Tiers[2].Queue || f.opts.Tiers[2].When != nil {
		t.Errorf("the tiers given were changed: %+v", f.opts.Tiers[2])
	}

	f = whenFixture(t, "scripts/integration.sh")
	f.opts.LeaveToQueue = true
	if rep, err = Verify(context.Background(), f.opts); err != nil {
		t.Fatal(err)
	}
	if got, want := tierStates(rep), []string{"smoke:passed", "integration:queued"}; !rep.Passed || !reflect.DeepEqual(got, want) {
		t.Fatalf("scripts/integration.sh: passed %v, tiers %v, want %v; steps %+v", rep.Passed, got, want, rep.Steps)
	}
	queued := rep.Steps[len(rep.Steps)-1]
	if want := "its when flai/** matches neither the story's claim nor a path its branch changed"; queued.Note != want || queued.RanFor != "" {
		t.Errorf("queued integration %+v, want the note %q", queued, want)
	}
	if !slices.Equal(f.proc.ran, []string{"smoke.sh"}) {
		t.Errorf("ran %q, want smoke.sh alone", f.proc.ran)
	}
	i := slices.IndexFunc(rep.SuiteRuns, func(s verifyrecord.Suite) bool { return s.Name == "integration" })
	if i < 0 || len(rep.SuiteRuns[i].Tiers) != 1 || rep.SuiteRuns[i].Tiers[0].State != verifyrecord.Queued {
		t.Errorf("suite runs %+v, want integration recorded queued", rep.SuiteRuns)
	}

	// the queue cannot batch: integration runs, and the report says why
	f = whenFixture(t, "scripts/integration.sh")
	f.opts.QueueOff = "the queue is off"
	if rep, err = Verify(context.Background(), f.opts); err != nil {
		t.Fatal(err)
	}
	if got, want := tierStates(rep), []string{"integration:passed", "smoke:passed"}; !rep.Passed || !reflect.DeepEqual(got, want) {
		t.Fatalf("queue off: passed %v, tiers %v, want %v", rep.Passed, got, want)
	}
	if want := "tier integration ran here, not left to the merge queue: the queue is off"; rep.QueueOff != want {
		t.Errorf("queue off: queue_off %q, want %q", rep.QueueOff, want)
	}
}

// A workflow file that gives no when leaves the tiers as given: a tier that
// gives no queue runs whatever the story changed (ADR-0359 §5).
func TestVerifyWithoutWhenRunsTheTiersAsGiven(t *testing.T) {
	t.Parallel()
	f := whenFixture(t, "scripts/integration.sh")
	if err := os.WriteFile(filepath.Join(f.root, "design", "workflows", "board.md"), []byte(baselineBoard(t)), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(f.root)
	if err != nil {
		t.Fatal(err)
	}
	f.opts.Project, f.opts.LeaveToQueue = repo, true
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tierStates(rep), []string{"integration:passed", "smoke:passed"}; !rep.Passed || !reflect.DeepEqual(got, want) {
		t.Fatalf("passed %v, tiers %v, want %v", rep.Passed, got, want)
	}
}

// S-1027: RebaseCheck answers the rebased rule as the rebase and sync steps
// judge the branch: an unfinished rebase in the story's worktree, or a
// commit of main that changes code, stops the move, naming it; main's
// commits that change only flai's folders the branch does not change, and a
// branch that contains main, do not; a story with no worktree or no branch
// passes; and with no git there is no check.
func TestRebaseCheckJudgesTheBranchAsTheSyncStepDoes(t *testing.T) {
	for _, tc := range []struct {
		name, diff, commits, status    string
		rebasing, noWorktree, noBranch bool
		want                           string
	}{
		{name: "main gained code", diff: "flai/a.go\nwip/kanban/board.md", commits: "a1a1a1a",
			want: "the branch does not contain main, 1 commit behind it, which changes paths outside " + flaiFoldersText + ": flai/a.go"},
		{name: "main gained only wip paths", diff: "wip/kanban/board.md", commits: "b2b2b2b\na1a1a1a"},
		{name: "main gained a wip path the branch changes too", diff: "wip/agents/S-004.md", commits: "a1a1a1a", status: "M wip/agents/S-004.md",
			want: "the branch does not contain main, 1 commit behind it, which changes paths under " + flaiFoldersText + " the branch changes too: wip/agents/S-004.md"},
		{name: "a rebase is unfinished", rebasing: true, want: "a rebase is unfinished in its worktree .flai-cache/worktrees/S-004"},
		{name: "the branch contains main"},
		{name: "no worktree", noWorktree: true, diff: "flai/a.go", commits: "a1a1a1a"},
		{name: "no branch", noBranch: true, diff: "flai/a.go", commits: "a1a1a1a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFixture(t)
			wt := f.opts.Project.WorktreePath("S-004")
			if !tc.noWorktree {
				if err := os.MkdirAll(wt, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if tc.rebasing {
				if err := os.MkdirAll(filepath.Join(wt, ".git", "rebase-merge"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if !tc.noBranch {
				f.git.out["rev-parse --verify --quiet refs/heads/story/S-004"] = ""
			}
			f.git.out["rev-parse --abbrev-ref HEAD"] = "main"
			f.git.out["diff --no-renames --name-only HEAD...main"] = tc.diff
			f.git.out["rev-list --abbrev-commit HEAD..main"] = tc.commits
			f.git.out["status --porcelain --untracked-files=all"] = tc.status
			got, err := RebaseCheck(f.git, f.opts.Project)("S-004")
			if err != nil || got != tc.want {
				t.Errorf("RebaseCheck = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
	t.Run("a main branch git cannot name is an error", func(t *testing.T) {
		f := newVerifyFixture(t)
		if err := os.MkdirAll(f.opts.Project.WorktreePath("S-004"), 0o755); err != nil {
			t.Fatal(err)
		}
		f.git.out["rev-parse --verify --quiet refs/heads/story/S-004"] = ""
		if _, err := RebaseCheck(f.git, f.opts.Project)("S-004"); err == nil || !strings.Contains(err.Error(), "find the main branch its branch must contain") {
			t.Errorf("RebaseCheck's error = %v, want one saying the main branch was not found", err)
		}
	})
	if RebaseCheck(nil, newVerifyFixture(t).opts.Project) != nil {
		t.Error("RebaseCheck with no git is a check, want none")
	}
}

// S-1027: against real git, the story's branch is refused while main has a
// code commit it lacks and while a rebase onto it stops unfinished, passes
// while main gains only wip/ paths, and passes once it has rebased.
func TestRebaseCheckOnARealBranch(t *testing.T) {
	f := newRebaseFixture(t)
	check := RebaseCheck(execx.System{}, f.opts.Project)
	judge := func(want string) {
		t.Helper()
		got, err := check("S-004")
		if err != nil || !strings.HasPrefix(got, want) || (want == "") != (got == "") {
			t.Errorf("RebaseCheck = %q, %v; want %q", got, err, want)
		}
	}
	judge("")
	f.commitOnMain(t, "wip/notes.txt")
	judge("")
	f.commitOnMain(t, "other/notes.txt")
	judge("the branch does not contain main, 2 commits behind it, which change paths outside " + flaiFoldersText + ": other/notes.txt")
	f.rebase(t)
	judge("")
	writeFile(t, f.root, "flai/x.go", "package x // main's\n")
	runGit(t, f.root, "commit", "-q", "-am", "main changes x")
	if _, err := (execx.System{}).Run(f.worktree, "git", "rebase", "-q", "main"); err == nil {
		t.Fatal("the rebase onto main's change of flai/x.go did not stop")
	}
	judge("a rebase is unfinished in its worktree .flai-cache/worktrees/S-004")
}
