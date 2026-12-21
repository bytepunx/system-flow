package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// laneTemplateBoard is the part of flai board --json this test reads: the
// columns in board order, with their kind and limit, and the limits.
type laneTemplateBoard struct {
	Lanes     []workitem.Lane `json:"lanes"`
	WIPLimits map[string]int  `json:"wip_limits"`
}

// S-1013 criteria 1 and 3: a project rendered from the template runs the
// validating lane after review, passes flai check --strict, starts the lane
// with the limit 1 from its wip/kanban/board.md, takes the limit 2 from
// flai board limit validate 2, and has the limit 1 again when its board
// sets none, as flai's default for a lane. It needs real git and the
// template, so it skips under -short and runs in the integration tier.
func TestLaneTemplateRendersTheValidatingLaneWithTheLimitOne(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: renders the template into a project with real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	tpl := filepath.Join("..", "..", "template")
	if _, err := os.Stat(filepath.Join(tpl, "template.yaml")); err != nil {
		t.Skip("template not present")
	}
	tpl, _ = filepath.Abs(tpl)
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	asOperator(t)
	t.Setenv("FLAI_AGENT", "olive")
	p := &e2eProject{root: filepath.Join(t.TempDir(), "lane"), now: time.Date(2026, 12, 19, 8, 0, 0, 0, time.UTC)}

	if _, errOut, code := runInAt(t, ".", p.at(), "new", p.root, "--template", tpl, "--defaults", "--no-git", "--var", "description=The validating lane", "--var", "owner=olive"); code != 0 {
		t.Fatalf("render the template: %s", errOut)
	}
	repo, err := workitem.Open(p.root)
	if err != nil {
		t.Fatalf("the project does not open: %v", err)
	}
	lane, ok := repo.Flow().Lane(workflow.TypeStory)
	if !ok || lane.State != "validate" || lane.Approve != "review" {
		t.Fatalf("the rendered project's lane: %+v %v, want validate entered from review", lane, ok)
	}
	p.must(t, "config", "set", "author", "olive")
	gitIn(t, p.root, "init", "-q", "-b", "main")
	gitIn(t, p.root, "config", "user.email", "t@t")
	gitIn(t, p.root, "config", "user.name", "t")
	gitIn(t, p.root, "add", "-A")
	gitIn(t, p.root, "commit", "-q", "-m", "chore: render the template")

	if out, errOut, code := p.run(t, "check", "--strict"); code != 0 {
		t.Fatalf("flai check --strict on the rendered project: exit %d\n%s%s", code, out, errOut)
	}

	// board is the board as flai board --json gives it, after it checks that
	// validate comes right after review and that the text board shows
	// validate with the same limit
	board := func(limit int) {
		t.Helper()
		var b laneTemplateBoard
		if err := json.Unmarshal([]byte(p.must(t, "board", "--json")), &b); err != nil {
			t.Fatal(err)
		}
		var names []string
		at := -1
		for i, l := range b.Lanes {
			names = append(names, l.Name)
			if l.Name == "validate" {
				at = i
			}
		}
		if at < 1 || b.Lanes[at-1].Name != "review" {
			t.Fatalf("the board's columns are %v, want validate right after review", names)
		}
		if l := b.Lanes[at]; l.Kind != workflow.KindWaiting || !l.TakesLimit || l.WIPLimit != limit || l.Title != "validate" {
			t.Errorf("the board's validate column: %+v, want validate as its title, of the waiting kind, with the limit %d", l, limit)
		}
		if got := b.WIPLimits["validate"]; got != limit {
			t.Errorf("the board's limits %v give validate %d, want %d", b.WIPLimits, got, limit)
		}
		if text := p.must(t, "board"); !strings.Contains(text, fmt.Sprintf("validate [waiting] (0/%d)\n", limit)) {
			t.Errorf("flai board does not show validate with the limit %d:\n%s", limit, text)
		}
	}

	file := filepath.Join(p.root, "wip", "kanban", "board.md")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "  validate: 1\n") {
		t.Errorf("the rendered wip/kanban/board.md does not set validate to 1:\n%s", data)
	}
	board(1)

	if out := p.must(t, "board", "limit", "validate", "2"); !strings.Contains(out, "validate: WIP limit 2") {
		t.Errorf("flai board limit validate 2: %s", out)
	}
	if data, err = os.ReadFile(file); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "  validate: 2\n") {
		t.Errorf("wip/kanban/board.md does not carry the limit 2:\n%s", data)
	}
	board(2)

	// S-1026: the lane's old name is its alias, so a limit a board still
	// keeps under it is the lane's
	if err := os.WriteFile(file, []byte(strings.Replace(string(data), "  validate: 2\n", "  validating: 2\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	board(2)

	// with no limit set, the lane takes flai's default, 1, not none
	if err := os.WriteFile(file, []byte(strings.Replace(string(data), "  validate: 2\n", "", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	board(1)
}
