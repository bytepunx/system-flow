package docedit

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/check"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// newDoc is a document the check has no finding with, and newPath a path the
// fixture lacks, two folders below design/system, which the fixture has.
const (
	newPath = "design/system/drafts/2026/new.md"
	newDoc  = "---\ntitle: New\nupdated: 2026-10-01\nstatus: active\ntopics: [all]\n---\n\n# New\n\nnew text\n"
)

// contents maps every path under the dirs to its content, a folder's or a
// link's to its type, so that a file or folder a save leaves behind shows.
func contents(t *testing.T, dirs ...string) map[string]string {
	t.Helper()
	got := map[string]string{}
	for _, dir := range dirs {
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.Type().IsRegular() {
				got[path] = d.Type().String()
				return nil
			}
			data, err := os.ReadFile(path)
			got[path] = string(data)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return got
}

// unchanged fails t unless the dirs hold what before says they held.
func unchanged(t *testing.T, before map[string]string, dirs ...string) {
	t.Helper()
	after := contents(t, dirs...)
	if maps.Equal(before, after) {
		return
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("%s was left behind", path)
		}
	}
	for path, content := range before {
		if after[path] != content {
			t.Errorf("%s was changed or removed", path)
		}
	}
}

// folders are the folders under root that a save may reach.
func folders(root string) []string {
	return []string{filepath.Join(root, "design"), filepath.Join(root, "docs"), filepath.Join(root, "wip")}
}

// I-0624, ADR-0434: a save with an empty hash creates a document that is
// absent, as it is, and commits that one path, where its folder is there and
// where the folders are to be made, under the design and the docs folder.
func TestSaveCreatesAnAbsentDocument(t *testing.T) {
	for _, path := range []string{"design/system/new.md", newPath, "docs/users/new.md"} {
		t.Run(path, func(t *testing.T) {
			repo, root, wt := project(t)
			git := &fakeGit{branch: "main"}
			res, err := Save(repo, git, path, strings.TrimSuffix(newDoc, "\n"), SaveOptions{Message: "describe the new part", Now: now})
			if err != nil {
				t.Fatal(err)
			}
			if !res.Committed || res.Commit != "abc1234" || res.Unchanged || res.Path != path || res.Hash != Hash(newDoc) || len(res.Warnings) != 0 {
				t.Errorf("result: %+v", res)
			}
			if got := read(t, filepath.Join(root, path)); got != newDoc {
				t.Errorf("the document is created as it is, ending in a newline:\n%s", got)
			}
			absent(t, filepath.Join(wt, path), "a document in the story's worktree")
			joined := strings.Join(git.calls, "\n")
			for _, w := range []string{
				root + ": git add -- " + path,
				root + ": git commit --quiet -m docs: describe the new part -- " + path,
			} {
				if !strings.Contains(joined, w) {
					t.Errorf("git should have run %q; ran:\n%s", w, joined)
				}
			}
			if doc, err := Show(repo, path, ""); err != nil || doc.Hash != res.Hash || doc.Mode != Full {
				t.Errorf("the result's hash is the one the next save gives: %+v %v", doc, err)
			}
		})
	}
}

// ADR-0434: dashboard.autocommit: false leaves the created document
// uncommitted.
func TestSaveCreatesWithoutCommitting(t *testing.T) {
	_, root, _ := project(t)
	mf := filepath.Join(root, "system-flow.yaml")
	put(t, mf, read(t, mf)+"dashboard:\n  autocommit: false\n")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	git := &fakeGit{branch: "main"}
	res, err := Save(repo, git, newPath, newDoc, SaveOptions{Now: now})
	if err != nil {
		t.Fatal(err)
	}
	if res.Committed || committed(git) {
		t.Errorf("nothing is committed: %+v %v", res, git.calls)
	}
	if got := read(t, filepath.Join(root, newPath)); got != newDoc {
		t.Errorf("the document is created:\n%s", got)
	}
}

