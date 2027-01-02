package verify

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newCommitTiers are tiers of two suites: static holds the Go lint and the
// markdown lint, whose command lists the branch's files, and behavior the Go
// tests and the dashboard's, which cover the one test of a document.
var newCommitTiers = []Tier{
	{Name: "lint", Suite: "static", Paths: []string{"flai/**/*.go"}, Command: []string{"lint", "{files}"}},
	{Name: "markdown", Suite: "static", Paths: []string{"**/*.md"}, Command: []string{"lint-md", "{files}"}},
	{Name: "routes", Suite: "behavior", Paths: []string{"design/dashboard.md", "ui/routes/**"}, Command: []string{"routes"}},
	{Name: "go-test", Suite: "behavior", Dir: "flai", Paths: []string{"flai/**"}, Command: []string{"go", "test", "{packages}"}},
	{Name: "ui", Suite: "behavior", AllOnly: true, Paths: []string{"ui/**"}, Command: []string{"ui"}, Covers: []string{"routes"}},
}

// The branch of a newCommitFixture changes a Go file, two dashboard files,
// one of which selects routes, and a document.
const newCommitBranch = "design/a.md\nflai/internal/x/x.go\nui/app.ts\nui/routes/r.ts"

// newCommitFixture is a verifyFixture whose branch changes newCommitBranch,
// with newCommitTiers.
func newCommitFixture(t *testing.T) *verifyFixture {
	t.Helper()
	f := newVerifyFixture(t)
	f.opts.Tiers = newCommitTiers
	f.git.err = map[string]error{}
	f.git.out["diff --name-only --diff-filter=d main...HEAD"] = newCommitBranch
	f.opts.FS = fstest.MapFS{"flai/go.mod": {}, "flai/internal/x/x.go": {}}
	return f
}

// commit gives the branch a new head, to, which descends from each of its
// earlier commits, with what changed since each: from and its paths, one a
// line, in turn.
func (f *verifyFixture) commit(to string, since ...string) {
	f.git.out["rev-parse HEAD"] = to
	for i := 0; i < len(since); i += 2 {
		f.git.out["merge-base --is-ancestor "+since[i]+" "+to] = ""
		f.git.out["diff --no-renames --name-only "+since[i]+" "+to] = since[i+1]
	}
}

