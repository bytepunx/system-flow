package workitem

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/usage"
)

// parses is how many files the store has parsed in dir.
func parses(dir string) int {
	f := parsed.folder(dir)
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.parses
}

// totalParses is parses across the project's item folders, archive included.
func totalParses(r *Repo) int {
	n := 0
	for _, archived := range []bool{false, true} {
		for _, typ := range Types {
			n += parses(r.ItemDir(typ, archived))
		}
	}
	return n
}

// age sets every item file's modification time to at, as a file written
// long before it is read.
func age(t *testing.T, r *Repo, at time.Time) {
	t.Helper()
	for _, archived := range []bool{false, true} {
		for _, typ := range Types {
			files, _ := filepath.Glob(filepath.Join(r.ItemDir(typ, archived), "*.md"))
			for _, f := range files {
				if err := os.Chtimes(f, at, at); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func listed(t *testing.T, r *Repo, archive bool) map[string]*Item {
	t.Helper()
	items, err := r.List(archive)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*Item{}
	for _, it := range items {
		out[it.ID] = it
	}
	return out
}

// sameSizeEdit rewrites the file with one byte of its title changed, so that
// only its content and modification time tell the edit apart.
func sameSizeEdit(t *testing.T, path, from, to string) {
	t.Helper()
	if len(from) != len(to) {
		t.Fatal("edit must keep the size")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(data), from, to, 1)
	if edited == string(data) {
		t.Fatalf("%q not in %s", from, path)
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte(edited), 0); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestListReadsAgainOnlyTheFilesThatChanged(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	mustCreate(t, r, Story, "Story one", "E-0001")
	mustCreate(t, r, Task, "Task one", "S-0001")
	s, err := r.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	s.Body = strings.Replace(s.Body, "- [ ]\n", "- [x] ok\n", 1)
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	past := time.Now().Add(-time.Hour)
	age(t, r, past)
	listed(t, r, true)
	before := totalParses(r)
	listed(t, r, true)
	if got := totalParses(r) - before; got != 0 {
		t.Fatalf("a second list of unchanged files parsed %d", got)
	}

	// created by flai
	mustCreate(t, r, Story, "Story two", "E-0001")
	if got := listed(t, r, false); got["S-0002"] == nil || got["S-0002"].Title != "Story two" {
		t.Fatalf("created story not listed: %v", got)
	}
	age(t, r, past.Add(time.Minute))
	listed(t, r, true)
	before = totalParses(r)
	listed(t, r, true)
	if got := totalParses(r) - before; got != 0 {
		t.Fatalf("unchanged files parsed again: %d", got)
	}

	// moved by flai
	s, err = r.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	mustMove(t, r, s, Ready, "")
	if got := listed(t, r, false)["S-0001"].Status; got != Ready {
		t.Errorf("moved story lists as %s", got)
	}
	if got, _ := r.Get("S-0001"); got.Status != Ready {
		t.Errorf("moved story gets as %s", got.Status)
	}

	// edited by hand, same size, a later time
	age(t, r, past.Add(2*time.Minute))
	listed(t, r, true)
	path := s.Path
	sameSizeEdit(t, path, "Story one", "Story One")
	later := past.Add(3 * time.Minute)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, false)["S-0001"].Title; got != "Story One" {
		t.Errorf("hand-edited title lists as %q", got)
	}
	if got, _ := r.Get("S-0001"); got.Title != "Story One" {
		t.Errorf("hand-edited title gets as %q", got.Title)
	}

	// created by hand
	data, _ := os.ReadFile(path)
	other := strings.Replace(strings.Replace(string(data), "id: S-0001", "id: S-0009", 1), "Story One", "Story nine", 1)
	handmade := filepath.Join(r.ItemDir(Story, false), "S-0009-story-nine.md")
	if err := os.WriteFile(handmade, []byte(other), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, false)["S-0009"]; got == nil || got.Title != "Story nine" {
		t.Errorf("hand-made story not listed: %v", got)
	}

	// deleted by hand
	if err := os.Remove(handmade); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, false)["S-0009"]; got != nil {
		t.Error("deleted story still listed")
	}
	if _, err := r.Get("S-0009"); err == nil {
		t.Error("deleted story still found")
	}

	// archived by flai, and archived by hand
	task, _ := r.Get("T-0001")
	for _, to := range []string{Ready, InProgress, Done} {
		mustMove(t, r, task, to, "")
	}
	items, _ := r.List(false)
	plan, err := r.PlanArchive(items, []string{"T-0001"})
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Archive(plan); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, false)["T-0001"]; got != nil {
		t.Error("archived task still listed as open")
	}
	if got := listed(t, r, true)["T-0001"]; got == nil || !got.Archived {
		t.Errorf("archived task not listed as archived: %v", got)
	}
	epic, _ := r.Get("E-0001")
	if err := os.MkdirAll(r.ItemDir(Epic, true), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(epic.Path, filepath.Join(r.ItemDir(Epic, true), filepath.Base(epic.Path))); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, true)["E-0001"]; got == nil || !got.Archived {
		t.Errorf("epic archived by hand not listed as archived: %v", got)
	}
	if got, _ := r.Get("E-0001"); got == nil || !got.Archived {
		t.Errorf("epic archived by hand not found archived: %v", got)
	}
}

// A write in the same timestamp tick as the read before it, keeping the size,
// leaves the time and size as they were: the store reads such a file again
// until its time is well before the read.
func TestListReadsAgainAFileWrittenTooRecentlyToTell(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	e, _ := r.Get("E-0001")
	tick := time.Now().Add(-time.Second / 2)
	if err := os.Chtimes(e.Path, tick, tick); err != nil {
		t.Fatal(err)
	}
	listed(t, r, false)
	sameSizeEdit(t, e.Path, "Epic", "Eric")
	if err := os.Chtimes(e.Path, tick, tick); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, false)["E-0001"].Title; got != "Eric" {
		t.Errorf("a same-size write in the same tick lists as %q", got)
	}
}

// A file renamed over another, as git and editors do, is another file even
// with the same time and size.
func TestListReadsAgainAFileRenamedOverAnother(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	e, _ := r.Get("E-0001")
	past := time.Now().Add(-time.Hour)
	age(t, r, past)
	listed(t, r, false)
	data, _ := os.ReadFile(e.Path)
	tmp := filepath.Join(r.Root, "epic.tmp")
	if err := os.WriteFile(tmp, []byte(strings.Replace(string(data), "title: Epic", "title: Eric", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(tmp, past, past); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, e.Path); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, false)["E-0001"].Title; got != "Eric" {
		t.Errorf("a file renamed over lists as %q", got)
	}
}

func TestListsAtOnceShareOneRead(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	for range 20 {
		mustCreate(t, r, Story, "Story", "E-0001")
	}
	age(t, r, time.Now().Add(-time.Hour)) // every file changed since it was last read
	before := totalParses(r)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if items, err := r.List(true); err != nil || len(items) != 21 {
				t.Errorf("list: %d items, %v", len(items), err)
			}
		})
	}
	wg.Wait()
	if got := totalParses(r) - before; got != 21 {
		t.Errorf("8 lists at once parsed %d files, want each of 21 once", got)
	}
}

