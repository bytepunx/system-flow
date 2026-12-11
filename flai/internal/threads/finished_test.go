package threads

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	opt.Title = ""
	if _, err := NewByFlai(r, opt); err == nil {
		t.Error("another refusal must be returned")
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