// verify runs Verify a minute after the run before, failing the test on an
// error, with what the tiers ran reset first.
func (f *verifyFixture) verify(t *testing.T) Report {
	t.Helper()
	f.proc.ran = nil
	f.proc.now = f.proc.now.Add(time.Minute)
	rep, err := Verify(context.Background(), f.opts)
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

// stepOf is the report's step of that name.
func stepOf(t *testing.T, rep Report, name string) Step {
	t.Helper()
	i := slices.IndexFunc(rep.Steps, func(s Step) bool { return s.Name == name })
	if i < 0 {
		t.Fatalf("no step %s in %v", name, states(rep))
	}
	return rep.Steps[i]
}

// allRan are the tiers of newCommitTiers of a run that reuses none.
var allRan = []string{"lint:passed", "markdown:passed", "routes:skipped", "go-test:passed", "ui:passed"}

// ADR-0415: at a head that descends from the reported commit on the same base
// commit, the tiers the new commits' paths select run again and the rest are
// reused with the time of the run that ran them; the steps before the tiers
// run in every round, and each tier's step says why it ran or did not.
func TestVerifyAfterNewCommitsRunsWhatTheirPathsSelect(t *testing.T) {
	for _, tc := range []struct {
		name string
		// paths are what the new commit changed, and branch the branch's
		// whole change after it, "" when the commit adds none to it
		paths, branch string
		want, ran     []string
		notes         map[string]string
	}{
		{name: "a document", paths: "design/a.md",
			want: []string{"lint:reused", "markdown:passed", "routes:skipped", "go-test:reused", "ui:reused"}, ran: []string{"lint-md design/a.md"},
			notes: map[string]string{
				"lint":     "reused from 0123abc: the 1 path the branch's new commits since changed selects none of the tiers reused",
				"markdown": "run again: 1 path the branch's new commits since 0123abc changed selects it: design/a.md",
			}},
		{name: "a new document, which changes the markdown lint's command", paths: "design/b.md", branch: "design/a.md\ndesign/b.md\nflai/internal/x/x.go\nui/app.ts\nui/routes/r.ts",
			want: []string{"lint:reused", "markdown:passed", "routes:skipped", "go-test:reused", "ui:reused"}, ran: []string{"lint-md design/a.md design/b.md"}},
		{name: "a Go file", paths: "flai/internal/x/x.go",
			want: []string{"lint:passed", "markdown:reused", "routes:skipped", "go-test:passed", "ui:reused"}, ran: []string{"lint flai/internal/x/x.go", "go test ./internal/x"},
			notes: map[string]string{
				"lint":     "run again: 1 path the branch's new commits since 0123abc changed selects it: flai/internal/x/x.go",
				"markdown": "reused from 0123abc: the 1 path the branch's new commits since changed selects none of the tiers reused",
				"go-test":  "run again: 1 path the branch's new commits since 0123abc changed selects it: flai/internal/x/x.go",
			}},
		{name: "a file no tier names", paths: "notes.txt",
			want: []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:reused", "ui:reused"}},
		{name: "no path", paths: "",
			want:  []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:reused", "ui:reused"},
			notes: map[string]string{"lint": "reused from 0123abc: the branch's new commits since changed no path"}},
		{name: "a deleted file, which fills no placeholder", paths: "flai/internal/x/gone.go",
			want: []string{"lint:passed", "markdown:reused", "routes:skipped", "go-test:passed", "ui:reused"}, ran: []string{"lint flai/internal/x/x.go", "go test ./internal/x"}},
		{name: "a file renamed out of a tier's paths", paths: "flai/data.txt\nother/data.txt",
			want: []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:passed", "ui:reused"}, ran: []string{"go test ./internal/x"}},
		{name: "a file renamed into a tier's paths", paths: "a/data.txt\nui/data.txt",
			want: []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:reused", "ui:passed"}, ran: []string{"ui"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCommitFixture(t)
			first := f.verify(t)
			if !first.Passed || !reflect.DeepEqual(tierStates(first), allRan) {
				t.Fatalf("first run %v", states(first))
			}
			f.commit("4567def", "0123abc", tc.paths)
			if tc.branch != "" {
				f.git.out["diff --name-only --diff-filter=d main...HEAD"] = tc.branch
			}
			rep := f.verify(t)
			if !rep.Passed || !reflect.DeepEqual(tierStates(rep), tc.want) || !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Fatalf("tiers %v, ran %q; want %v, %q", tierStates(rep), f.proc.ran, tc.want, tc.ran)
			}
			if got := states(rep)[:4]; !reflect.DeepEqual(got, []string{"rebase:passed", "sync:passed", "narrative:passed", "check:passed"}) {
				t.Errorf("the steps before the tiers are %v, want each run", got)
			}
			for _, s := range rep.Steps {
				if s.State == Reused && (s.ReusedFrom == nil || !s.ReusedFrom.Equal(first.RanAt) || !s.Carried) {
					t.Errorf("%s reused from %v, carried %v; want the first run's %v, carried", s.Name, s.ReusedFrom, s.Carried, first.RanAt)
				}
				if s.State == Passed && (s.ReusedFrom != nil || s.Carried) {
					t.Errorf("%s ran and says reused from %v, carried %v", s.Name, s.ReusedFrom, s.Carried)
				}
				if want, ok := tc.notes[s.Name]; tc.notes != nil && (ok || s.Tier) && s.Note != want {
					t.Errorf("%s's note %q, want %q", s.Name, s.Note, want)
				}
			}
		})
	}
}

// ADR-0415 §2: a tier reused at one commit is judged at the next against the
// report before it alone, keeps the time of the run that ran it, and runs
// again as soon as the paths since that report select it.
func TestVerifyReusesATierOverSeveralCommits(t *testing.T) {
	f := newCommitFixture(t)
	first := f.verify(t)
	f.commit("c2", "0123abc", "design/a.md")
	second := f.verify(t)
	if got := stepOf(t, second, "go-test"); got.State != Reused || !got.ReusedFrom.Equal(first.RanAt) {
		t.Fatalf("at the second commit go-test is %+v", got)
	}
	// the third commit changes the dashboard: go-test, reused at the second,
	// is reused again from the first run, and markdown from the second
	f.commit("c3", "c2", "ui/app.ts")
	third := f.verify(t)
	if want := []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:reused", "ui:passed"}; !reflect.DeepEqual(tierStates(third), want) || !reflect.DeepEqual(f.proc.ran, []string{"ui"}) {
		t.Fatalf("at the third commit %v, ran %q; want %v", tierStates(third), f.proc.ran, want)
	}
	if got := stepOf(t, third, "go-test"); !got.ReusedFrom.Equal(first.RanAt) {
		t.Errorf("go-test reused from %v, want the first run's %v", got.ReusedFrom, first.RanAt)
	}
	if got := stepOf(t, third, "markdown"); !got.ReusedFrom.Equal(second.RanAt) {
		t.Errorf("markdown reused from %v, want the second run's %v", got.ReusedFrom, second.RanAt)
	}
	// a fourth changes Go: go-test, reused twice, runs
	f.commit("c4", "c3", "flai/internal/x/x.go")
	fourth := f.verify(t)
	if want := []string{"lint:passed", "markdown:reused", "routes:skipped", "go-test:passed", "ui:reused"}; !reflect.DeepEqual(tierStates(fourth), want) {
		t.Errorf("at the fourth commit %v, want %v", tierStates(fourth), want)
	}
}