// ADR-0434: with a story, the document is created in its worktree alone and
// committed on its branch; a worktree off the branch is refused, and leaves
// nothing.
func TestSaveWithAStoryCreatesInItsWorktree(t *testing.T) {
	repo, root, wt := project(t)
	dirs := append(folders(root), filepath.Join(wt, "design"), filepath.Join(wt, "docs"))
	before := contents(t, dirs...)
	if _, err := Save(repo, &fakeGit{branch: "main"}, newPath, newDoc, SaveOptions{Story: "S-1", Now: now}); err == nil || !strings.Contains(err.Error(), "its worktree is on main, not story/S-0001") {
		t.Errorf("a worktree on another branch is refused: %v", err)
	}
	unchanged(t, before, dirs...)

	git := &fakeGit{branch: "story/S-0001"}
	if _, err := Save(repo, git, newPath, newDoc, SaveOptions{Story: "S-1", Now: now}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, filepath.Join(wt, newPath)); got != newDoc {
		t.Errorf("the document is created in the worktree:\n%s", got)
	}
	absent(t, filepath.Join(root, "design/system/drafts"), "a folder on the main checkout")
	if w := wt + ": git commit --quiet -m docs: [S-0001] edit " + newPath + " -- " + newPath; !strings.Contains(strings.Join(git.calls, "\n"), w) {
		t.Errorf("git should have run %q; ran:\n%v", w, git.calls)
	}
}

// ADR-0434: an empty hash on a document that exists is a conflict with its
// current content and hash, and overwrites and commits nothing.
func TestSaveRefusesAnEmptyHashOnADocumentThatExists(t *testing.T) {
	repo, root, _ := project(t)
	before := contents(t, folders(root)...)
	git := &fakeGit{branch: "main"}
	_, err := Save(repo, git, planPath, newDoc, SaveOptions{Now: now})
	c, ok := IsConflict(err)
	if !ok {
		t.Fatalf("an empty hash on a document that exists must be a conflict: %v", err)
	}
	if c.Path != planPath || c.Current != mainPlan || c.Hash != Hash(mainPlan) {
		t.Errorf("the conflict carries the current document: %+v", c)
	}
	unchanged(t, before, folders(root)...)
	if committed(git) {
		t.Errorf("nothing is committed: %v", git.calls)
	}
}

// ADR-0434: a create that is refused leaves no file and no folder, and
// commits nothing. What flai refuses by its rules is a *RefusedError, which
// names the command that makes such a file where there is one; a path out of
// reach is a plain error, as for an existing document.
func TestSaveRefusedCreateLeavesNothing(t *testing.T) {
	outside := t.TempDir()
	repo, root, _ := project(t)
	link(t, outside, filepath.Join(root, "docs/away"))
	link(t, filepath.Join(outside, "gone.md"), filepath.Join(root, "design/system/dangling.md"))
	if err := os.MkdirAll(filepath.Join(root, "design/adrs"), 0o755); err != nil {
		t.Fatal(err)
	}
	link(t, filepath.Join(root, "design/adrs"), filepath.Join(root, "design/system/decisions"))
	link(t, root, filepath.Join(root, "docs/top"))
	dirs := append(folders(root), outside)
	before := contents(t, dirs...)
	untitled := strings.Replace(newDoc, "title: New\n", "", 1)
	for _, c := range []struct {
		name, path, content, hash string
		refused                   bool
		want                      string
	}{
		{"a finding of the check", newPath, untitled, "", true, "flai check has 1 finding(s)"},
		{"a design document without topics", newPath, strings.Replace(newDoc, "topics: [all]\n", "", 1), "", true, "flai check has 1 finding(s)"},
		{"no front matter", newPath, "# New\n", "", true, "flai check has 1 finding(s)"},
		{"a work item", "wip/kanban/stories/S-0009-new.md", newDoc, "", true, "flai story new"},
		{"a new folder under wip", "wip/notes/new.md", newDoc, "", true, "flai's own commands make the files under wip/"},
		{"a thread", "wip/threads/TH-0001-new.md", newDoc, "", true, "flai thread new"},
		{"a narrative", "wip/agents/S-0001-new.md", newDoc, "", true, "flai stream open"},
		{"an ADR", "design/adrs/0001-new.md", newDoc, "", true, "flai adr new"},
		{"an issue", "design/issues/I-0001-new.md", newDoc, "", true, "flai issue new"},
		{"a digest entry", "design/digest/D-0001-new.md", newDoc, "", true, "flai digest new"},
		{"an ADR by a path to clean", "design/system/../adrs/0001-new.md", newDoc, "", true, "flai adr new"},
		{"the workflow file with no story", "design/workflows/board.md", newDoc, "", true, "changes only on a story's branch"},
		{"a path outside the folders", "src/new.md", newDoc, "", false, "is outside the design, docs, and wip folders"},
		{"a path out of the repository", "../new.md", newDoc, "", false, "is not a markdown path inside the repository"},
		{"a file that is not markdown", "design/system/new.txt", newDoc, "", false, "is not a markdown path inside the repository"},
		{"a folder linked out", "docs/away/drafts/new.md", newDoc, "", false, "leads outside the repository through a link"},
		{"an ADR through a folder link", "design/system/decisions/0001-new.md", newDoc, "", true, "it leads through a link to design/adrs/0001-new.md, and"},
		{"a new folder through a link", "docs/top/src/new.md", newDoc, "", false, "leads through a link to a folder outside the design and docs folders"},
		{"a link that leads nowhere", "design/system/dangling.md", newDoc, "", false, "is a link that leads nowhere"},
		{"a folder that is a file", planPath + "/new.md", newDoc, "", false, "resolve " + planPath + "/new.md"},
		{"a hash on an absent document", newPath, newDoc, Hash(newDoc), false, newPath + " does not exist"},
	} {
		t.Run(c.name, func(t *testing.T) {
			git := &fakeGit{branch: "main"}
			_, err := Save(repo, git, c.path, c.content, SaveOptions{Hash: c.hash, Now: now})
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("want %q, got %v", c.want, err)
			}
			if _, ok := IsRefused(err); ok != c.refused {
				t.Errorf("a *RefusedError: %v, want %v: %v", ok, c.refused, err)
			}
			unchanged(t, before, dirs...)
			if committed(git) {
				t.Errorf("nothing is committed: %v", git.calls)
			}
		})
	}
}

