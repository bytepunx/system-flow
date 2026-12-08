package verify

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// behindMainRepo is a real repository whose manifest declares a go-test tier
// for flai's Go files and a markdown tier for every Markdown file, with story
// S-004's worktree, whose branch changed flai/x.go, and the options that
// verify it against main.
func behindMainRepo(t *testing.T) (root, worktree string, repo *workitem.Repo, opts StoryOptions) {
	t.Helper()
	root = realRepo(t)
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(root, "system-flow.yaml"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("tests:\n  - name: go-test\n    command: [go-test, \"{files}\"]\n    paths: [\"flai/**/*.go\"]\n  - name: markdown\n    command: [lint-md, \"{files}\"]\n    paths: [\"**/*.md\"]\n"); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, ".gitignore", ".flai-cache/\n")
	writeFile(t, root, "flai/go.mod", "module example.com/flai\n")
	writeFile(t, root, "flai/x.go", "package x\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "init")
	if repo, err = workitem.Open(root); err != nil {
		t.Fatal(err)
	}
	worktree = repo.WorktreePath("S-004")
	runGit(t, root, "worktree", "add", "-q", "-b", "story/S-004", worktree)
	writeFile(t, worktree, "flai/x.go", "package x // S-004\n")
	runGit(t, worktree, "commit", "-q", "-am", "S-004's change")
	return root, worktree, repo, StoryOptions{Story: "S-004", Project: repo, Base: "main", Git: execx.System{}}
}

// saveBehindMainReport stores a passing report of S-004 at the worktree's
// head over main where the branch left it, which ran both tiers over the
// change set flai/x.go.
func saveBehindMainReport(t *testing.T, repo *workitem.Repo, worktree string) {
	t.Helper()
	rep := Report{
		Story: "S-004", Commit: runGit(t, worktree, "rev-parse", "HEAD"), Base: "main",
		MergeBase: runGit(t, worktree, "merge-base", "HEAD", "main"), Passed: true, Paths: []string{"flai/x.go"},
		Steps: []Step{{Name: "go-test", Tier: true, State: Passed}, {Name: "markdown", Tier: true, State: Passed}},
	}
	if err := SaveReport(repo, rep); err != nil {
		t.Fatal(err)
	}
}

// ADR-0330, I-0398: a rebase and resolve job's last check runs while main
// moves by an acceptance. With AsAcceptance, a main that brought in only
// paths outside the story's change set passes the sync step, its note saying
// main moved and sends nothing back, where without it the step stops; a main
// that brought in a path of the change set's Go package stops it, naming the
// tier it sends back and the path, which the report's SentBack keeps.
func TestSyncOnlyAsAcceptancePassesOverAMainTheAcceptanceWouldLetThrough(t *testing.T) {
	root, worktree, repo, opts := behindMainRepo(t)
	saveBehindMainReport(t, repo, worktree)
	mergeBase := runGit(t, worktree, "merge-base", "HEAD", "main")
	syncOnly := func(t *testing.T, asAcceptance bool) (Report, Step) {
		t.Helper()
		o := opts
		o.AsAcceptance = asAcceptance
		rep, err := SyncOnly(o)
		if err != nil {
			t.Fatal(err)
		}
		return rep, rep.Steps[1]
	}

	// another story is accepted on main, with paths outside the change set
	writeFile(t, root, "design/notes.md", "notes\n")
	writeFile(t, root, "flai/other/y.go", "package other\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "merge: S-0005")
	if rep, s := syncOnly(t, false); rep.Passed || s.State != Failed || !strings.Contains(s.Findings[0].Message, "outside "+flaiFoldersText+": design/notes.md, flai/other/y.go; run flai stream sync S-004") || rep.SentBack != "" {
		t.Errorf("without AsAcceptance, a moved main stops sync: %+v %+v", rep, s)
	}
	want := "main moved by 2 paths since " + mergeBase[:7] + ", none of which sends back a tier its last flai verify ran (ADR-0330)"
	if rep, s := syncOnly(t, true); !rep.Passed || rep.StoppedAt != "" || s.State != Passed || s.Note != want || len(s.Findings) != 0 || rep.SentBack != "" {
		t.Errorf("with AsAcceptance, a main whose paths overlap nothing passes sync with the note %q: %+v %+v", want, rep, s)
	}

	// a story is accepted on main with a file in the change set's package
	writeFile(t, root, "flai/z.go", "package x\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "merge: S-0006")
	rep, s := syncOnly(t, true)
	if rep.Passed || rep.StoppedAt != StepSync || s.State != Failed || rep.SentBack != "sends back go-test for flai/z.go" ||
		!strings.HasSuffix(s.Findings[0].Message, "; run flai stream sync S-004, resolve what it reports, and verify again; it sends back go-test for flai/z.go") {
		t.Errorf("with AsAcceptance, a main whose path overlaps the change set stops sync naming go-test: %+v %+v", rep, s)
	}
	if _, ok, err := LastReport(repo, "S-004"); !ok || err != nil {
		t.Errorf("the last report must stay as it was: %v %v", ok, err)
	}
}

// ADR-0330 §1: the last check never opens unread. With no passing report at
// the worktree's head, a moved main stops the sync step as the acceptance
// cannot judge it.
func TestSyncOnlyAsAcceptanceStopsWithoutAPassingReportAtTheHead(t *testing.T) {
	root, worktree, repo, opts := behindMainRepo(t)
	opts.AsAcceptance = true
	writeFile(t, root, "design/notes.md", "notes\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "merge: S-0005")
	stopsUnjudged := func(name string) {
		t.Helper()
		rep, err := SyncOnly(opts)
		if err != nil {
			t.Fatal(err)
		}
		if s := rep.Steps[1]; rep.Passed || s.State != Failed || rep.SentBack != "" || !strings.Contains(s.Findings[0].Message, "cannot judge it as the acceptance's verify_behind_main does: no flai verify of S-004 passed at its head") {
			t.Errorf("%s: sync must stop, saying why it cannot judge: %+v", name, rep)
		}
	}
	stopsUnjudged("no report")
	saveBehindMainReport(t, repo, worktree)
	writeFile(t, worktree, "flai/x.go", "package x // S-004, again\n")
	runGit(t, worktree, "commit", "-q", "-am", "S-004's second change")
	stopsUnjudged("a report at an older head")
}

// ADR-0330 §2: the acceptance's gate reads the same judgement: the tiers sent
// back, why, how many paths main brought in, and which overlap.
func TestBehindMainNamesTheTiersAndThePathsMainSendsBack(t *testing.T) {
	root, worktree, repo, _ := behindMainRepo(t)
	saveBehindMainReport(t, repo, worktree)
	need := workitem.AcceptSuites(repo.Flow(), workitem.Story)
	if res := BehindMain(execx.System{}, repo, "S-004", need); res.Stale != nil || res.Why != "" || res.Brought != 0 {
		t.Errorf("a main that has not moved sends nothing back: %+v", res)
	}
	writeFile(t, root, "design/notes.md", "notes\n")
	writeFile(t, root, "flai/z.go", "package x\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "merge: S-0006")
	res := BehindMain(execx.System{}, repo, "S-004", need)
	if !slices.Equal(res.Stale, []string{"go-test"}) || res.Main != "main" || res.Brought != 2 || !slices.Equal(res.Overlap, []string{"flai/z.go"}) ||
		!strings.HasSuffix(res.Why, "and 1 of the 2 paths main brought in since overlap its change set and send back go-test, which that verify ran: flai/z.go") {
		t.Errorf("BehindMain %+v", res)
	}
	if res := BehindMain(execx.System{}, repo, "S-004", nil); res.Stale != nil || res.Why != "" {
		t.Errorf("an acceptance that needs no suite sends nothing back: %+v", res)
	}
}

// ADR-0342 §4, I-0444: the acceptance's verify_behind_main leaves out of what
// main brought in the paths under flai's folders the branch does not change,
// so the curator's digest entry sends nothing back, even for a report that
// recorded no change set, for which every path main brought in counts; one
// the branch changes too is kept.
func TestBehindMainLeavesOutMainsPathsUnderFlaiFolders(t *testing.T) {
	root, worktree, repo, _ := behindMainRepo(t)
	saveBehindMainReport(t, repo, worktree)
	need := workitem.AcceptSuites(repo.Flow(), workitem.Story)
	writeFile(t, root, "design/digest/D-0001-a.md", "# D-0001 A fact\n")
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "chore: curate the digest")
	rep, ok, err := LastReport(repo, "S-004")
	if err != nil || !ok {
		t.Fatalf("the last report: %v, %v", ok, err)
	}
	for _, tc := range []struct {
		name    string
		paths   []string
		brought int
		stale   []string
	}{
		{name: "a report with its change set", paths: []string{"flai/x.go"}},
		{name: "a report that recorded no change set"},
		{name: "a report whose branch changes the entry too", paths: []string{"flai/x.go", "design/digest/D-0001-a.md"}, brought: 1, stale: []string{"markdown"}},
	} {
		rep.Paths = tc.paths
		if err := SaveReport(repo, rep); err != nil {
			t.Fatal(err)
		}
		if res := BehindMain(execx.System{}, repo, "S-004", need); !slices.Equal(res.Stale, tc.stale) || res.Brought != tc.brought || (tc.stale == nil && res.Why != "") {
			t.Errorf("%s: BehindMain %+v; want %d paths brought in and %v sent back", tc.name, res, tc.brought, tc.stale)
		}
	}
}
