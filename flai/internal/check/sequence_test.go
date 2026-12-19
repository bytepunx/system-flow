package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-0173: a history flai move wrote, back moves included (ADR-0055), is a valid history.
func TestBackMovesAreAValidHistory(t *testing.T) {
	repo := cancelledProject(t)
	moves := []struct{ id, to, reason string }{
		{"S-0001", workitem.InProgress, "sent back"},
		{"S-0001", workitem.Ready, ""},
		{"S-0001", workitem.Backlog, ""},
		{"S-0001", workitem.Ready, ""},
		{"S-0002", workitem.Ready, ""},
		{"S-0002", workitem.Backlog, ""},
		{"S-0002", workitem.Cancelled, "not now"},
		{"S-0002", workitem.Backlog, ""},
	}
	for _, m := range moves {
		it, _ := repo.Get(m.id)
		if _, err := repo.Transition(it, m.to, "alex", m.reason, now); err != nil {
			t.Fatalf("%s to %s: %v", m.id, m.to, err)
		}
	}
	if got := rules(t, repo, "item.sequence"); len(got) != 0 {
		t.Errorf("back moves: %v", got)
	}
}

func TestNothingFollowsDone(t *testing.T) {
	repo := cancelledProject(t)
	task, _ := repo.Get("T-0001")
	for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
		if _, err := repo.Transition(task, to, "alex", "", now); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(task.Path)
	text := string(data)
	at := strings.LastIndex(text, "    by: alex\n") + len("    by: alex\n")
	text = text[:at] + "  - to: in-progress\n    at: " + now.UTC().Format(workitem.TimeFormat) + "\n    by: alex\n" + text[at:]
	_ = os.WriteFile(task.Path, []byte(strings.Replace(text, "status: done", "status: in-progress", 1)), 0o644)
	if got := rules(t, repo, "item.sequence"); len(got) != 1 || !strings.Contains(got[0], "in-progress cannot follow done") {
		t.Errorf("done then in-progress: %v", got)
	}
}

// S-1013: once the board gains the validating lane, an archived story
// accepted from review before it did is no item.sequence finding, since the
// archive is not edited; the same history on a story still in kanban is.
func TestSequenceAnArchivedAcceptanceFromReviewPassesOnceTheBoardHasTheLane(t *testing.T) {
	repo := cancelledProject(t)
	for _, id := range []string{"T-0001", "T-0002"} {
		task, _ := repo.Get(id)
		for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Done} {
			if _, err := repo.Transition(task, to, "alex", "", now); err != nil {
				t.Fatalf("%s to %s: %v", id, to, err)
			}
		}
	}
	archived, _ := repo.Get("S-0001")
	if _, err := repo.Transition(archived, workitem.Done, "alex", "", now); err != nil {
		t.Fatal(err)
	}
	open, _ := repo.Get("S-0002")
	for _, to := range []string{workitem.Ready, workitem.InProgress, workitem.Review, workitem.Done} {
		if _, err := repo.Transition(open, to, "alex", "", now); err != nil {
			t.Fatal(err)
		}
	}
	if got := rules(t, repo, "item.sequence"); len(got) != 0 {
		t.Fatalf("on the baseline: %v", got)
	}
	root := repo.Root
	dir := filepath.Join(root, "wip", "archive", "kanban", "stories")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(archived.Path, filepath.Join(dir, filepath.Base(archived.Path))); err != nil {
		t.Fatal(err)
	}
	board, err := os.ReadFile(filepath.Join("..", "workflow", "testdata", "validating-board.md"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, filepath.FromSlash(boardRel)), string(board))
	repo, err = workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	var got []Finding
	for _, f := range res.Findings {
		if f.Rule == "item.sequence" {
			got = append(got, f)
		}
	}
	if len(got) != 1 || !strings.Contains(got[0].Message, "done cannot follow review") || filepath.Base(got[0].Path) != filepath.Base(open.Path) {
		t.Errorf("with the lane: %+v; want only the open S-0002's done cannot follow review", got)
	}
}
