package workflow

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repositoryBoard is this repository's own workflow file: the template's,
// with the validating lane, and suite keys (S-1013).
var repositoryBoard = filepath.Join("..", "..", "..", "design", "workflows", "board.md")

// loadBoard is the workflow file at path, changed by each pair of old and
// new text in turn, as flai loads a project's, failing the test on any
// error-level finding or on a change that finds no text to replace.
func loadBoard(t *testing.T, path string, replace ...string) Workflow {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for i := 0; i+1 < len(replace); i += 2 {
		if !strings.Contains(content, replace[i]) {
			t.Fatalf("%s has no %q to replace", path, replace[i])
		}
		content = strings.ReplaceAll(content, replace[i], replace[i+1])
	}
	w, err := judgeFile(path, content)
	if err != nil {
		t.Fatalf("%s does not load: %v", path, err)
	}
	return *w
}

// S-1012, ADR-0394 choice 10: on the fixture, a story's lane is validating,
// entered from review by the move only flai serve and the operator make, and
// its runs are its own; whatever the lane is called, it is read by its role.
// No task has a lane, and no epic, whose move into validating any may make.
func TestLaneOnTheValidatingBoard(t *testing.T) {
	for _, c := range []struct {
		name, lane string
		w          Workflow
	}{
		{"validating", "validating", loadValidating(t)},
		{"renamed", "checking", loadBoard(t, validatingBoard, "validating", "checking")},
		{"this repository's board", "validating", loadBoard(t, repositoryBoard)},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := c.w
			lane, ok := w.Lane(TypeStory)
			if !ok {
				t.Fatal("the story has no lane")
			}
			if lane.State != c.lane || lane.Approve != "review" {
				t.Errorf("Lane(story) = %s approved in %s, want %s approved in review", lane.State, lane.Approve, c.lane)
			}
			if !slices.Equal(lane.Enter.From, []string{"review"}) || lane.Enter.To != c.lane || !slices.Equal(lane.Enter.By, []string{ByFlai, ByOperator}) {
				t.Errorf("Lane(story).Enter = %+v, want the move from review to %s by flai and the operator", lane.Enter, c.lane)
			}
			r := w.StateRuns(lane.State)
			if names, all := r.SuiteNames(); !slices.Equal(names, []string{"integration", "smoke"}) || all {
				t.Errorf("the lane runs suites %v, %v; want [integration smoke], false", names, all)
			}
			if !slices.Equal(r.Kluster, KlusterSteps) {
				t.Errorf("the lane runs kluster %v, want %v", r.Kluster, KlusterSteps)
			}
			if r := w.StateRuns("review"); r != nil {
				t.Errorf("review runs %+v, want nothing", r)
			}
			for _, typ := range []string{TypeTask, TypeEpic} {
				if lane, ok := w.Lane(typ); ok {
					t.Errorf("Lane(%s) = %+v, want none", typ, lane)
				}
			}
		})
	}
}

// S-1012, ADR-0394 choice 10: a workflow with no state of the lane's role
// has no lane: the baseline, the workflow package's and flai cmd's worked
// examples, and the fixture once its validating
// has no limit or is a state an agent may move a story into.
func TestNoLane(t *testing.T) {
	for _, c := range []struct {
		name string
		w    Workflow
	}{
		{"baseline", Baseline()},
		{"e2e-board.md", loadBoard(t, filepath.Join("testdata", "e2e-board.md"))},
		{"e2e-suites-board.md, whose integration has no limit", loadBoard(t, filepath.Join("..", "..", "cmd", "testdata", "e2e-suites-board.md"))},
		{"validating with no limit", loadBoard(t, validatingBoard, "kind: waiting, limit: true, runs:", "kind: waiting, runs:")},
		{"validating an agent moves into", loadBoard(t, validatingBoard, "types: [story], by: [flai, operator], ", "types: [story], ")},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, typ := range Types {
				if lane, ok := c.w.Lane(typ); ok {
					t.Errorf("Lane(%s) = %+v, want none", typ, lane)
				}
			}
		})
	}
}

// S-1013: this repository's board, which has the lane, runs the integration
// and smoke suites and the cluster's deploy and checks on entry into
// validating and nothing elsewhere: review runs nothing any more.
func TestStateRunsOnTheRepositoryBoard(t *testing.T) {
	w := loadBoard(t, repositoryBoard)
	for _, s := range w.Names() {
		r := w.StateRuns(s)
		if s != "validating" {
			if r != nil {
				t.Errorf("%s runs %+v, want nothing", s, r)
			}
			continue
		}
		names, all := r.SuiteNames()
		if !slices.Equal(r.Kluster, KlusterSteps) || !slices.Equal(names, []string{"integration", "smoke"}) || all || r.Line == 0 {
			t.Errorf("validating runs %+v, want kluster %v and the integration and smoke suites, on its line", r, KlusterSteps)
		}
	}
}