func TestAListedItemIsTheCallersOwn(t *testing.T) {
	r := newProject(t)
	e := mustCreate(t, r, Epic, "Epic", "")
	e.Transitions = []Transition{{To: Backlog, At: "2026-09-15T20:00:00Z", By: "test"}}
	if err := r.Save(e); err != nil {
		t.Fatal(err)
	}
	age(t, r, time.Now().Add(-time.Hour))
	first := listed(t, r, false)["E-0001"]
	first.Title = "changed"
	first.Transitions[0].To = "changed"
	first.Tags = append(first.Tags, "changed")
	again := listed(t, r, false)["E-0001"]
	if again.Title != "Epic" || again.Transitions[0].To == "changed" || len(again.Tags) != 0 {
		t.Errorf("a caller's change reached the next list: %+v", again)
	}
}

// clone shares nothing a caller could change: every slice, map, and pointer
// of a copy is its own, whatever fields Item gains, but for the workflow,
// which no item changes and the items of one list share (I-0377).
func TestCloneSharesNothing(t *testing.T) {
	it := &Item{
		ID: "S-0001", Transitions: []Transition{{To: Ready}}, Blocked: []Block{{Reason: "r"}},
		Tags: []string{"t"}, Touches: []string{"p"}, Topics: []string{"x"}, After: []string{"S-0002"},
		Agent:   &manifest.Agent{Model: "m", Config: map[string]string{"k": "v"}, Roles: map[string]manifest.Role{"verify": {Model: "s", Config: map[string]string{"k": "v"}, Enabled: new(bool)}}, Image: &manifest.AgentImage{Layer: "Dockerfile", Args: map[string]string{"GO_VERSION": "1"}}, AutoRestarts: new(int), Enabled: new(bool)},
		Usage:   &usage.Usage{Models: []usage.Model{{Model: "m"}}, Strategic: []usage.Strategic{{Kind: "planner", Models: []usage.Model{{Model: "m"}}}}, Turns: []usage.TurnDay{{Day: "2026-10-04", Work: 1}}, Subagents: []usage.Subagent{{Type: "explorer", Runs: 1}}},
		Unknown: []Field{{Name: "hold", Raw: "hold: x\n"}},
		CostOfDelay: &CostOfDelay{
			Inputs: &CostInputs{RevenuePerWeek: new(float64), PenaltyPerWeek: new(float64)},
			Value:  new(float64),
		},
		Forecast:  &Forecast{Duration: "4h"},
		Finalized: &Finalized{By: "alex"},
		Waivers:   []Waiver{{Criterion: "it works"}},
		Evidence:  []Evidence{{Criterion: "it works", Files: []string{"a.go"}}},
	}
	flow := baselineFlow
	it.flow = &flow
	c := it.clone()
	if !reflect.DeepEqual(it, c) {
		t.Fatalf("clone differs: %+v", c)
	}
	var shared func(path string, a, b reflect.Value)
	shared = func(path string, a, b reflect.Value) {
		switch a.Kind() {
		case reflect.Pointer:
			if a.IsNil() {
				t.Errorf("%s: fill it in this test", path)
				return
			}
			if path == "Item.flow" {
				return // read-only, shared by design
			}
			if a.Pointer() == b.Pointer() {
				t.Errorf("%s is shared", path)
			}
			shared(path, a.Elem(), b.Elem())
		case reflect.Slice, reflect.Map:
			if a.Len() == 0 {
				t.Errorf("%s: fill it in this test", path)
				return
			}
			if a.Pointer() == b.Pointer() {
				t.Errorf("%s is shared", path)
			}
		case reflect.Struct:
			for i := range a.NumField() {
				shared(path+"."+a.Type().Field(i).Name, a.Field(i), b.Field(i))
			}
		}
	}
	shared("Item", reflect.ValueOf(it), reflect.ValueOf(c))
}