// ADR-0415 §1: where the rule does not apply ADR-0156 and ADR-0342 decide as
// before, and here, with another patch, they reuse nothing.
func TestVerifyAfterNewCommitsReusesNothingWhereTheRuleDoesNotApply(t *testing.T) {
	record := func(change func(*verifyrecord.Suite)) func(*testing.T, *verifyFixture) {
		return func(t *testing.T, f *verifyFixture) {
			last, _, err := LastReport(f.opts.Project, "S-004")
			if err != nil {
				t.Fatal(err)
			}
			for i := range last.SuiteRuns {
				change(&last.SuiteRuns[i])
			}
			if err := SaveReport(f.opts.Project, last); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, tc := range []struct {
		name string
		// before changes the fixture ahead of the first run, and after once
		// the commit is made
		before, after func(t *testing.T, f *verifyFixture)
	}{
		{name: "the head does not descend from the reported commit, as after an amend or a rebase", after: func(_ *testing.T, f *verifyFixture) {
			f.git.err["merge-base --is-ancestor 0123abc 4567def"] = errors.New("exit status 1")
		}},
		{name: "another base commit", after: func(_ *testing.T, f *verifyFixture) {
			f.git.out["rev-parse --verify --quiet main^{commit}"] = "9abcdef"
		}},
		{name: "another main branch", after: record(func(s *verifyrecord.Suite) { s.Base = "trunk" })},
		{name: "something uncommitted now", after: func(_ *testing.T, f *verifyFixture) {
			f.git.out["status --porcelain --untracked-files=all"] = "?? scratch.txt"
		}},
		{name: "something uncommitted in the reported run", before: func(_ *testing.T, f *verifyFixture) {
			f.git.out["status --porcelain --untracked-files=all"] = "?? scratch.txt"
		}, after: func(_ *testing.T, f *verifyFixture) {
			f.git.out["status --porcelain --untracked-files=all"] = ""
		}},
		{name: "a tier declared otherwise", after: func(_ *testing.T, f *verifyFixture) {
			f.opts.Tiers = slices.Clone(newCommitTiers)
			f.opts.Tiers[0].Format = "plain"
		}},
		{name: "an entry without the hash of the declared tiers", after: record(func(s *verifyrecord.Suite) { s.Declared = "" })},
		{name: "a diff git cannot make", after: func(_ *testing.T, f *verifyFixture) {
			f.git.err["diff --no-renames --name-only 0123abc 4567def"] = errors.New("bad object")
		}},
		{name: "fresh", after: func(_ *testing.T, f *verifyFixture) { f.opts.Fresh = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCommitFixture(t)
			if tc.before != nil {
				tc.before(t, f)
			}
			if first := f.verify(t); !first.Passed {
				t.Fatalf("first run %v", states(first))
			}
			f.commit("4567def", "0123abc", "design/a.md")
			tc.after(t, f)
			rep := f.verify(t)
			if !reflect.DeepEqual(tierStates(rep), allRan) || len(f.proc.ran) != 4 {
				t.Errorf("tiers %v, ran %q; want every tier run", tierStates(rep), f.proc.ran)
			}
		})
	}
}

// ADR-0415 §2: a tier that gives no paths may depend on any file, so it runs
// again after any change, and is reused when no path changed.
func TestVerifyAfterNewCommitsRunsATierWithoutPathsAfterAnyChange(t *testing.T) {
	f := newCommitFixture(t)
	f.opts.Tiers = append(slices.Clone(newCommitTiers), Tier{Name: "licences", Suite: "behavior", AllOnly: true, Command: []string{"licences"}})
	if first := f.verify(t); stepOf(t, first, "licences").State != Passed {
		t.Fatalf("first run %v", states(first))
	}
	f.commit("c2", "0123abc", "other/notes.txt")
	rep := f.verify(t)
	if s := stepOf(t, rep, "licences"); s.State != Passed || stepOf(t, rep, "go-test").State != Reused {
		t.Errorf("tiers %v, want licences run and go-test reused", tierStates(rep))
	}
	f.commit("c3", "c2", "")
	if s := stepOf(t, f.verify(t), "licences"); s.State != Reused {
		t.Errorf("after a commit that changed no path, licences is %s, want it reused", s.State)
	}
}

// ADR-0415 §1: a tier that passed over something uncommitted did not pass on
// its commit. A run at the same head with the change discarded reuses it as
// before, but no run after a new commit does, until it runs clean.
func TestVerifyCarriesNoTierThatPassedOverAnUncommittedChange(t *testing.T) {
	f := newCommitFixture(t)
	f.git.out["status --porcelain --untracked-files=all"] = " M flai/internal/x/x.go"
	f.verify(t)
	f.git.out["status --porcelain --untracked-files=all"] = ""
	if again := f.verify(t); !again.Clean || stepOf(t, again, "go-test").State != Reused {
		t.Fatalf("at the same head, clean %v, tiers %v; want them reused as before", again.Clean, tierStates(again))
	}
	f.commit("c2", "0123abc", "design/a.md")
	if rep := f.verify(t); !reflect.DeepEqual(tierStates(rep), allRan) {
		t.Fatalf("after a commit, tiers %v, want every tier run", tierStates(rep))
	}
	f.commit("c3", "c2", "design/a.md")
	if rep := f.verify(t); stepOf(t, rep, "go-test").State != Reused {
		t.Errorf("after a clean run, tiers %v, want go-test reused", tierStates(rep))
	}
}

// A rebase onto another base commit is judged by the patch id and by main's
// new paths, as before ADR-0415, though the reported commit happens to be an
// ancestor.
func TestVerifyAfterARebaseIsJudgedByThePatchId(t *testing.T) {
	f := newCommitFixture(t)
	diff := "diff --git a/x b/x"
	f.git.out["merge-base HEAD main"] = "mb1"
	f.git.out[patchDiff("mb1")] = diff
	f.git.out["patch-id --stable"] = "p1 0123abc"
	if first := f.verify(t); !first.Passed || first.Patch != "p1" {
		t.Fatalf("first run %+v", first)
	}
	f.commit("4567def", "0123abc", "flai/internal/x/x.go")
	f.git.out["rev-parse --verify --quiet main^{commit}"] = "9abcdef"
	f.git.out["merge-base HEAD main"] = "mb2"
	f.git.out[patchDiff("mb2")] = diff
	f.git.out["patch-id --stable"] = "p1 4567def"
	f.git.out["diff --no-renames --name-only mb1 mb2"] = "ui/b.ts"
	rep := f.verify(t)
	if want := []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:reused", "ui:passed"}; !reflect.DeepEqual(tierStates(rep), want) {
		t.Fatalf("tiers %v, want %v", tierStates(rep), want)
	}
	if s := stepOf(t, rep, "lint"); s.Carried || !strings.HasPrefix(s.Note, "reused across the rebase onto main") {
		t.Errorf("lint %+v, want it reused across the rebase and not carried", s)
	}
}

// ADR-0415 §2: a tier the entry shows failed, not reached, or left to the
// merge queue runs, though the new commits do not select it.
func TestVerifyAfterNewCommitsRunsWhatTheReportDidNotPass(t *testing.T) {
	t.Run("failed and not reached", func(t *testing.T) {
		f := newCommitFixture(t)
		f.proc.steps["go"] = step{exit: 1}
		if first := f.verify(t); first.StoppedAt != "go-test" || stepOf(t, first, "ui").State != NotReached {
			t.Fatalf("first run %v", states(first))
		}
		f.proc.steps["go"] = step{}
		f.commit("4567def", "0123abc", "design/a.md")
		rep := f.verify(t)
		if want := []string{"lint:reused", "markdown:passed", "routes:skipped", "go-test:passed", "ui:passed"}; !reflect.DeepEqual(tierStates(rep), want) {
			t.Errorf("tiers %v, want %v", tierStates(rep), want)
		}
		if note := stepOf(t, rep, "go-test").Note; note != "" {
			t.Errorf("go-test, which no new path selects, says %q", note)
		}
	})
	t.Run("left to the merge queue", func(t *testing.T) {
		f := newCommitFixture(t)
		f.opts.Tiers = append(slices.Clone(newCommitTiers), Tier{Name: "batch", Suite: "behavior", AllOnly: true, Queue: true, Command: []string{"batch"}})
		f.opts.LeaveToQueue = true
		if first := f.verify(t); !first.Passed || stepOf(t, first, "batch").State != Queued {
			t.Fatalf("first run %v", states(first))
		}
		f.opts.LeaveToQueue = false
		f.commit("4567def", "0123abc", "design/a.md")
		rep := f.verify(t)
		if s := stepOf(t, rep, "batch"); s.State != Passed || stepOf(t, rep, "go-test").State != Reused {
			t.Errorf("tiers %v, want batch run and go-test reused", tierStates(rep))
		}
	})
}

// ADR-0415 §5: a commit that selects a tier for the first time runs it, and
// leaves the suite's other tiers reused.
func TestVerifyAfterNewCommitsRunsATierSelectedForTheFirstTime(t *testing.T) {
	f := newCommitFixture(t)
	f.git.out["diff --name-only --diff-filter=d main...HEAD"] = "flai/internal/x/x.go"
	if first := f.verify(t); !reflect.DeepEqual(tierStates(first), []string{"lint:passed", "go-test:passed"}) {
		t.Fatalf("first run %v", states(first))
	}
	f.commit("4567def", "0123abc", "design/a.md")
	f.git.out["diff --name-only --diff-filter=d main...HEAD"] = "design/a.md\nflai/internal/x/x.go"
	rep := f.verify(t)
	if want := []string{"lint:reused", "markdown:passed", "go-test:reused"}; !reflect.DeepEqual(tierStates(rep), want) {
		t.Errorf("tiers %v, want %v", tierStates(rep), want)
	}
	if got, want := stepOf(t, rep, "markdown").Note, "run: 1 path the branch's new commits since 0123abc changed selects it: design/a.md"; got != want {
		t.Errorf("the note of a tier run for the first time is %q, want %q", got, want)
	}
}

// Each suite is judged against its own entry's commit: a run that stopped
// before a suite's tiers leaves its entry, of an earlier commit, in place, a
// tier skipped for one not reached among them.
func TestVerifyAfterARunThatStoppedEarlyJudgesEachSuiteByItsEntry(t *testing.T) {
	f := newCommitFixture(t)
	first := f.verify(t)
	f.commit("c2", "0123abc", "design/a.md")
	f.proc.steps["lint-md"] = step{exit: 1}
	if second := f.verify(t); second.StoppedAt != "markdown" {
		t.Fatalf("second run %v", states(second))
	}
	f.proc.steps["lint-md"] = step{}
	// c3 changes a document, and since the first commit nothing else changed
	f.commit("c3", "c2", "design/a.md", "0123abc", "design/a.md")
	f.editNarrative(t, "## Next steps", "## Later steps")
	if third := f.verify(t); third.StoppedAt != StepNarrative {
		t.Fatalf("third run %v", states(third))
	}
	f.editNarrative(t, "## Later steps", "## Next steps")
	rep := f.verify(t)
	if want := []string{"lint:reused", "markdown:passed", "routes:skipped", "go-test:reused", "ui:reused"}; !rep.Passed || !reflect.DeepEqual(tierStates(rep), want) {
		t.Fatalf("tiers %v, want %v", tierStates(rep), want)
	}
	for _, name := range []string{"lint", "go-test", "ui"} {
		if s := stepOf(t, rep, name); !s.ReusedFrom.Equal(first.RanAt) {
			t.Errorf("%s reused from %v, want the first run's %v", name, s.ReusedFrom, first.RanAt)
		}
	}
}

// ADR-0415 §4: a covered tier that the new commits select while the tier that
// covers it is not selected runs by itself, and the covering one is reused;
// when the covering one runs, for its own paths or since the report did not
// show it passed, the covered one is skipped.
func TestVerifyAfterNewCommitsRunsACoveredTierByItself(t *testing.T) {
	t.Run("the covered tier alone, then neither, then both", func(t *testing.T) {
		f := newCommitFixture(t)
		first := f.verify(t)
		f.commit("c2", "0123abc", "design/dashboard.md")
		second := f.verify(t)
		if want := []string{"lint:reused", "markdown:passed", "routes:passed", "go-test:reused", "ui:reused"}; !reflect.DeepEqual(tierStates(second), want) || !slices.Contains(f.proc.ran, "routes") || slices.Contains(f.proc.ran, "ui") {
			t.Fatalf("tiers %v, ran %q; want %v", tierStates(second), f.proc.ran, want)
		}
		s := stepOf(t, second, "routes")
		if want := "run by itself: 1 path the branch's new commits since 0123abc changed selects it and not ui, which covers it: design/dashboard.md"; s.Note != want || s.CoveredBy != "" {
			t.Errorf("routes' note %q, covered by %q; want %q", s.Note, s.CoveredBy, want)
		}
		f.commit("c3", "c2", "flai/internal/x/x.go")
		third := f.verify(t)
		if want := []string{"lint:passed", "markdown:reused", "routes:reused", "go-test:passed", "ui:reused"}; !reflect.DeepEqual(tierStates(third), want) {
			t.Fatalf("tiers %v, want %v", tierStates(third), want)
		}
		if r, u := stepOf(t, third, "routes"), stepOf(t, third, "ui"); !r.ReusedFrom.Equal(second.RanAt) || !u.ReusedFrom.Equal(first.RanAt) {
			t.Errorf("routes reused from %v and ui from %v, want %v and %v", r.ReusedFrom, u.ReusedFrom, second.RanAt, first.RanAt)
		}
		// ui runs for its own path, in place of routes, which had run itself
		f.commit("c4", "c3", "ui/app.ts")
		fourth := f.verify(t)
		if want := []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:reused", "ui:passed"}; !reflect.DeepEqual(tierStates(fourth), want) || !reflect.DeepEqual(f.proc.ran, []string{"ui"}) {
			t.Errorf("tiers %v, ran %q; want %v", tierStates(fourth), f.proc.ran, want)
		}
		if s := stepOf(t, fourth, "routes"); s.CoveredBy != "ui" || s.ReusedFrom != nil || s.Carried || s.Note != "" {
			t.Errorf("the skipped routes is %+v", s)
		}
	})
	t.Run("the covered tier fails and stops the run there, and runs again at the same head", func(t *testing.T) {
		f := newCommitFixture(t)
		f.verify(t)
		f.commit("c2", "0123abc", "design/dashboard.md")
		f.proc.steps["routes"] = step{exit: 1}
		want := []string{"lint:reused", "markdown:passed", "routes:failed", "go-test:reused", "ui:reused"}
		rep := f.verify(t)
		if rep.Passed || rep.StoppedAt != "routes" || !reflect.DeepEqual(tierStates(rep), want) {
			t.Fatalf("stopped at %q, tiers %v, want %v", rep.StoppedAt, tierStates(rep), want)
		}
		if note := stepOf(t, rep, "routes").Note; !strings.HasPrefix(note, "run by itself: ") {
			t.Errorf("the failed routes' note is %q", note)
		}
		f.proc.steps["routes"] = step{}
		again := f.verify(t)
		if !again.Passed || !reflect.DeepEqual(f.proc.ran, []string{"routes"}) {
			t.Errorf("again: passed %v, tiers %v, ran %q; want routes run alone", again.Passed, tierStates(again), f.proc.ran)
		}
	})
	t.Run("a run stopped before the tiers leaves the covered tier's own run", func(t *testing.T) {
		f := newCommitFixture(t)
		f.verify(t)
		f.commit("c2", "0123abc", "design/dashboard.md")
		second := f.verify(t)
		f.commit("c3", "c2", "design/a.md")
		f.editNarrative(t, "## Next steps", "## Later steps")
		if third := f.verify(t); third.StoppedAt != StepNarrative || stepOf(t, third, "routes").State != Skipped {
			t.Fatalf("third run %v", states(third))
		}
		f.editNarrative(t, "## Later steps", "## Next steps")
		rep := f.verify(t)
		if s := stepOf(t, rep, "routes"); s.State != Reused || !s.ReusedFrom.Equal(second.RanAt) {
			t.Errorf("routes %+v, want it reused from the second run, %v", s, second.RanAt)
		}
	})
	t.Run("the covering tier's own paths changed", func(t *testing.T) {
		f := newCommitFixture(t)
		f.verify(t)
		f.commit("c2", "0123abc", "ui/routes/r.ts")
		rep := f.verify(t)
		if want := []string{"lint:reused", "markdown:reused", "routes:skipped", "go-test:reused", "ui:passed"}; !reflect.DeepEqual(tierStates(rep), want) {
			t.Errorf("tiers %v, want %v", tierStates(rep), want)
		}
	})
	t.Run("the branch no longer selects the covering tier", func(t *testing.T) {
		f := newCommitFixture(t)
		f.git.out["diff --name-only --diff-filter=d main...HEAD"] = "design/dashboard.md\nui/app.ts"
		if first := f.verify(t); stepOf(t, first, "routes").State != Skipped {
			t.Fatalf("first run %v", states(first))
		}
		f.git.out["diff --name-only --diff-filter=d main...HEAD"] = "design/dashboard.md"
		f.commit("c2", "0123abc", "design/dashboard.md\nui/app.ts")
		s := stepOf(t, f.verify(t), "routes")
		if want := "run: 1 path the branch's new commits since 0123abc changed selects it: design/dashboard.md"; s.State != Passed || s.Note != want {
			t.Errorf("routes is %s with the note %q, want it passed with %q", s.State, s.Note, want)
		}
	})
	t.Run("the covering tier failed", func(t *testing.T) {
		f := newCommitFixture(t)
		f.proc.steps["ui"] = step{exit: 1}
		if first := f.verify(t); first.StoppedAt != "ui" {
			t.Fatalf("first run %v", states(first))
		}
		f.proc.steps["ui"] = step{}
		f.commit("c2", "0123abc", "design/dashboard.md")
		rep := f.verify(t)
		if want := []string{"lint:reused", "markdown:passed", "routes:skipped", "go-test:reused", "ui:passed"}; !reflect.DeepEqual(tierStates(rep), want) {
			t.Errorf("tiers %v, want %v", tierStates(rep), want)
		}
	})
	t.Run("the covering tier was not reached", func(t *testing.T) {
		f := newCommitFixture(t)
		f.proc.steps["go"] = step{exit: 1}
		if first := f.verify(t); stepOf(t, first, "ui").State != NotReached {
			t.Fatalf("first run %v", states(first))
		}
		f.proc.steps["go"] = step{}
		f.commit("c2", "0123abc", "design/dashboard.md")
		rep := f.verify(t)
		if want := []string{"lint:reused", "markdown:passed", "routes:skipped", "go-test:passed", "ui:passed"}; !reflect.DeepEqual(tierStates(rep), want) {
			t.Errorf("tiers %v, want %v", tierStates(rep), want)
		}
	})
}

