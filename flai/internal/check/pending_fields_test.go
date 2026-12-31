package check

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const (
	fieldsFile = "flai/internal/workitem/front-matter-fields.txt"
	oldFields  = "# The fields.\nitem: id status title\nthread: colour id\n"
	newFields  = "# The fields.\nitem: colour id status title\nthread: colour id\n"
)

// fieldGit answers the git commands of PendingFields: git show of each fields
// file files names by its commit, and for-each-ref of each branch among them
// and among bare, which has no such file; noRefs fails for-each-ref.
type fieldGit struct {
	files  map[string]string
	bare   []string
	noRefs bool
	ran    []string
}

func (g *fieldGit) Run(_, name string, args ...string) (string, error) {
	g.ran = append(g.ran, name+" "+strings.Join(args, " "))
	switch {
	case len(args) == 2 && args[0] == "show":
		if commit, ok := strings.CutSuffix(args[1], ":"+fieldsFile); ok {
			if out, ok := g.files[commit]; ok {
				return out, nil
			}
		}
	case len(args) == 3 && args[0] == "for-each-ref" && !g.noRefs:
		if _, ok := g.files[args[2]]; ok || slices.Contains(g.bare, args[2]) {
			return args[2], nil
		}
		return "", nil
	}
	return "", errors.New("exit status 128")
}

func (g *fieldGit) RunInput(dir, name, _ string, args ...string) (string, error) {
	return g.Run(dir, name, args...)
}

func (g *fieldGit) LookPath(name string) (string, error) { return name, nil }

const (
	epicFile      = "wip/kanban/epics/E-001-epic.md"
	storyFile     = "wip/kanban/stories/S-004-four.md"
	taskFile      = "wip/kanban/tasks/T-003-t3.md"
	cancelledFile = "wip/archive/kanban/stories/S-003-three.md"
	doneFile      = "wip/archive/kanban/stories/S-001-one.md"
	archivedTask  = "wip/archive/kanban/tasks/T-009-t9.md" // a cancelled task of S-003
	flaiProject   = "projects:\n  - name: flai\n    path: flai\n    kind: go\n"
)