// A cold list parses a folder's files on more than one worker, at most the
// bound, each file once, and lists them in name order as one by one would.
func TestAColdListParsesOnABoundedPool(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	for range 40 {
		mustCreate(t, r, Story, "Story", "E-0001")
	}
	age(t, r, time.Now().Add(-time.Hour))
	var inFlight, most atomic.Int32
	readItem = func(path string) (*Item, error) {
		n := inFlight.Add(1)
		for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
		}
		time.Sleep(5 * time.Millisecond)
		inFlight.Add(-1)
		return ReadItem(path)
	}
	t.Cleanup(func() { readItem = ReadItem })
	dir := r.ItemDir(Story, false)
	before := parses(dir)
	items, err := r.List(false)
	if err != nil {
		t.Fatal(err)
	}
	if got := parses(dir) - before; got != 40 {
		t.Errorf("a cold list parsed %d story files, want each of 40 once", got)
	}
	got := int(most.Load())
	if got > parsers() {
		t.Errorf("%d parses ran at once, more than the bound %d", got, parsers())
	}
	if parsers() > 1 && got < 2 {
		t.Errorf("a cold list parsed on %d worker, want more than one (bound %d)", got, parsers())
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.md"))
	var stories []*Item
	for _, it := range items {
		if it.Type == Story {
			stories = append(stories, it)
		}
	}
	if len(stories) != len(files) {
		t.Fatalf("listed %d stories, want %d", len(stories), len(files))
	}
	for i, path := range files { // Glob sorts, as ReadDir does
		want, err := ReadItem(path)
		if err != nil {
			t.Fatal(err)
		}
		if stories[i].Path != want.Path || stories[i].ID != want.ID || stories[i].Marshal() != want.Marshal() {
			t.Errorf("story %d lists as %s at %s, want %s at %s", i, stories[i].ID, stories[i].Path, want.ID, want.Path)
		}
	}
}