// ADR-0434: the folders a create is refused in are the manifest's, whatever
// it names them.
func TestSaveRefusesACreateInTheManifestsFolders(t *testing.T) {
	root := t.TempDir()
	put(t, filepath.Join(root, "system-flow.yaml"), "version: 1\nname: t\nkey: t\nlayout:\n  design: plans/\n  docs: manual\n  wip: work\n")
	for _, d := range []string{"plans", "manual", "work"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	before := contents(t, root)
	for path, want := range map[string]string{
		"work/kanban/stories/S-0001-new.md": "under work/; make a work item with flai epic new",
		"plans/adrs/0001-new.md":            "under plans/adrs/; record a decision with flai adr new",
		"plans/issues/I-0001-new.md":        "under plans/issues/; record an issue with flai issue new",
		"plans/digest/D-0001-new.md":        "under plans/digest/; write a digest entry with flai digest new",
	} {
		_, err := Save(repo, &fakeGit{}, path, newDoc, SaveOptions{Now: now})
		if r, ok := IsRefused(err); !ok || !strings.Contains(r.Reason, want) {
			t.Errorf("%s: want a refusal with %q, got %v", path, want, err)
		}
	}
	unchanged(t, before, root)
}

// checkWith makes runCheck call then after each check it runs, with the
// check's number from 1, for the length of t.
func checkWith(t *testing.T, then func(call int) error) {
	t.Helper()
	calls := 0
	runCheck = func(repo *workitem.Repo, now time.Time) (*check.Result, error) {
		calls++
		if err := then(calls); err != nil {
			return nil, err
		}
		return check.Run(repo, now)
	}
	t.Cleanup(func() { runCheck = check.Run })
}

// ADR-0434: a document another writer creates after the save found it absent
// is a conflict with that writer's content, which is kept.
func TestSaveKeepsADocumentAnotherWriterMadeMeanwhile(t *testing.T) {
	repo, root, _ := project(t)
	theirs := strings.Replace(newDoc, "new text", "their text", 1)
	checkWith(t, func(call int) error {
		if call == 1 {
			put(t, filepath.Join(root, newPath), theirs)
		}
		return nil
	})
	git := &fakeGit{branch: "main"}
	_, err := Save(repo, git, newPath, newDoc, SaveOptions{Now: now})
	if c, ok := IsConflict(err); !ok || c.Current != theirs || c.Hash != Hash(theirs) {
		t.Fatalf("the other writer's document is a conflict: %v", err)
	}
	if got := read(t, filepath.Join(root, newPath)); got != theirs {
		t.Errorf("the other writer's document is kept:\n%s", got)
	}
	if committed(git) {
		t.Errorf("nothing is committed: %v", git.calls)
	}
}

// ADR-0434: when the check cannot run on the created document, the document
// and its folders are removed again.
func TestSaveRemovesWhatItCreatedWhenTheCheckFails(t *testing.T) {
	repo, root, _ := project(t)
	before := contents(t, folders(root)...)
	broken := errors.New("the check broke")
	checkWith(t, func(call int) error {
		if call == 2 {
			read(t, filepath.Join(root, newPath)) // created by then
			return broken
		}
		return nil
	})
	if _, err := Save(repo, &fakeGit{branch: "main"}, newPath, newDoc, SaveOptions{Now: now}); !errors.Is(err, broken) {
		t.Errorf("the check's own error is returned: %v", err)
	}
	unchanged(t, before, folders(root)...)
}