// fieldProject is the good fixture, which flai check finds no error in, as a
// project with a flai sub-project, each of files carrying the field colour;
// archivedTask, when it is one of them, is written first.
func fieldProject(t *testing.T, files ...string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../metrics/testdata/good")); err != nil {
		t.Fatal(err)
	}
	edit(t, root, "system-flow.yaml", "  wip: wip\n", "  wip: wip\n"+flaiProject)
	if err := os.MkdirAll(filepath.Join(root, "flai"), 0o755); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(files, archivedTask) {
		task, err := os.ReadFile(filepath.Join(root, taskFile))
		if err != nil {
			t.Fatal(err)
		}
		cancelled := strings.NewReplacer("T-003", "T-009", "S-004", "S-003", "status: in-progress", "status: cancelled", "to: in-progress", "to: cancelled").Replace(string(task))
		if err := os.WriteFile(filepath.Join(root, archivedTask), []byte(cancelled), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range files {
		edit(t, root, f, "tags: []\n", "tags: []\ncolour: blue\n")
	}
	return root
}

// unknownFields runs the check on root with g, scoped to stories, and returns
// the result and its item.unknown-field findings.
func unknownFields(t *testing.T, root string, g execx.Runner, stories ...string) (*Result, []Finding) {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	PendingFields(res, repo, g)
	if len(stories) > 0 {
		if err := ScopeToStories(res, repo, stories, nil); err != nil {
			t.Fatal(err)
		}
	}
	var got []Finding
	for _, f := range res.Findings {
		if f.Rule == ruleUnknownField {
			got = append(got, f)
		}
	}
	return res, got
}

// ADR-0424: an unknown field is advisory where main's flai, or the flai of the
// item's own story's branch, knows it, or where no branch is there to tell and
// the story is being worked or is cancelled; it is an error otherwise.
func TestAnUnknownFieldIsAdvisoryWhereTheProjectsFlaiKnowsIt(t *testing.T) {
	const own, other = "refs/heads/story/S-004", "refs/heads/story/S-009"
	inState := func(state string) func(*testing.T, string) {
		return func(t *testing.T, root string) {
			edit(t, root, storyFile, "status: in-progress\n", "status: "+state+"\n")
		}
	}
	for _, tc := range []struct {
		name  string
		file  string
		files map[string]string
		bare  []string
		// noRefs has git unable to say whether a branch is there.
		noRefs bool
		edit   func(t *testing.T, root string)
		want   string // of the advisory message; "" for an error
	}{
		{name: "main knows an epic's", file: epicFile, files: map[string]string{"HEAD": newFields}, want: "main's flai knows it"},
		{name: "main knows a story's", file: storyFile, files: map[string]string{"HEAD": newFields}, want: "main's flai knows it"},
		{name: "main knows a task's", file: taskFile, files: map[string]string{"HEAD": newFields}, want: "main's flai knows it"},
		{name: "main knows a done story's", file: doneFile, files: map[string]string{"HEAD": newFields}, want: "main's flai knows it"},
		{name: "the story's branch knows it", file: storyFile, files: map[string]string{"HEAD": oldFields, own: newFields}, want: "the flai of story/S-004 knows it"},
		{name: "the branch of the task's story knows it", file: taskFile, files: map[string]string{"HEAD": oldFields, own: newFields}, want: "the flai of story/S-004 knows it"},
		{name: "no branch, the story in progress", file: storyFile, files: map[string]string{"HEAD": oldFields}, want: "this clone has no branch story/S-004"},
		{name: "no branch, the task's story in progress", file: taskFile, files: map[string]string{"HEAD": oldFields}, want: "this clone has no branch story/S-004"},
		{name: "no branch, the story in review", file: storyFile, files: map[string]string{"HEAD": oldFields}, edit: inState("review"), want: "this clone has no branch story/S-004"},
		{name: "a cancelled story, archived, with no branch", file: cancelledFile, files: map[string]string{"HEAD": oldFields}, want: "S-003, which used it, is cancelled"},
		{name: "a cancelled story, its branch without the field", file: cancelledFile, files: map[string]string{"HEAD": oldFields, "refs/heads/story/S-003": oldFields}, want: "S-003, which used it, is cancelled"},
		{name: "a task of a cancelled story", file: taskFile, files: map[string]string{"HEAD": oldFields}, edit: inState("cancelled"), want: "S-004, which used it, is cancelled"},
		{name: "an archived task of a cancelled story, archived, with no branch", file: archivedTask, files: map[string]string{"HEAD": oldFields}, want: "S-003, which used it, is cancelled"},

		{name: "no tree names it", file: storyFile, files: map[string]string{"HEAD": oldFields, own: oldFields}},
		{name: "only another story's branch names it", file: storyFile, files: map[string]string{"HEAD": oldFields, own: oldFields, other: newFields}},
		{name: "only the story's branch names an epic's", file: epicFile, files: map[string]string{"HEAD": oldFields, own: newFields}},
		{name: "a backlog story with no branch", file: storyFile, files: map[string]string{"HEAD": oldFields}, edit: inState("backlog")},
		{name: "a done story", file: doneFile, files: map[string]string{"HEAD": oldFields}},
		{name: "main has no fields file", file: storyFile, files: map[string]string{own: newFields}},
		{name: "main's file has no item line", file: storyFile, files: map[string]string{"HEAD": "thread: colour id\n", own: newFields}},
		{name: "git fails", file: storyFile},
		{name: "git cannot read the branch's file", file: storyFile, files: map[string]string{"HEAD": oldFields}, bare: []string{own}},
		{name: "git cannot say whether the branch is there", file: storyFile, files: map[string]string{"HEAD": oldFields}, noRefs: true},
		{name: "a project with no flai sub-project", file: storyFile, files: map[string]string{"HEAD": newFields, own: newFields}, edit: func(t *testing.T, root string) {
			edit(t, root, "system-flow.yaml", "name: flai\n", "name: other\n")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := fieldProject(t, tc.file)
			if tc.edit != nil {
				tc.edit(t, root)
			}
			before, _ := unknownFields(t, root, &fieldGit{})
			res, got := unknownFields(t, root, &fieldGit{files: tc.files, bare: tc.bare, noRefs: tc.noRefs})
			if len(got) != 1 || got[0].Path != tc.file || !strings.Contains(got[0].Message, `field "colour" is not one this flai knows`) {
				t.Fatalf("findings %+v, want one on %s naming colour", got, tc.file)
			}
			if tc.want == "" {
				if got[0].Level != Error || got[0].advisory || res.Errors != before.Errors || res.Advisory != before.Advisory {
					t.Errorf("%+v with %d errors of %d, want it an error still", got[0], res.Errors, before.Errors)
				}
				return
			}
			if got[0].Level != Warning || !got[0].advisory || !strings.Contains(got[0].Message, tc.want) {
				t.Errorf("%+v, want it advisory saying %q", got[0], tc.want)
			}
			if res.Errors != before.Errors-1 || res.Warnings != before.Warnings+1 || res.Advisory != before.Advisory+1 {
				t.Errorf("counts %d errors, %d warnings, %d advisory; before %d, %d, %d: want one moved", res.Errors, res.Warnings, res.Advisory, before.Errors, before.Warnings, before.Advisory)
			}
		})
	}
}

// A project whose items carry no unknown field costs no git command, and one
// with several on one story reads each commit once.
func TestPendingFieldsReadsGitOnlyForAnUnknownField(t *testing.T) {
	g := &fieldGit{files: map[string]string{"HEAD": oldFields}}
	unknownFields(t, fieldProject(t), g)
	if len(g.ran) != 0 {
		t.Errorf("ran %v with no unknown field", g.ran)
	}
	g = &fieldGit{files: map[string]string{"HEAD": oldFields, "refs/heads/story/S-004": newFields}}
	_, got := unknownFields(t, fieldProject(t, epicFile, storyFile, taskFile), g)
	shows := slices.DeleteFunc(slices.Clone(g.ran), func(c string) bool { return !strings.HasPrefix(c, "git show ") })
	if len(got) != 3 || len(shows) != 2 {
		t.Errorf("%d findings, ran %v; want 3 and each fields file read once", len(got), g.ran)
	}
}

// Threads and issues keep the strict rule, whatever main knows.
func TestPendingFieldsLeavesTheOtherKindsAlone(t *testing.T) {
	res := &Result{Errors: 1, Findings: []Finding{{Level: Error, Rule: "threads.unknown-field", Path: "wip/threads/TH-0001-t.md", field: "colour"}}}
	repo, err := workitem.Open(fieldProject(t))
	if err != nil {
		t.Fatal(err)
	}
	PendingFields(res, repo, &fieldGit{files: map[string]string{"HEAD": newFields}})
	if f := res.Findings[0]; f.Level != Error || f.advisory || res.Errors != 1 {
		t.Errorf("%+v, want the error it was", f)
	}
}

// I-0566: another story's close-out met the field of a story in progress as a
// note and recorded it. A check scoped to another story leaves the advisory
// finding out, and counts it nowhere; the story's own check keeps it, and
// passes; an error on another story's item is a note as before.
func TestAScopedCheckLeavesOutAnotherStorysPendingField(t *testing.T) {
	const own = "refs/heads/story/S-004"
	root := fieldProject(t, storyFile, taskFile)
	knows := &fieldGit{files: map[string]string{"HEAD": oldFields, own: newFields}}
	res, got := unknownFields(t, root, knows, "S-003")
	if len(got) != 0 || res.Errors != 0 {
		t.Errorf("scoped to S-003: %+v, %d errors, want none", got, res.Errors)
	}
	if clean, _ := unknownFields(t, fieldProject(t), knows, "S-003"); res.Warnings != clean.Warnings || res.Advisory != clean.Advisory || res.Outside != clean.Outside {
		t.Errorf("scoped to S-003: %d warnings, %d advisory, %d outside, want %d, %d, %d as without the field", res.Warnings, res.Advisory, res.Outside, clean.Warnings, clean.Advisory, clean.Outside)
	}
	res, got = unknownFields(t, root, knows, "S-004")
	if len(got) != 2 || got[0].Outside || got[1].Outside || !res.OK(true) {
		t.Errorf("scoped to S-004: %+v, passed %v, want both inside and the check passed", got, res.OK(true))
	}
	res, got = unknownFields(t, root, &fieldGit{files: map[string]string{"HEAD": oldFields, own: oldFields}}, "S-003")
	if len(got) != 2 || got[0].Level != Error || !got[0].Outside || !got[1].Outside || !res.OK(true) {
		t.Errorf("scoped to S-003, a field nothing knows: %+v, passed %v, want both notes at error level", got, res.OK(true))
	}
}

// I-0561, against git: a story in progress adds a field on its branch and uses
// it on its own item, which every checkout reads in the main checkout. The
// unscoped check of main, as the merge queue's preflight and the validating
// lane run it, finds no error, from before the branch lands until after.
func TestAStoryUsesTheFieldItsBranchAdds(t *testing.T) {
	if testing.Short() {
		t.Skip("runs git")
	}
	gittest.Identity(t, "T", "t@example.com")
	root := fieldProject(t)
	git := func(args ...string) {
		t.Helper()
		if out, err := (execx.System{}).Run(root, "git", args...); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	fields := func(data string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(fieldsFile))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	level := func() string {
		t.Helper()
		res, got := unknownFields(t, root, execx.System{})
		if len(got) != 1 {
			t.Fatalf("findings %+v, want one", got)
		}
		if (res.Errors == 0) != (got[0].Level == Warning) {
			t.Errorf("%d errors with %+v", res.Errors, got[0])
		}
		return got[0].Level
	}
	git("init", "--quiet", "--initial-branch=main")
	fields(oldFields)
	git("add", "-A")
	git("commit", "--quiet", "-m", "main")
	git("branch", "story/S-004")
	edit(t, root, storyFile, "tags: []\n", "tags: []\ncolour: blue\n")
	git("commit", "--quiet", "-am", "the item uses the field")
	if got := level(); got != Error {
		t.Errorf("before the branch adds the field: %s, want an error", got)
	}
	git("checkout", "--quiet", "story/S-004")
	fields(newFields)
	git("commit", "--quiet", "-am", "the branch adds the field")
	git("checkout", "--quiet", "main")
	if got := level(); got != Warning {
		t.Errorf("once the branch adds the field: %s, want a warning", got)
	}
	git("merge", "--quiet", "--no-edit", "story/S-004")
	git("branch", "--quiet", "-D", "story/S-004")
	if got := level(); got != Warning {
		t.Errorf("once the branch is merged and gone: %s, want a warning", got)
	}
}