// I-0344: a story file that does not parse, one with no front matter and one
// with a YAML error, is left out of the list and named by Unreadable with the
// error its parse gives; every other item lists, gets, and NextID still skips
// its number. Once the files are fixed the next list has them and Unreadable
// is empty, with the snapshot off and on.
func TestAListLeavesOutTheFilesThatDoNotParse(t *testing.T) {
	for _, snapshot := range []bool{false, true} {
		name := "no snapshot"
		if snapshot {
			name = "snapshot"
		}
		t.Run(name, func(t *testing.T) {
			r := newProject(t)
			mustCreate(t, r, Epic, "Epic", "")
			var paths []string
			for range 5 {
				paths = append(paths, mustCreate(t, r, Story, "Story", "E-0001").Path)
			}
			if snapshot {
				snapshotting(t, r)
			}
			age(t, r, time.Now().Add(-time.Hour))
			ItemsChanged(r.Root)
			listed(t, r, true)

			yamlError, placeholder := paths[2], paths[4] // S-0003, and S-0005, the highest
			originals := map[string][]byte{}
			for path, damage := range map[string]string{
				yamlError:   "---\nid: [unclosed\n---\n# no\n",
				placeholder: "PLACEHOLDER",
			} {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				originals[path] = data
				if err := os.WriteFile(path, []byte(damage), 0o644); err != nil {
					t.Fatal(err)
				}
				ItemChanged(r.Root, rel(t, r, path))
			}
			var want []Unreadable
			for _, path := range []string{yamlError, placeholder} {
				_, err := ReadItem(path)
				if err == nil {
					t.Fatalf("%s parses", path)
				}
				want = append(want, Unreadable{Path: path, Err: err})
			}

			dir := r.ItemDir(Story, false)
			for range 2 { // the second list looks again, since the first skipped files
				before := looks(dir)
				items, err := r.List(false)
				if err != nil {
					t.Fatalf("a list with files that do not parse: %v", err)
				}
				var ids []string
				for _, it := range items {
					ids = append(ids, it.ID)
				}
				if got := strings.Join(ids, " "); got != "E-0001 S-0001 S-0002 S-0004" {
					t.Errorf("listed %s, want every item but the two that do not parse", got)
				}
				if looks(dir) == before {
					t.Error("a folder whose look skipped files was not looked at again")
				}
				got := r.Unreadable()
				if len(got) != len(want) {
					t.Fatalf("unreadable %v, want %v", got, want)
				}
				for i := range want {
					if got[i].Path != want[i].Path || got[i].Err == nil || got[i].Err.Error() != want[i].Err.Error() {
						t.Errorf("unreadable %d is %s: %v, want %s: %v", i, got[i].Path, got[i].Err, want[i].Path, want[i].Err)
					}
				}
			}
			if got, err := r.Get("S-0004"); err != nil || got.ID != "S-0004" {
				t.Errorf("another story gets as %v, %v", got, err)
			}
			if _, err := r.Get("S-0005"); err == nil || err.Error() != want[1].Err.Error() {
				t.Errorf("the story that does not parse gets %v, want %v", err, want[1].Err)
			}
			if got, err := r.NextID(Story); err != nil || got != "S-0006" {
				t.Errorf("next story ID is %s, %v, want S-0006 past the file that does not parse", got, err)
			}

			for path, data := range originals {
				if err := os.WriteFile(path, data, 0o644); err != nil {
					t.Fatal(err)
				}
				ItemChanged(r.Root, rel(t, r, path))
			}
			if got := listed(t, r, false); got["S-0003"] == nil || got["S-0005"] == nil {
				t.Errorf("the fixed stories are not listed: %v", got)
			}
			if got := r.Unreadable(); len(got) != 0 {
				t.Errorf("unreadable after the fix: %v", got)
			}
			if !snapshot {
				return
			}
			age(t, r, time.Now().Add(-time.Hour))
			ItemsChanged(r.Root)
			listed(t, r, false)
			before := looks(dir)
			listed(t, r, false)
			if got := looks(dir) - before; got != 0 {
				t.Errorf("a fixed folder of trusted files looked at again %d times", got)
			}
			if got := r.Unreadable(); len(got) != 0 {
				t.Errorf("unreadable from a fresh snapshot: %v", got)
			}
		})
	}
}

