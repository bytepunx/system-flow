package hostapi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/upgrade"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// writeRebaseMerge writes in the main checkout at root story's open rebase
// merge on round, each of paths a pending conflicting file of which the stop
// kept no copy.
func writeRebaseMerge(t *testing.T, root, story string, round int, paths ...string) {
	t.Helper()
	m := upgrade.RebaseMerge{Story: story, Worktree: filepath.Join(root, ".flai-cache", "worktrees", story), Branch: "story/" + story,
		Main: "abc1234", Replayed: "def5678", Round: round, StartedBy: "olive", StartedAt: "2026-12-22T10:00:00Z", StoppedAt: "2026-12-22T10:05:00Z",
		Files: []upgrade.File{}}
	for _, p := range paths {
		m.Files = append(m.Files, upgrade.File{Path: p, Class: upgrade.Conflict, Status: upgrade.StatusPending})
	}
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	dir := upgrade.RebasePath(root, story)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, upgrade.SessionFile), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// S-1028: board.get gives each story card in progress or in review whose
// story has a rebase merge open its round, its files pending, and its blocks
// open, as merge.status counts them; a story with no merge open, one whose
// merge finished, a story in another state, and a task carry none.
func TestBoardMergeGivesACardItsOpenRebaseMerge(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	// S-0042: one pending file with one open block, round 1
	openRebaseMerge(t, p)
	writeRebaseMerge(t, p.Root, "S-0045", 3)
	writeRebaseMerge(t, p.Root, "S-0046", 1, "quay.go")
	writeRebaseMerge(t, p.Root, "S-0047", 1, "quay.go")
	if _, err := upgrade.FinishRebase(p.Root, "S-0047", upgrade.RebaseAborted, t0); err != nil {
		t.Fatal(err)
	}

	story := func(id string) workitem.BoardCard { return workitem.BoardCard{ID: id, Type: workitem.Story} }
	v := workitem.BoardView{Columns: map[string][]workitem.BoardCard{
		workitem.InProgress: {story("S-0042"), story("S-0043"), {ID: "S-0045", Type: workitem.Task}},
		workitem.Review:     {story("S-0045"), story("S-0047")},
		workitem.Done:       {story("S-0046")},
	}}

	boardMerge(repo, &v)

	want := map[string]*workitem.CardMerge{
		"S-0042": {Round: 1, Pending: 1, Open: 1},
		"S-0045": {Round: 3},
	}
	for st, cards := range v.Columns {
		for _, c := range cards {
			w := want[c.ID]
			if c.Type != workitem.Story {
				w = nil
			}
			switch {
			case w == nil && c.Merge != nil:
				t.Errorf("%s %s in %s has merge %+v, want none", c.Type, c.ID, st, *c.Merge)
			case w != nil && (c.Merge == nil || *c.Merge != *w):
				t.Errorf("%s in %s has merge %+v, want %+v", c.ID, st, c.Merge, *w)
			}
		}
	}

	none := workitem.BoardView{Columns: map[string][]workitem.BoardCard{workitem.InProgress: {story("S-0042")}}}
	boardMerge(&workitem.Repo{Root: t.TempDir()}, &none)
	if c := none.Columns[workitem.InProgress][0]; c.Merge != nil {
		t.Errorf("with no merge open %s has merge %+v, want none", c.ID, *c.Merge)
	}
}

// S-1028: board.get answers a card's open rebase merge as merge, with its
// round, pending, and open, and leaves merge out of a card on none.
func TestBoardGetAnswersTheOpenRebaseMerge(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	cranes, err := repo.Get("S-0002")
	if err != nil {
		t.Fatal(err)
	}
	for i, to := range []string{workitem.Ready, workitem.InProgress} {
		if _, err := repo.Transition(cranes, to, "olive", "", t0.Add(time.Duration(i+1)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	writeRebaseMerge(t, p.Root, "S-0002", 2, "quay.go", "crane.go")
	// S-0001 is ready: its merge is not read
	writeRebaseMerge(t, p.Root, "S-0001", 1, "berth.go")

	var v struct {
		Columns map[string][]struct {
			ID    string
			Merge json.RawMessage `json:"merge"`
		}
	}
	if err := call(t, p, "board.get", `{}`, &v); err != nil {
		t.Fatal(err)
	}
	seen := 0
	for _, col := range v.Columns {
		for _, c := range col {
			switch {
			case c.ID == "S-0002":
				seen++
				if got := string(c.Merge); got != `{"round":2,"pending":2,"open":0}` {
					t.Errorf("S-0002's merge %s, want round 2 with two files pending and no block open", got)
				}
			case c.Merge != nil:
				t.Errorf("%s has merge %s with none to show", c.ID, c.Merge)
			}
		}
	}
	if seen != 1 {
		t.Errorf("S-0002 is on the board %d times, want once", seen)
	}
}