// S-1089's reason, on this repository's own manifest and for the suites the
// move to review names: a commit of documents alone runs the markdown lint,
// and the one test of the dashboard's design when it changes that, and neither
// the dashboard's whole tests nor the Go tests. No tier's command runs here.
func TestThisRepositorysDocumentsRunNeitherFlaioverNorGoTest(t *testing.T) {
	tiers, err := CheckoutTiers("../../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		// branch is what the branch changes before the commit
		branch, commit string
		ran, reused    []string
	}{
		{"a flaiover branch, a user's guide", "flaiover/src/lib/a.ts", "docs/users/flai.md", []string{"markdown"}, []string{"settings-index", "flaiover"}},
		{"a flaiover branch, a design document", "flaiover/src/routes/+page.svelte", "design/system/workflow.md", []string{"markdown"}, []string{"flaiover"}},
		{"a flaiover branch, the dashboard's design", "flaiover/src/routes/+page.svelte", "design/system/flaiover-dashboard.md", []string{"design-routes", "markdown"}, []string{"flaiover"}},
		{"a flai branch, a user's guide", "flai/internal/x/x.go", "docs/users/flai.md", []string{"markdown"}, []string{"gofmt", "vet", "golangci-lint", "source-size", "settings-index", "go-test"}},
		{"a flai branch, a design document", "flai/internal/x/x.go", "design/system/flai-cli.md", []string{"markdown"}, []string{"gofmt", "vet", "golangci-lint", "source-size", "settings-index", "go-test"}},
		{"a flaiover branch, the shell list", "flaiover/src/lib/a.ts", "docs/operators/index.md", []string{"operator-text", "no-host-commands", "markdown"}, []string{"settings-index", "flaiover"}},
		{"a flai branch, the shell list", "flai/internal/x/x.go", "docs/operators/index.md", []string{"operator-text", "no-host-commands", "markdown"}, []string{"gofmt", "vet", "golangci-lint", "source-size", "settings-index", "go-test"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newCommitFixture(t)
			f.opts.Tiers, f.opts.Suites = tiers, []string{"static", "behavior"}
			f.git.out["diff --name-only --diff-filter=d main...HEAD"] = tc.branch
			first := f.verify(t)
			if !first.Passed {
				t.Fatalf("first run %v", states(first))
			}
			for _, name := range tc.reused {
				if s := stepOf(t, first, name); s.State != Passed {
					t.Fatalf("the first run left %s %s", name, s.State)
				}
			}
			f.commit("4567def", "0123abc", tc.commit)
			f.git.out["diff --name-only --diff-filter=d main...HEAD"] = tc.branch + "\n" + tc.commit
			rep := f.verify(t)
			var ran, reused []string
			for _, s := range rep.Steps {
				switch {
				case s.Tier && s.State == Passed:
					ran = append(ran, s.Name)
				case s.Tier && s.State == Reused:
					reused = append(reused, s.Name)
				}
			}
			if !rep.Passed || !reflect.DeepEqual(ran, tc.ran) || !reflect.DeepEqual(reused, tc.reused) {
				t.Errorf("passed %v, ran %v, reused %v; want ran %v, reused %v", rep.Passed, ran, reused, tc.ran, tc.reused)
			}
		})
	}
}