// looks is how many times the store has read dir and statted its files.
func looks(dir string) int {
	f := parsed.folder(dir)
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.looks
}

// totalLooks is looks across the project's item folders, archive included.
func totalLooks(r *Repo) int {
	n := 0
	for _, archived := range []bool{false, true} {
		for _, typ := range Types {
			n += looks(r.ItemDir(typ, archived))
		}
	}
	return n
}

// snapshotting turns the store's snapshot on for r's root until the test ends.
func snapshotting(t *testing.T, r *Repo) {
	t.Helper()
	SnapshotItems(r.Root)
	t.Cleanup(func() { StopSnapshotItems(r.Root) })
}

// rel is path relative to r's root, as the watcher reports it.
func rel(t *testing.T, r *Repo, path string) string {
	t.Helper()
	out, err := filepath.Rel(r.Root, path)
	if err != nil {
		t.Fatal(err)
	}
	return filepath.ToSlash(out)
}

// With the snapshot on, a list and a get after the first list read no folder,
// stat no file, and parse nothing: an edit behind the store's back is not seen
// until the store is told of it.
func TestASnapshotAnswersWithoutLooking(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	s := mustCreate(t, r, Story, "Story one", "E-0001")
	snapshotting(t, r)
	age(t, r, time.Now().Add(-time.Hour))
	ItemsChanged(r.Root) // the ages are changes too
	listed(t, r, true)
	lookedBefore, parsedBefore := totalLooks(r), totalParses(r)

	sameSizeEdit(t, s.Path, "Story one", "Story One")
	later := time.Now().Add(-30 * time.Minute)
	if err := os.Chtimes(s.Path, later, later); err != nil {
		t.Fatal(err)
	}
	if got := listed(t, r, true)["S-0001"].Title; got != "Story one" {
		t.Errorf("an untold edit lists as %q, want the snapshot's", got)
	}
	if got, err := r.Get("S-0001"); err != nil || got.Title != "Story one" {
		t.Errorf("an untold edit gets as %v, %v, want the snapshot's", got, err)
	}
	if got, err := r.Get("s-1"); err != nil || got.ID != "S-0001" {
		t.Errorf("a short ID gets %v, %v", got, err)
	}
	if _, err := r.Get("S-0099"); err == nil {
		t.Error("an unknown ID was found")
	}
	if got := totalLooks(r) - lookedBefore; got != 0 {
		t.Errorf("lists and gets of a fresh snapshot looked at folders %d times", got)
	}
	if got := totalParses(r) - parsedBefore; got != 0 {
		t.Errorf("lists and gets of a fresh snapshot parsed %d files", got)
	}

	ItemChanged(r.Root, rel(t, r, s.Path))
	if got := listed(t, r, true)["S-0001"].Title; got != "Story One" {
		t.Errorf("a told edit lists as %q", got)
	}
	if got := totalLooks(r) - lookedBefore; got != 1 {
		t.Errorf("a told change looked at %d folders, want only the one that holds it", got)
	}
	if got := totalParses(r) - parsedBefore; got != 1 {
		t.Errorf("a told change parsed %d files, want the one that changed", got)
	}
	if got, _ := r.Get("S-0001"); got.Title != "Story One" {
		t.Errorf("a told edit gets as %q", got.Title)
	}
}

