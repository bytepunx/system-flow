package verify

import (
	"reflect"
	"strings"
	"testing"
)

// newModuleRebaseFixture is a rebaseFixture whose flai folder is a Go module,
// with a first passing run of S-004 over it, so that what main brings in
// overlaps the branch's change set, flai/x.go, by its Go package as the
// acceptance judges it (ADR-0303). It answers the first run's head.
func newModuleRebaseFixture(t *testing.T) (*rebaseFixture, string) {
	t.Helper()
	f := newRebaseFixture(t)
	writeFile(t, f.root, "flai/go.mod", "module example.com/flai\n")
	runGit(t, f.root, "add", "-A")
	runGit(t, f.root, "commit", "-q", "-m", "flai is a module")
	f.rebase(t)
	first := f.verify(t)
	if !first.Passed || first.Patch == "" || !reflect.DeepEqual(f.proc.ran, []string{"unit flai/x.go", "integration", "smoke"}) {
		t.Fatalf("first run %v, patch %q, ran %q", states(first), first.Patch, f.proc.ran)
	}
	return f, first.Commit
}

// commitFilesOnMain commits files on main in one commit, as an acceptance of
// another story does, each with its contents.
func (f *rebaseFixture) commitFilesOnMain(t *testing.T, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		writeFile(t, f.root, rel, body)
	}
	runGit(t, f.root, "add", "-A")
	runGit(t, f.root, "commit", "-q", "-m", "merge: another story")
}

// notesOf are the notes of the report's tier steps, in order.
func notesOf(rep Report) []string {
	var out []string
	for _, s := range rep.Steps {
		if s.Tier && s.Note != "" {
			out = append(out, s.Note)
		}
	}
	return out
}

// S-0867: a rebase and resolve job's flai verify --record-issues, with
// AsAcceptance, judges the paths main brought in across the rebase as the
// acceptance does. With the branch's own change unchanged, paths that overlap
// nothing it changes send no tier back, so a rebase that changed none of its
// code runs no tier again, though they select every tier; a path that
// overlaps its change set sends back the tiers it selects, and every tier
// after them, as before. Without AsAcceptance, every path main brought in
// counts (ADR-0156 §3); and a changed patch reuses nothing either way.
func TestVerifyAsAcceptanceReusesAcrossARebaseUnlessMainsPathsOverlapTheChangeSet(t *testing.T) {
	every := []string{"unit:passed", "integration:passed", "smoke:passed"}
	ranEvery := []string{"unit flai/x.go", "integration", "smoke"}
	for _, tc := range []struct {
		name         string
		asAcceptance bool
		main         map[string]string
		// branch, when set, commits a second change on the branch first
		branch bool
		want   []string
		ran    []string
		notes  func(first string) []string
	}{
		{name: "main's paths overlap nothing the branch changes", asAcceptance: true,
			main: map[string]string{"flai/y/y.go": "package y\n", "lib/y.txt": "main's\n"},
			want: []string{"unit:reused", "integration:reused", "smoke:reused"},
			notes: func(first string) []string {
				return []string{"reused across the rebase onto main: the branch's own change is the same as at " + first[:7] +
					", and none of the 2 paths main brought in overlaps its change set (ADR-0303)"}
			}},
		{name: "a path of main's in the change set's Go package", asAcceptance: true,
			main: map[string]string{"flai/z.go": "package x\n", "lib/y.txt": "main's\n"},
			want: every, ran: ranEvery,
			notes: func(string) []string {
				return []string{"run again from here: 1 of the 2 paths main brought in since the last run overlap the branch's change set (ADR-0303) and select unit, integration, smoke: flai/z.go"}
			}},
		{name: "without AsAcceptance every path main brought in counts",
			main: map[string]string{"flai/y/y.go": "package y\n"},
			want: every, ran: ranEvery,
			notes: func(string) []string {
				return []string{"run again from here: the 1 path main brought in since the last run selects unit, integration, smoke: flai/y/y.go"}
			}},
		{name: "a changed patch", asAcceptance: true, branch: true,
			main: map[string]string{"flai/y/y.go": "package y\n"},
			want: every, ran: ranEvery,
			notes: func(string) []string { return nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, first := newModuleRebaseFixture(t)
			if tc.branch {
				writeFile(t, f.worktree, "flai/x.go", "package x // S-004, again\n")
				runGit(t, f.worktree, "commit", "-q", "-am", "S-004's second change")
			}
			f.commitFilesOnMain(t, tc.main)
			f.rebase(t)
			f.opts.AsAcceptance = tc.asAcceptance
			rep := f.verify(t)
			if !rep.Passed || rep.FromRecord || !reflect.DeepEqual(tierStates(rep), tc.want) || !reflect.DeepEqual(f.proc.ran, tc.ran) {
				t.Fatalf("steps %v, ran %q; want tiers %v, ran %q", states(rep), f.proc.ran, tc.want, tc.ran)
			}
			if got, want := notesOf(rep), tc.notes(first); !reflect.DeepEqual(got, want) {
				t.Errorf("notes %q, want %q", got, want)
			}
		})
	}
}

// ADR-0330: AsAcceptance changes only what a full run reuses across a rebase.
// Its sync step still verifies the branch it has, so a branch that lacks a
// commit of main outside the wip folder stops it, even one the acceptance
// would let through, and no tier runs.
func TestVerifyAsAcceptanceStillStopsAtSyncOnABranchBehindMain(t *testing.T) {
	f, _ := newModuleRebaseFixture(t)
	f.commitFilesOnMain(t, map[string]string{"lib/y.txt": "main's\n"})
	f.opts.AsAcceptance = true
	rep := f.verify(t)
	if rep.Passed || rep.StoppedAt != StepSync || len(f.proc.ran) != 0 || rep.SentBack != "" {
		t.Fatalf("steps %v, ran %q, sent back %q; want a stop at sync and nothing run", states(rep), f.proc.ran, rep.SentBack)
	}
	if msg := rep.Steps[1].Findings[0].Message; !strings.Contains(msg, "outside "+flaiFoldersText+": lib/y.txt; run flai stream sync S-004") {
		t.Errorf("sync's finding %q", msg)
	}
}