// inLane gives the fixture's project a workflow file whose state in-progress,
// the story's, runs the behavior suite on entry, as a validating lane runs
// the integration suite.
func (f *verifyFixture) inLane(t *testing.T) {
	t.Helper()
	board := baselineBoard(t)
	at := strings.Index(board, "{name: in-progress")
	if at < 0 {
		t.Fatal("the baseline has no state in-progress")
	}
	end := at + strings.Index(board[at:], "}")
	path := filepath.Join(f.root, "design", "workflows", "board.md")
	if err := os.WriteFile(path, []byte(board[:end]+", runs: {suites: [behavior]}"+board[end:]), 0o644); err != nil {
		t.Fatal(err)
	}
	repo, err := workitem.Open(f.root)
	if err != nil {
		t.Fatal(err)
	}
	if r := repo.Flow().StateRuns("in-progress"); r == nil || r.Suites == nil {
		t.Fatalf("in-progress runs %+v, want the behavior suite", r)
	}
	f.opts.Project = repo
}

// ADR-0415 §6: a run in a state whose entry runs something, as the validating
// lane, takes nothing from a tier passed at an ancestor of the head: not by
// the paths since, and not from a report or a record at the head whose tiers
// were carried there.
func TestVerifyInALaneTakesNoTierPassedAtAnEarlierCommit(t *testing.T) {
	t.Run("the head descends from the report's commit", func(t *testing.T) {
		f := newCommitFixture(t)
		f.verify(t)
		f.commit("4567def", "0123abc", "design/a.md")
		f.inLane(t)
		if rep := f.verify(t); !reflect.DeepEqual(tierStates(rep), allRan) {
			t.Errorf("tiers %v, want every tier run", tierStates(rep))
		}
	})
	t.Run("the report at the head carried tiers", func(t *testing.T) {
		f := newCommitFixture(t)
		f.verify(t)
		f.commit("4567def", "0123abc", "design/a.md")
		second := f.verify(t)
		if again := f.verify(t); !again.FromRecord || !again.RanAt.Equal(second.RanAt) {
			t.Fatalf("outside a lane the record does not answer the verdict: %v", states(again))
		}
		f.inLane(t)
		rep := f.verify(t)
		if want := []string{"lint:passed", "markdown:reused", "routes:skipped", "go-test:passed", "ui:passed"}; rep.FromRecord || !rep.Passed || !reflect.DeepEqual(tierStates(rep), want) {
			t.Errorf("from the record %v, tiers %v; want %v", rep.FromRecord, tierStates(rep), want)
		}
		// they ran at the head now, so the lane's next ask may take them
		if again := f.verify(t); !again.FromRecord {
			t.Errorf("tiers run at the head are not answered from the record: %v", states(again))
		}
	})
	t.Run("the record holds a tier skipped for a carried one of another suite", func(t *testing.T) {
		f := newCommitFixture(t)
		f.opts.Tiers = slices.Clone(newCommitTiers)
		f.opts.Tiers[4].Suite = "browser"
		f.verify(t)
		f.commit("4567def", "0123abc", "design/a.md")
		second := f.verify(t)
		if !stepOf(t, second, "ui").Carried || stepOf(t, second, "routes").State != Skipped {
			t.Fatalf("second run %v", states(second))
		}
		suites := slices.Clone(second.SuiteRuns)
		i := slices.IndexFunc(suites, func(s verifyrecord.Suite) bool { return s.Name == "behavior" })
		// behavior's own tiers as if they had run at the head
		suites[i].Tiers = slices.Clone(suites[i].Tiers)
		for j := range suites[i].Tiers {
			suites[i].Tiers[j].Carried = false
		}
		listed := SelectStory(f.opts.FS, f.opts.Tiers, strings.Split(newCommitBranch, "\n"))
		for _, lane := range []bool{false, true} {
			v := &storyRun{opts: f.opts, stateRuns: lane, commit: suites[i].Commit, base: suites[i].Base, baseCommit: suites[i].BaseCommit}
			if got := v.covers(suites, []string{"behavior"}, listed); got == lane {
				t.Errorf("in a lane %v, the record answers for the suite: %v", lane, got)
			}
		}
	})
	t.Run("the carried tiers were reused again across a rebase", func(t *testing.T) {
		f := newCommitFixture(t)
		diff := "diff --git a/x b/x"
		f.git.out["merge-base HEAD main"], f.git.out[patchDiff("mb1")] = "mb1", diff
		f.git.out["patch-id --stable"] = "p1 0123abc"
		f.verify(t)
		f.commit("4567def", "0123abc", "design/a.md")
		f.verify(t)
		f.git.out["rev-parse HEAD"] = "89abcde"
		f.git.out["rev-parse --verify --quiet main^{commit}"] = "9abcdef"
		f.git.out["merge-base HEAD main"], f.git.out[patchDiff("mb2")] = "mb2", diff
		f.git.out["diff --no-renames --name-only mb1 mb2"] = "other/notes.txt"
		rebased := f.verify(t)
		if s := stepOf(t, rebased, "go-test"); s.State != Reused || !s.Carried {
			t.Fatalf("go-test across the rebase is %+v, want it reused and still carried", s)
		}
		if s := stepOf(t, rebased, "markdown"); s.State != Reused || s.Carried {
			t.Fatalf("markdown across the rebase is %+v, want it reused and not carried", s)
		}
		f.inLane(t)
		if rep, want := f.verify(t), []string{"lint:passed", "markdown:reused", "routes:skipped", "go-test:passed", "ui:passed"}; !reflect.DeepEqual(tierStates(rep), want) {
			t.Errorf("tiers %v, want %v", tierStates(rep), want)
		}
	})
	t.Run("the lane's own suite, by name", func(t *testing.T) {
		f := newCommitFixture(t)
		f.verify(t)
		f.commit("4567def", "0123abc", "design/a.md")
		f.verify(t)
		f.inLane(t)
		f.opts.Suites, f.opts.NoStore = []string{"behavior"}, true
		if rep := f.verify(t); !reflect.DeepEqual(tierStates(rep), []string{"routes:skipped", "go-test:passed", "ui:passed"}) {
			t.Errorf("tiers %v, want the lane's suite run whole", tierStates(rep))
		}
	})
}