// A save by this process, a move into the archive, and a file added or removed
// by another process that the store is told of all reach the next list.
func TestASnapshotSeesSavesAndToldChanges(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	mustCreate(t, r, Story, "Story zero", "E-0001")
	task := mustCreate(t, r, Task, "Task one", "S-0001")
	snapshotting(t, r)
	listed(t, r, true)

	mustCreate(t, r, Story, "Story one", "E-0001")
	if got := listed(t, r, true)["S-0002"]; got == nil || got.Title != "Story one" {
		t.Fatalf("a story this process created is not listed: %v", got)
	}
	s, err := r.Get("S-0002")
	if err != nil {
		t.Fatal(err)
	}
	s.Body = strings.Replace(s.Body, "- [ ]\n", "- [x] ok\n", 1)
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	mustMove(t, r, s, Ready, "")
	if got := listed(t, r, false)["S-0002"].Status; got != Ready {
		t.Errorf("a story this process moved lists as %s", got)
	}

	// archived by this process's Save at the archive's path, its old file removed
	old := task.Path
	task.Archived, task.Path = true, ""
	if err := r.Save(task); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(old); err != nil {
		t.Fatal(err)
	}
	ItemChanged(r.Root, rel(t, r, old))
	if got := listed(t, r, true)["T-0001"]; got == nil || !got.Archived {
		t.Errorf("a task saved into the archive lists as %v", got)
	}
	if got, err := r.Get("T-0001"); err != nil || !got.Archived {
		t.Errorf("a task saved into the archive gets as %v, %v", got, err)
	}

	// written and removed by another process, and told
	data, _ := os.ReadFile(s.Path)
	other := strings.Replace(strings.Replace(string(data), "id: S-0002", "id: S-0009", 1), "Story one", "Story nine", 1)
	handmade := filepath.Join(r.ItemDir(Story, false), "S-0009-story-nine.md")
	if err := os.WriteFile(handmade, []byte(other), 0o644); err != nil {
		t.Fatal(err)
	}
	ItemChanged(r.Root, handmade) // an absolute path is taken as it is
	if got := listed(t, r, false)["S-0009"]; got == nil || got.Title != "Story nine" {
		t.Errorf("a story another process wrote is not listed: %v", got)
	}
	if err := os.Remove(handmade); err != nil {
		t.Fatal(err)
	}
	ItemsChanged(r.Root + string(filepath.Separator)) // a root with a trailing slash is the same root
	if got := listed(t, r, false)["S-0009"]; got != nil {
		t.Error("a story another process removed is still listed")
	}
	if _, err := r.Get("S-0009"); err == nil {
		t.Error("a story another process removed is still found")
	}
}

// A folder whose look read a file too recently modified to trust stays stale,
// so that a same-size write in the same tick is still seen; once every file is
// old enough, the folder is fresh and lists without looking.
func TestASnapshotOfARecentlyWrittenFolderStaysStale(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	e, _ := r.Get("E-0001")
	snapshotting(t, r)
	tick := time.Now().Add(-time.Second / 2)
	if err := os.Chtimes(e.Path, tick, tick); err != nil {
		t.Fatal(err)
	}
	listed(t, r, false)
	sameSizeEdit(t, e.Path, "Epic", "Eric")
	if err := os.Chtimes(e.Path, tick, tick); err != nil {
		t.Fatal(err)
	}
	dir := r.ItemDir(Epic, false)
	before := looks(dir)
	if got := listed(t, r, false)["E-0001"].Title; got != "Eric" {
		t.Errorf("an untold same-size write in the same tick lists as %q", got)
	}
	if looks(dir) == before {
		t.Error("a folder with an untrusted file was not looked at again")
	}
	past := time.Now().Add(-time.Hour)
	if err := os.Chtimes(e.Path, past, past); err != nil {
		t.Fatal(err)
	}
	listed(t, r, false)
	before = looks(dir)
	listed(t, r, false)
	if got := looks(dir) - before; got != 0 {
		t.Errorf("a folder of trusted files looked at again %d times", got)
	}
}

