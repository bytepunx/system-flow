package threads

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// archive moves an item's file to the archive as flai archive does.
func archive(t *testing.T, r *workitem.Repo, it *workitem.Item) {
	t.Helper()
	to := filepath.Join(r.ItemDir(it.Type, true), filepath.Base(it.Path))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(it.Path, to); err != nil {
		t.Fatal(err)
	}
}

// setStatus writes an item's state, its moves not under test here.
func setStatus(t *testing.T, it *workitem.Item, to string) {
	t.Helper()
	doc := readFile(t, it.Path)
	if err := os.WriteFile(it.Path, []byte(strings.Replace(doc, "status: "+it.Status, "status: "+to, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func relPath(t *testing.T, r *workitem.Repo, path string) string {
	t.Helper()
	rel, err := filepath.Rel(r.MainRoot, path)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(rel)
}

func open(on string) NewOptions {
	return NewOptions{Title: "A question", On: on, Author: "curator", Text: "Is it so?", Now: t0.Add(time.Hour)}
}

// S-0929: a thread on a done, cancelled, or archived item is refused, named
// by its ID or its file's path, and the error says where to open it.
func TestAThreadOnAFinishedItemIsRefused(t *testing.T) {
	for _, tc := range []struct {
		name, state string
		finish      func(t *testing.T, r *workitem.Repo, it *workitem.Item)
	}{
		{"done", "done", func(t *testing.T, _ *workitem.Repo, it *workitem.Item) { setStatus(t, it, "done") }},
		{"cancelled", "cancelled", func(t *testing.T, _ *workitem.Repo, it *workitem.Item) { setStatus(t, it, "cancelled") }},
		{"archived", "done and archived", func(t *testing.T, r *workitem.Repo, it *workitem.Item) {
			setStatus(t, it, "done")
			archive(t, r, it)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r, story, task := onItems(t)
			for _, it := range []*workitem.Item{story, task} {
				was := relPath(t, r, it.Path)
				tc.finish(t, r, it)
				now, err := r.Get(it.ID)
				if err != nil {
					t.Fatal(err)
				}
				// the path the file had before it was archived names it still
				for _, on := range []string{it.ID, strings.Replace(it.ID, "-000", "-", 1), relPath(t, r, now.Path), "./" + was} {
					_, err := New(r, open(on))
					var f *FinishedError
					if !errors.As(err, &f) || f.Item != it.ID || f.State != tc.state {
						t.Errorf("on %s: got %v, want the refusal of %s as %s", on, err, it.ID, tc.state)
						continue
					}
					if !strings.Contains(err.Error(), "open it on a document or an open story instead") {
						t.Errorf("on %s: the refusal does not say where to open it: %v", on, err)
					}
				}
			}
			if all, _ := List(r); len(all) != 4 {
				t.Errorf("a refused thread was written: %s", ids(all))
			}
		})
	}
}

// An open item's file path anchors the thread to the item, as its ID does;
// a path that only looks like one does not.
func TestAnItemsFileAnchorsToTheItem(t *testing.T) {
	r, story, _ := onItems(t)
	rel := relPath(t, r, story.Path)
	th, err := New(r, open(rel))
	if err != nil {
		t.Fatal(err)
	}
	if th.Anchor.Item != story.ID || th.Anchor.Path != rel {
		t.Errorf("anchor %+v, want %s and its file", th.Anchor, story.ID)
	}
	doc := "design/system/" + story.ID + "-notes.md"
	if err := os.WriteFile(filepath.Join(r.Root, doc), []byte("# Notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if th, err = New(r, open(doc)); err != nil || th.Anchor.Item != "" {
		t.Errorf("a document named like an item: anchor %+v, %v", th.Anchor, err)
	}
}

// A reply would reopen a resolved thread, so on a finished item it is
// refused; a thread still open there takes replies.
func TestAReplyReopensNoThreadOnAFinishedItem(t *testing.T) {
	r, story, _ := onItems(t)
	setStatus(t, story, "done")
	now := t0.Add(time.Hour)
	var f *FinishedError
	if _, err := Reply(r, "TH-0003", "curator", "One more.", now); !errors.As(err, &f) {
		t.Errorf("a reply on a resolved thread: got %v, want the refusal", err)
	}
	if th, _ := Get(r, "TH-0003"); th.Open() {
		t.Error("the refused reply opened the thread")
	}
	if _, err := Reply(r, "TH-0001", "curator", "Yes.", now); err != nil {
		t.Errorf("a reply on a thread still open: %v", err)
	}
	if _, err := ResolveAnchor(r, story.ID, ""); err != nil {
		t.Errorf("a finished story is a reply's source still: %v", err)
	}
}

// flai's own thread on a finished item opens on system-flow.yaml, saying so.
func TestNewByFlaiOpensOnTheManifestWhenTheItemIsFinished(t *testing.T) {
	r, story, _ := onItems(t)
	opt := open(story.ID)
	opt.Heading = "Goal"
	if err := os.WriteFile(story.Path, []byte(readFile(t, story.Path)+"\n## Goal\n\nx\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := NewByFlai(r, opt)
	if err != nil || th.Anchor.Item != story.ID || th.Anchor.Heading != "Goal" {
		t.Fatalf("on an open story: %+v, %v", th, err)
	}
	setStatus(t, story, "cancelled")
	th, err = NewByFlai(r, opt)
	if err != nil {
		t.Fatal(err)
	}
	if th.Anchor != (Anchor{Path: "system-flow.yaml"}) {
		t.Errorf("anchor %+v, want system-flow.yaml", th.Anchor)
	}
	if text := th.Entries()[0].Text; text != "Is it so?\n\nThis thread is on `system-flow.yaml` because "+story.ID+" is cancelled." {
		t.Errorf("first entry %q", text)
	}
	// S-0965: it records its story, which StoryOf answers
	if th.Story != story.ID || StoryOf(r, th) != story.ID || !strings.Contains(readFile(t, th.Path), "\nstory: "+story.ID+"\n") {
		t.Errorf("story %q, StoryOf %q, want %s written:\n%s", th.Story, StoryOf(r, th), story.ID, readFile(t, th.Path))
	}
	opt.Title = ""
	if _, err := NewByFlai(r, opt); err == nil {
		t.Error("another refusal must be returned")
	}
}

// ADR-0402 § 2: flai's thread moved off a finished item keeps its actions,
// after the note that says where it is.
func TestNewByFlaiKeepsTheActionsOnTheManifest(t *testing.T) {
	r, story, _ := onItems(t)
	setStatus(t, story, "done")
	opt := open(story.ID)
	opt.Author, opt.Actions = "flai", []actions.Action{actions.RebaseAndResolve(story.ID)}
	th, err := NewByFlai(r, opt)
	if err != nil {
		t.Fatal(err)
	}
	e := th.Entries()[0]
	if th.Anchor.Path != "system-flow.yaml" || !strings.HasSuffix(e.Text, " is done.") || !reflect.DeepEqual(e.Actions, opt.Actions) {
		t.Errorf("anchor %+v, entry %+v", th.Anchor, e)
	}
}

// S-0965: flai's thread moved off a finished task records the task's story;
// OpenByFlai finds it by the story's items, and not by another story's.
func TestNewByFlaiRecordsTheStoryAndOpenByFlaiFindsItByIt(t *testing.T) {
	r, story, task := onItems(t)
	setStatus(t, task, "done")
	opt := open(task.ID)
	opt.Author = "flai serve"
	th, err := NewByFlai(r, opt)
	if err != nil || th.Anchor.Path != "system-flow.yaml" || th.Story != story.ID {
		t.Fatalf("on a done task: %+v, %v", th, err)
	}
	for _, on := range []string{task.ID, story.ID, strings.Replace(story.ID, "-000", "-", 1)} {
		if got, err := OpenByFlai(r, on, "flai serve", opt.Title); err != nil || ids(got) != th.ID {
			t.Errorf("OpenByFlai on %s: %s, %v, want %s", on, ids(got), err, th.ID)
		}
	}
	if got, err := OpenByFlai(r, "S-0002", "flai serve", opt.Title); err != nil || len(got) != 0 {
		t.Errorf("OpenByFlai on another story: %s, %v, want none", ids(got), err)
	}
	if got, err := OpenByFlai(r, "system-flow.yaml", "flai serve", opt.Title); err != nil || ids(got) != th.ID {
		t.Errorf("OpenByFlai on system-flow.yaml: %s, %v", ids(got), err)
	}
	// an older flai's thread there, with no story, is found as before
	old, err := New(r, NewOptions{Title: "Older", On: "system-flow.yaml", Author: "flai serve", Text: "?", Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := OpenByFlai(r, "S-0002", "flai serve", "Older"); err != nil || ids(got) != old.ID {
		t.Errorf("OpenByFlai of an older thread: %s, %v", ids(got), err)
	}
}

// S-0965: a story's narrative, live or archived, is on the story: StoryOf
// answers it, and once the story is finished a thread there is refused, as
// on the story itself, and flai's own goes to system-flow.yaml.
func TestANarrativeAnchorIsOnItsStory(t *testing.T) {
	r, story, _ := onItems(t)
	live := relPath(t, r, r.NarrativePath(story.ID))
	th, err := New(r, open(live))
	if err != nil {
		t.Fatal(err)
	}
	if th.Anchor != (Anchor{Path: live}) || itemOf(r, th.Anchor) != story.ID || StoryOf(r, th) != story.ID {
		t.Errorf("anchor %+v, item %q, story %q, want the narrative on %s", th.Anchor, itemOf(r, th.Anchor), StoryOf(r, th), story.ID)
	}
	archived := "wip/archive/agents/" + story.ID + ".md"
	for _, p := range []string{archived, "./" + live} {
		if got := itemOf(r, Anchor{Path: p}); got != story.ID {
			t.Errorf("%s is on %q, want %s", p, got, story.ID)
		}
	}
	for _, p := range []string{"wip/agents/index.md", "design/system/" + story.ID + ".md", "wip/agents/" + story.ID + "-notes.md"} {
		if got := itemOf(r, Anchor{Path: p}); got != "" {
			t.Errorf("%s is on %q, want no item", p, got)
		}
	}
	setStatus(t, story, "done")
	var f *FinishedError
	if _, err := New(r, open(live)); !errors.As(err, &f) || f.Item != story.ID {
		t.Errorf("on the narrative of a done story: got %v, want the refusal", err)
	}
	opt := open(live)
	opt.Heading = "Open questions"
	moved, err := NewByFlai(r, opt)
	if err != nil || moved.Anchor != (Anchor{Path: "system-flow.yaml"}) || moved.Story != story.ID {
		t.Errorf("flai's own on the narrative: %+v, %v", moved, err)
	}
}

// S-0965: a cancellation resolves the threads on the story's narrative and
// flai's on system-flow.yaml whose story field names it, and leaves another
// story's there open.
func TestResolveCancelledResolvesTheNarrativesAndTheStoryFieldsThreads(t *testing.T) {
	r, story, _ := onItems(t)
	onNarrative, err := New(r, open(relPath(t, r, r.NarrativePath(story.ID))))
	if err != nil {
		t.Fatal(err)
	}
	other, _ := r.Get("S-0002")
	setStatus(t, other, "done")
	others, err := NewByFlai(r, open(other.ID))
	if err != nil {
		t.Fatal(err)
	}
	setStatus(t, story, "cancelled")
	moved, err := NewByFlai(r, open(story.ID))
	if err != nil || moved.Story != story.ID {
		t.Fatalf("NewByFlai: %+v, %v", moved, err)
	}
	got, err := ResolveCancelled(r, story.ID, nil, "flai", t0.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if want := "TH-0001 TH-0002 " + onNarrative.ID + " " + moved.ID; strings.Join(got, " ") != want {
		t.Fatalf("ResolveCancelled: %v, want %s", got, want)
	}
	for _, id := range []string{onNarrative.ID, moved.ID} {
		th, _ := Get(r, id)
		if es := th.Entries(); th.Open() || es[len(es)-1].Text != "Resolved: "+story.ID+" was cancelled" {
			t.Errorf("%s: %s, %+v", id, th.Status, es[len(es)-1])
		}
	}
	if th, _ := Get(r, others.ID); !th.Open() {
		t.Error("flai's thread on another story was resolved")
	}
}

// A cancellation's threads are those on the item, on what was cancelled with
// it, and on a task of it that was done already.
func TestResolveCancelledResolvesTheThreadsOfTheCancellation(t *testing.T) {
	r, story, task := onItems(t)
	// an older thread, anchored by the story's file alone
	th, err := New(r, open(relPath(t, r, story.Path)))
	if err != nil {
		t.Fatal(err)
	}
	th.Anchor.Item = ""
	if err := th.Save(); err != nil {
		t.Fatal(err)
	}
	setStatus(t, task, "done")
	list, err := OnCancelled(r, story.ID, nil)
	if err != nil || ids(list) != "TH-0001 TH-0002 TH-0005" {
		t.Fatalf("OnCancelled: %s, %v", ids(list), err)
	}
	got, err := ResolveCancelled(r, story.ID, nil, "flai", t0.Add(time.Hour))
	if err != nil || strings.Join(got, " ") != "TH-0001 TH-0002 TH-0005" {
		t.Fatalf("ResolveCancelled: %v, %v", got, err)
	}
	for _, id := range got {
		th, _ := Get(r, id)
		if es := th.Entries(); th.Open() || es[len(es)-1].Text != "Resolved: "+story.ID+" was cancelled" {
			t.Errorf("%s: %s, %+v", id, th.Status, es)
		}
	}
	if th, _ := Get(r, "TH-0004"); !th.Open() {
		t.Error("a thread on another story was resolved")
	}
	got, err = ResolveCancelled(r, story.Parent, []workitem.Cascaded{{ID: "S-0002"}}, "flai", t0.Add(time.Hour))
	if err != nil || strings.Join(got, " ") != "TH-0004" {
		t.Fatalf("an epic's: %v, %v", got, err)
	}
	th, _ = Get(r, "TH-0004")
	if es := th.Entries(); es[len(es)-1].Text != "Resolved: "+story.Parent+" was cancelled, with everything open under it" {
		t.Errorf("TH-0004: %+v", es)
	}
}