// ADR-0415 §6: a run with AsAcceptance decides as before at a head that
// descends from the report's commit: by the patch id, which differs.
func TestVerifyAsAcceptanceDoesNotReuseByTheNewCommits(t *testing.T) {
	f := newCommitFixture(t)
	f.verify(t)
	f.commit("4567def", "0123abc", "design/a.md")
	f.opts.AsAcceptance = true
	if rep := f.verify(t); !reflect.DeepEqual(tierStates(rep), allRan) {
		t.Errorf("tiers %v, want every tier run", tierStates(rep))
	}
}

// ADR-0415 §6: the suites of a lane that a report carried, among those its
// runs names or, when it names all, among every one.
func TestSuitesCarried(t *testing.T) {
	rep := Report{SuiteRuns: []verifyrecord.Suite{
		{Name: "static", Tiers: []verifyrecord.Tier{{Name: "lint", State: verifyrecord.Reused, Carried: true}}},
		{Name: "behavior", Tiers: []verifyrecord.Tier{{Name: "go-test", State: verifyrecord.Passed}}},
		{Name: "integration", Tiers: []verifyrecord.Tier{{Name: "all", State: verifyrecord.Reused, Carried: true}}},
		{Name: "docs", Tiers: []verifyrecord.Tier{{Name: "links", State: verifyrecord.Skipped, CoveredBy: "all"}}},
	}}
	for name, c := range map[string]struct {
		need *workflow.Suites
		want []string
	}{
		"no suites needed": {},
		"every suite":      {need: &workflow.Suites{All: true}, want: []string{"static", "integration", "docs"}},
		"one carried":      {need: &workflow.Suites{Names: []string{"integration", "behavior"}}, want: []string{"integration"}},
		"one covered":      {need: &workflow.Suites{Names: []string{"docs"}}, want: []string{"docs"}},
		"none carried":     {need: &workflow.Suites{Names: []string{"behavior", "absent"}}},
	} {
		if got := SuitesCarried(rep, c.need); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q, want %q", name, got, c.want)
		}
	}
}