// A snapshot hands out copies: a caller's change reaches no one else, and
// turning the snapshot off looks at the folders again.
func TestASnapshotHandsOutCopiesAndStops(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	snapshotting(t, r)
	age(t, r, time.Now().Add(-time.Hour))
	ItemsChanged(r.Root)
	first := listed(t, r, false)["E-0001"]
	first.Title = "changed"
	first.Tags = append(first.Tags, "changed")
	got, _ := r.Get("E-0001")
	got.Title = "changed too"
	again := listed(t, r, false)["E-0001"]
	if again.Title != "Epic" || len(again.Tags) != 0 {
		t.Errorf("a caller's change reached the next list: %+v", again)
	}

	StopSnapshotItems(r.Root)
	dir := r.ItemDir(Epic, false)
	before := looks(dir)
	listed(t, r, false)
	if looks(dir) == before {
		t.Error("a list with the snapshot off did not look at the folder")
	}
}

// Lists and changes at once are safe, and a change told during a look is not
// lost to it.
func TestASnapshotUnderConcurrentListsAndChanges(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	for range 10 {
		mustCreate(t, r, Story, "Story", "E-0001")
	}
	snapshotting(t, r)
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			for range 20 {
				if i%2 == 0 {
					ItemChanged(r.Root, "wip/kanban/stories/S-0001.md")
				}
				if items, err := r.List(true); err != nil || len(items) != 11 {
					t.Errorf("list: %d items, %v", len(items), err)
				}
				if _, err := r.Get("S-0002"); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	s, _ := r.Get("S-0003")
	sameSizeEdit(t, s.Path, "Story", "Stork")
	ItemChanged(r.Root, rel(t, r, s.Path))
	if got := listed(t, r, false)["S-0003"].Title; got != "Stork" {
		t.Errorf("an edit told after concurrent lists lists as %q", got)
	}
}

// saveEdited saves the story with its first criterion ticked, as this
// process's own write.
func saveEdited(t *testing.T, r *Repo, id string) {
	t.Helper()
	s, err := r.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	s.Body = strings.Replace(s.Body, "- [ ]\n", "- [x] ok\n", 1)
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
}

// S-0608: with no snapshot, the generation stays the same across lists and
// gets that find no change, a file read again only because it was too recent
// to trust among them, and moves on an edit, an added file, a removed file,
// and a save.
func TestTheGenerationMovesOnlyWhenTheItemsChange(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	s := mustCreate(t, r, Story, "Story one", "E-0001")
	listed(t, r, true)
	g := r.Generation()
	listed(t, r, true) // the files are too recent to trust: read again, the same
	if _, err := r.Get("S-0001"); err != nil {
		t.Fatal(err)
	}
	if got := r.Generation(); got != g {
		t.Errorf("lists that read again unchanged files moved the generation from %d to %d", g, got)
	}
	age(t, r, time.Now().Add(-time.Hour))
	listed(t, r, true)
	g = r.Generation()
	listed(t, r, true)
	if got := r.Generation(); got != g {
		t.Errorf("a list with no change moved the generation from %d to %d", g, got)
	}

	moves := func(what string, change func()) {
		t.Helper()
		before := r.Generation()
		change()
		listed(t, r, true)
		after := r.Generation()
		if after == before {
			t.Errorf("%s left the generation at %d", what, before)
		}
		listed(t, r, true)
		if got := r.Generation(); got != after {
			t.Errorf("a list after %s moved the generation again, from %d to %d", what, after, got)
		}
	}
	moves("an edit", func() { sameSizeEdit(t, s.Path, "Story one", "Story One") })
	handmade := filepath.Join(r.ItemDir(Story, false), "S-0009-story-nine.md")
	moves("an added file", func() {
		data, err := os.ReadFile(s.Path)
		if err != nil {
			t.Fatal(err)
		}
		other := strings.Replace(string(data), "id: S-0001", "id: S-0009", 1)
		if err := os.WriteFile(handmade, []byte(other), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	moves("a removed file", func() {
		if err := os.Remove(handmade); err != nil {
			t.Fatal(err)
		}
	})
	before := r.Generation()
	saveEdited(t, r, "S-0001")
	if got := r.Generation(); got == before {
		t.Errorf("a save left the generation at %d", before)
	}
}

// S-0608: with the snapshot on, the generation stays the same across lists
// and gets the snapshot answers, an untold edit among them, and moves as soon
// as the store is told of a change or this process saves an item.
func TestTheGenerationOfASnapshotMovesOnToldChangesAndSaves(t *testing.T) {
	r := newProject(t)
	mustCreate(t, r, Epic, "Epic", "")
	s := mustCreate(t, r, Story, "Story one", "E-0001")
	snapshotting(t, r)
	age(t, r, time.Now().Add(-time.Hour))
	ItemsChanged(r.Root)
	listed(t, r, true)
	g := r.Generation()
	listed(t, r, true)
	if _, err := r.Get("S-0001"); err != nil {
		t.Fatal(err)
	}
	sameSizeEdit(t, s.Path, "Story one", "Story One")
	listed(t, r, true)
	if got := r.Generation(); got != g {
		t.Errorf("lists of a fresh snapshot moved the generation from %d to %d", g, got)
	}

	ItemChanged(r.Root, rel(t, r, s.Path))
	if got := r.Generation(); got == g {
		t.Errorf("a told change left the generation at %d", g)
	}
	if got := listed(t, r, true)["S-0001"].Title; got != "Story One" {
		t.Errorf("a told edit lists as %q", got)
	}
	g = r.Generation()
	listed(t, r, true)
	if got := r.Generation(); got != g {
		t.Errorf("a list after a told change moved the generation again, from %d to %d", g, got)
	}

	saveEdited(t, r, "S-0001")
	if got := r.Generation(); got == g {
		t.Errorf("a save left the generation at %d", g)
	}
	g = r.Generation()
	listed(t, r, true)
	listed(t, r, true)
	if got := r.Generation(); got == g {
		t.Errorf("the list after a save found no change at %d", g)
	}
}

// I-0377: the items List and Get return answer Closed by the repository's
// workflow, so that a shipped item is closed, through the store's cache as
// well as on its first read, while an item parsed alone answers by the
// baseline's names.
func TestListedItemsCloseByTheRepositorysWorkflow(t *testing.T) {
	r := shippedProject(t)
	for i := range 2 {
		got := listed(t, r, false)
		if s := got["S-0001"]; s == nil || !s.Closed() {
			t.Errorf("list %d: shipped S-0001 is not closed: %v", i+1, s)
		}
		if s := got["S-0002"]; s == nil || s.Closed() {
			t.Errorf("list %d: open S-0002 is closed: %v", i+1, s)
		}
	}
	if s, err := r.Get("S-0001"); err != nil || !s.Closed() {
		t.Errorf("Get: shipped S-0001 is not closed: %v %v", s, err)
	}
	for status, want := range map[string]bool{"shipped": false, Done: true, Cancelled: true} {
		it, err := ParseItem("---\nid: S-0001\ntype: story\nstatus: " + status + "\n---\n")
		if err != nil {
			t.Fatal(err)
		}
		if it.Closed() != want {
			t.Errorf("an item parsed alone in %s: Closed is %v, want %v", status, it.Closed(), want)
		}
	}
}
