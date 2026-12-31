package workitem

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/verifyrecord"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// storyInProgress makes S-0001 with criteria as its acceptance criteria and
// one task, and moves it to in-progress.
func storyInProgress(t *testing.T, r *Repo, criteria string) *Item {
	t.Helper()
	mustCreate(t, r, Epic, "E", "")
	s := mustCreate(t, r, Story, "S", "E-0001")
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n"+criteria, 1)
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	mustMove(t, r, s, Ready, "")
	mustMove(t, r, s, InProgress, "")
	mustCreate(t, r, Task, "T", "S-0001")
	s, err := r.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func criteriaWarning(warnings []string) string {
	for _, w := range warnings {
		if strings.Contains(w, "unticked acceptance criteria") {
			return w
		}
	}
	return ""
}

// warnOfCriteria is the baseline's board with the move to review warning of
// an unticked criterion, as it did until S-0969.
func warnOfCriteria(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Replace(string(data), "rebased, criteria-ticked,", "rebased, {rule: criteria-ticked, severity: warn},", 1)
	if text == string(data) {
		t.Fatal("the baseline's move to review lost its criteria-ticked rule")
	}
	return text
}

// S-0969, ADR-0379: no story reaches review with a criterion that is neither
// ticked nor waived: the move refuses, naming each by number, and writes
// nothing. A waived one lets it through, until the criterion is reworded.
func TestMoveToReviewRefusesACriterionNeitherTickedNorWaived(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [ ] one\n- [x] two\n- [ ] three\n")
	refusal := func(which string) string {
		return "rule: S-0001 cannot go to review while " + which + " neither ticked nor waived: tick each one you verified, with its evidence, with flai criteria tick S-0001 <n> --commit <rev> --file <path> --test \"<what>\" (or criteria_tick with evidence); for one you cannot verify, say why in the story's notes and ask the operator, on a thread on the story opened with ask_waiver (thread_open, or flai thread new --ask-waiver <n>), to waive it with flai criteria waive S-0001 <n> --reason \"<why>\" (ADR-0379)"
	}
	_, err := moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, refusal("acceptance criteria 1, 3 are"))
	if s.Status != InProgress {
		t.Errorf("a refused move changes nothing: %s", s.Status)
	}
	waive := func(words string) Waiver {
		return Waiver{Criterion: words, Reason: "r", By: "alex", At: "2026-12-15T20:00:00Z"}
	}
	s.Waivers = []Waiver{waive("one"), waive("three, as it was")}
	_, err = moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, refusal("acceptance criterion 3 is"))
	s.Waivers = append(s.Waivers, waive("three"))
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err)
}

// S-1070, ADR-0406: a criterion the operator waived holds the move to done no
// more than the move to review, and the move leaves its box unticked and its
// waiver in place. One that is neither ticked nor waived by its words as they
// are now refuses it.
func TestMoveToDoneRefusesACriterionNeitherTickedNorWaived(t *testing.T) {
	const refusal = "rule: S-0001 has unchecked acceptance criteria"
	for _, c := range []struct {
		name, criteria string
		waived         []string
		want           string // the refusal, "" when the story is done
	}{
		{"every one ticked", "- [x] one\n- [x] two\n", nil, ""},
		{"ticked or waived", "- [x] one\n- [ ] two\n", []string{"two"}, ""},
		{"every one waived", "- [ ] one\n- [ ] two\n", []string{"one", "two"}, ""},
		{"one waived and one not", "- [ ] one\n- [ ] two\n", []string{"one"}, refusal},
		{"reworded since it was waived", "- [x] one\n- [ ] two, reworded\n", []string{"two"}, refusal},
		{"no waiver", "- [x] one\n- [ ] two\n", nil, refusal},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newProject(t)
			s := storyInProgress(t, r, "- [x] in review\n")
			mustMove(t, r, s, Review, "")
			tk, _ := r.Get("T-0001")
			mustMove(t, r, tk, Cancelled, "not needed")
			s.Body = strings.Replace(s.Body, "- [x] in review\n", c.criteria, 1)
			for _, words := range c.waived {
				s.Waivers = append(s.Waivers, Waiver{Criterion: words, Reason: "r", By: "alex", At: "2026-12-15T20:00:00Z"})
			}
			w, err := moveWith(t, r, s, Done, MoveOptions{})
			if c.want != "" {
				refused(t, err, c.want)
				if s.Status != Review {
					t.Errorf("a refused move changes nothing: %s", s.Status)
				}
				return
			}
			letThrough(t, w, err)
			if s.Status != Done || !strings.Contains(s.Body, c.criteria) || len(s.Waivers) != len(c.waived) {
				t.Errorf("done changed the criteria or their waivers: %s %+v\n%s", s.Status, s.Waivers, s.Body)
			}
		})
	}
}

// S-0969: what the story's namespace shows ends the refusal where the move
// names kluster-verified, which is asked once, and a check that could not be
// made adds nothing to it.
func TestARefusedCriterionSaysWhatTheNamespaceShows(t *testing.T) {
	for _, c := range []struct {
		name string
		v    KlusterVerdict
		err  error
		ends string
	}{
		{"not deployed", KlusterVerdict{Applies: true, Warning: "w", Summary: "S-0001's namespace is not deployed"}, nil, "(ADR-0379); S-0001's namespace is not deployed"},
		{"passed", KlusterVerdict{Applies: true, Passed: true, Summary: "S-0001's namespace is checked"}, nil, "(ADR-0379); S-0001's namespace is checked"},
		{"nothing to judge", KlusterVerdict{}, nil, "(ADR-0379)"},
		{"not read", KlusterVerdict{}, errors.New("no record"), "(ADR-0379)"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newProject(t)
			s := storyInProgress(t, r, "- [ ] one\n")
			var asked []string
			_, err := moveWith(t, r, s, Review, MoveOptions{Kluster: klusterAnswer(c.v, c.err, &asked)})
			if err == nil || !strings.HasSuffix(err.Error(), c.ends) {
				t.Errorf("the refusal %v does not end %q", err, c.ends)
			}
			if len(asked) != 1 {
				t.Errorf("the check was asked %d times, want once", len(asked))
			}
		})
	}
}

// A project whose workflow file gives the rule the severity warn moves a
// story to review with a box unticked, and is told how many are neither
// ticked nor waived and what to do (S-0282, S-0969): only done refuses them.
func TestMoveToReviewWarnsOfUntickedCriteriaWhereTheFileSaysWarn(t *testing.T) {
	r := repoWithWorkflow(t, warnOfCriteria(t))
	s := storyInProgress(t, r, "- [ ] one\n- [x] two\n- [ ] three\n- [ ] four\n")
	s.Waivers = []Waiver{{Criterion: "four", Reason: "r", By: "alex", At: "2026-12-15T20:00:00Z"}}
	items, _ := r.List(false)
	warnings, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items})
	if err != nil {
		t.Fatalf("an unticked criterion must not refuse review: %v", err)
	}
	want := "S-0001 goes to review with unticked acceptance criteria (2 of 4): tick each one verified with flai criteria tick S-0001 <n>, and say in its notes why any other is left unticked"
	if got := criteriaWarning(warnings); got != want {
		t.Errorf("warning:\n got %q\nwant %q", got, want)
	}
}

func TestMoveToReviewWithEveryCriterionTickedDoesNotWarn(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [x] one\n- [X] two\n")
	items, _ := r.List(false)
	warnings, err := r.Move(s, Review, MoveOptions{Now: t0, Items: items})
	if err != nil {
		t.Fatal(err)
	}
	if w := criteriaWarning(warnings); w != "" {
		t.Errorf("every box ticked, yet: %q", w)
	}
}

func TestMoveTaskToReviewDoesNotWarnOfCriteria(t *testing.T) {
	r := newProject(t)
	storyInProgress(t, r, "- [ ] one\n")
	task, err := r.Get("T-0001")
	if err != nil {
		t.Fatal(err)
	}
	task.Body += "\n## Acceptance criteria\n- [ ] one\n"
	mustMove(t, r, task, Ready, "")
	mustMove(t, r, task, InProgress, "")
	items, _ := r.List(false)
	warnings, err := r.Move(task, Review, MoveOptions{Now: t0, Items: items})
	if err != nil {
		t.Fatal(err)
	}
	if w := criteriaWarning(warnings); w != "" {
		t.Errorf("a task has no criteria to tick, yet: %q", w)
	}
}

// I-0347: S-0678 was blocked, went to review, and was accepted with the
// interval open, so every close-out after it reported item.blocked-closed. A
// move to done or cancelled closes the interval at the move and warns.
func TestAClosingMoveClosesTheOpenBlockedInterval(t *testing.T) {
	for _, to := range []string{Done, Cancelled} {
		t.Run(to, func(t *testing.T) {
			r := newProject(t)
			s := storyInProgress(t, r, "- [x] one\n")
			task, err := r.Get("T-0001")
			if err != nil {
				t.Fatal(err)
			}
			mustMove(t, r, task, Ready, "")
			mustMove(t, r, task, InProgress, "")
			mustMove(t, r, task, Done, "")
			if err := BlockItem(s, "pause for urgent fix", t0); err != nil {
				t.Fatal(err)
			}
			items, _ := r.List(false)
			if to == Done {
				if _, err := r.Move(s, Review, MoveOptions{Now: t0.Add(time.Minute), Items: items}); err != nil {
					t.Fatal(err)
				}
				if !s.IsBlocked() {
					t.Fatal("a move to review must leave the block open")
				}
			}
			at := t0.Add(2 * time.Minute)
			warnings, err := r.Move(s, to, MoveOptions{Now: at, Items: items, Reason: "dropped"})
			if err != nil {
				t.Fatal(err)
			}
			if s.IsBlocked() {
				t.Fatalf("%s left the blocked interval open: %+v", to, s.Blocked)
			}
			if got, want := s.Blocked[0].Until, at.UTC().Format(TimeFormat); got != want {
				t.Errorf("until = %q, want the move's time %q", got, want)
			}
			want := "S-0001 was blocked (pause for urgent fix); the move to " + to + " closed its blocked interval"
			if !slices.Contains(warnings, want) {
				t.Errorf("warnings %q lack %q", warnings, want)
			}
		})
	}
}

// A closing move of an item that is not blocked says nothing of blocks.
func TestAClosingMoveOfAnUnblockedItemDoesNotWarnOfABlock(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [ ] one\n")
	items, _ := r.List(false)
	warnings, err := r.Move(s, Cancelled, MoveOptions{Now: t0, Items: items, Reason: "dropped"})
	if err != nil {
		t.Fatal(err)
	}
	for _, w := range warnings {
		if strings.Contains(w, "blocked") {
			t.Errorf("unexpected warning %q", w)
		}
	}
}

// I-0347: an interval left open on a closed item, as S-0678's was, closes at
// the item's close, not at now, and never before the interval began.
func TestUnblockOnAClosedItemClosesAtItsClose(t *testing.T) {
	closed := t0.Add(time.Hour)
	for _, c := range []struct {
		name, from, want string
	}{
		{"before the close", t0.Format(TimeFormat), closed.Format(TimeFormat)},
		{"after the close", closed.Add(time.Minute).Format(TimeFormat), closed.Add(time.Minute).Format(TimeFormat)},
	} {
		t.Run(c.name, func(t *testing.T) {
			it := &Item{ID: "S-0001", Status: Done,
				Transitions: []Transition{{To: Review, At: t0.Format(TimeFormat)}, {To: Done, At: closed.Format(TimeFormat)}},
				Blocked:     []Block{{From: c.from, Reason: "pause for urgent fix"}}}
			later := t0.Add(48 * time.Hour)
			if err := UnblockItem(it, later); err != nil {
				t.Fatal(err)
			}
			if it.IsBlocked() || it.Blocked[0].Until != c.want {
				t.Errorf("until = %q, want %q", it.Blocked[0].Until, c.want)
			}
			if it.Updated != later.Format(TimeFormat) {
				t.Errorf("updated = %q, want the write's time", it.Updated)
			}
		})
	}
}

// afterWarning is the warning a move to ready gives of an after: hold.
func afterWarning(warnings []string) string {
	for _, w := range warnings {
		if strings.Contains(w, "goes to ready held (after)") {
			return w
		}
	}
	return ""
}

// readyCandidate makes S-0002 under E-0001 with after and touches, and moves
// it to ready with the items as they are, returning the move's warnings.
func readyCandidate(t *testing.T, r *Repo, after, touches []string) []string {
	t.Helper()
	s := mustCreate(t, r, Story, "Waits", "E-0001")
	s.After, s.Touches = after, touches
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] one\n", 1)
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	items, _ := r.List(false)
	warnings, err := r.Move(s, Ready, MoveOptions{Now: t0, Items: items})
	if err != nil {
		t.Fatalf("a story with after: must not be refused ready: %v", err)
	}
	return warnings
}

// I-0285: a story moved to ready by hand while a story it names in after: was
// not done sat there for days, and the move said nothing (ADR-0279).
func TestMoveToReadyWarnsOfAfterHold(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [ ] one\n")
	s.Touches = []string{"a.go"}
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	got := afterWarning(readyCandidate(t, r, []string{"S-0001"}, []string{"b.go"}))
	want := "S-0002 goes to ready held (after): waits for S-0001 (in progress); starts when S-0001 is done; flai serve starts no agent for it until then"
	if got != want {
		t.Errorf("warning:\n got %q\nwant %q", got, want)
	}
}

func TestMoveToReadyAfterADoneStoryDoesNotWarn(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [x] one\n")
	s.Status = Done
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	if w := afterWarning(readyCandidate(t, r, []string{"S-0001"}, []string{"b.go"})); w != "" {
		t.Errorf("S-0001 is done, yet: %q", w)
	}
}

// An overlap alone does not warn on the move to ready: a trial merge may
// clear it at the next look (ADR-0230), and only the move to in-progress says
// so.
func TestMoveToReadyOnOverlapAloneDoesNotWarn(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [ ] one\n")
	s.Touches = []string{"a.go"}
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	for _, w := range readyCandidate(t, r, nil, []string{"a.go"}) {
		if strings.Contains(w, "goes to ready") {
			t.Errorf("an overlap alone warned: %q", w)
		}
	}
}

// otherWorkflow is a board unlike the baseline: review is renamed
// acceptance-review, keeping review as its alias, and testing sits between
// in-progress and it (ADR-0301 §6).
const otherWorkflow = `---
title: Board
updated: 2026-11-14
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: testing, kind: active, limit: true}
  - {name: acceptance-review, kind: waiting, limit: true, aliases: [review]}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: testing}
  - {from: testing, to: acceptance-review}
  - {from: acceptance-review, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: acceptance-review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: acceptance-review, to: in-progress, effects: [send-back]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress, testing], to: cancelled, effects: [cancel]}
  - {from: acceptance-review, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// repoWithWorkflow is a new project that runs the workflow file text in place
// of the baseline, for tests of what a board with renamed and added states
// does (ADR-0301).
func repoWithWorkflow(t *testing.T, text string) *Repo {
	t.Helper()
	w, p := workflow.Parse("design/workflows/board.md", text)
	if p != nil {
		t.Fatalf("the test's workflow does not parse: %s", p)
	}
	r := newProject(t)
	r.Workflow = &w
	return r
}

// S-0737: a repository given another workflow moves a story through the
// states that workflow has and the baseline lacks, records each move under
// the state's current name when the move names an alias, and refuses a move
// that workflow has no transition for, naming the moves it has; the
// baseline refuses the added state as no state at all.
func TestMoveFollowsTheRepositorysWorkflow(t *testing.T) {
	r := repoWithWorkflow(t, otherWorkflow)
	s := storyInProgress(t, r, "- [x] one\n")
	mustMove(t, r, s, "testing", "")
	mustMove(t, r, s, Review, "")
	got, err := r.Get(s.ID)
	if err != nil {
		t.Fatal(err)
	}
	var tos []string
	for _, tr := range got.Transitions {
		tos = append(tos, tr.To)
	}
	if want := []string{Ready, InProgress, "testing", "acceptance-review"}; got.Status != "acceptance-review" || !slices.Equal(tos, want) {
		t.Errorf("status %q, transitions %v; want acceptance-review and %v", got.Status, tos, want)
	}

	other := mustCreate(t, r, Story, "S2", "E-0001")
	other.Body = strings.Replace(other.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] one\n", 1)
	if err := r.Save(other); err != nil {
		t.Fatal(err)
	}
	mustMove(t, r, other, Ready, "")
	mustMove(t, r, other, InProgress, "")
	items, _ := r.List(false)
	_, err = r.Move(other, Review, MoveOptions{Now: t0, Items: items})
	if want := "rule: S-0002 cannot go from in-progress to acceptance-review (allowed: testing, ready, cancelled)"; err == nil || err.Error() != want {
		t.Errorf("in-progress to review under the other workflow: %v; want %q", err, want)
	}

	base := newProject(t)
	b := storyInProgress(t, base, "- [x] one\n")
	items, _ = base.List(false)
	if _, err := base.Move(b, "testing", MoveOptions{Now: t0, Items: items}); err == nil || !strings.Contains(err.Error(), `"testing" is not a state; use one of backlog, ready, in-progress, review, done, cancelled`) {
		t.Errorf("the baseline moved a story to testing: %v", err)
	}
}

// S-0737: Follows reads the baseline, a cascade-only move included: review
// to cancelled is no move of its own, only a cancellation's.
func TestFollowsReadsTheBaseline(t *testing.T) {
	for _, tc := range []struct {
		typ, from, to string
		want          bool
	}{
		{Story, Backlog, Ready, true},
		{Story, InProgress, Done, false},
		{Task, InProgress, Done, true},
		{Story, Review, Done, true},
		{Task, Review, Cancelled, false},
		{Story, Done, Review, false},
		{Story, InProgress, "testing", false},
	} {
		if got := Follows(tc.typ, tc.from, tc.to); got != tc.want {
			t.Errorf("Follows(%s, %s, %s) = %v, want %v", tc.typ, tc.from, tc.to, got, tc.want)
		}
	}
}

// S-0738: the tests below hold Repo.Move to the rules its workflow lists,
// in their order, each with today's words.

// statusRunner answers every git command with out and err, as git status in
// a story's worktree would.
type statusRunner struct {
	out string
	err error
}

func (s statusRunner) Run(string, string, ...string) (string, error) { return s.out, s.err }

func (s statusRunner) RunInput(string, string, string, ...string) (string, error) {
	return s.out, s.err
}

func (s statusRunner) LookPath(name string) (string, error) { return name, nil }

// dirtyWorktree gives the story a worktree whose git status answers out and
// err.
func dirtyWorktree(t *testing.T, r *Repo, id, out string, err error) {
	t.Helper()
	if e := os.MkdirAll(r.WorktreePath(id), 0o755); e != nil {
		t.Fatal(e)
	}
	r.Git = statusRunner{out: out, err: err}
}

// ruleStory makes a story under E-0001 with criteria as its acceptance
// criteria and touches, in backlog.
func ruleStory(t *testing.T, r *Repo, criteria string, touches ...string) *Item {
	t.Helper()
	s := mustCreate(t, r, Story, "S", "E-0001")
	s.Body = strings.Replace(s.Body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n"+criteria, 1)
	s.Touches = touches
	if err := r.Save(s); err != nil {
		t.Fatal(err)
	}
	return s
}

// moveWith is r.Move of it to to at t0, with the repository's items as they
// are and opt's other fields.
func moveWith(t *testing.T, r *Repo, it *Item, to string, opt MoveOptions) ([]string, error) {
	t.Helper()
	items, err := r.List(false)
	if err != nil {
		t.Fatal(err)
	}
	opt.Now, opt.Items = t0, items
	return r.Move(it, to, opt)
}

// refused fails the test unless err is the refusal want, word for word.
func refused(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || err.Error() != want {
		t.Errorf("refusal:\n got %v\nwant %s", err, want)
	}
}

// letThrough fails the test unless the move went through with the warnings
// want, in their order.
func letThrough(t *testing.T, warnings []string, err error, want ...string) {
	t.Helper()
	if err != nil {
		t.Fatalf("the move was refused: %v", err)
	}
	if !slices.Equal(warnings, want) {
		t.Errorf("warnings:\n got %q\nwant %q", warnings, want)
	}
}

// writeNarrative writes the story's narrative with body below its front
// matter.
func writeNarrative(t *testing.T, r *Repo, id, body string) {
	t.Helper()
	text := "---\nstream: " + id + "\ntitle: S\n---\n\n" + body
	if err := os.WriteFile(r.NarrativePath(id), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// headUnread is the baseline's warning, from verified, of a move to review
// whose story's head git did not read, saying why.
func headUnread(why string) string {
	return "moving S-0001 to review needs its last flai verify to have passed every suite at its branch's head, but its head was not read in .flai-cache/worktrees/S-0001: " + why + "; run flai verify S-0001, then move it again"
}

const reviewWithUnticked = "S-0001 goes to review with unticked acceptance criteria (1 of 2): tick each one verified with flai criteria tick S-0001 <n>, and say in its notes why any other is left unticked"

// Each rule the baseline refuses with refuses its move, in today's words.
func TestBaselineRulesRefuse(t *testing.T) {
	t.Run("criteria-present at backlog to ready", func(t *testing.T) {
		r := newProject(t)
		mustCreate(t, r, Epic, "E", "")
		s := mustCreate(t, r, Story, "S", "E-0001")
		_, err := moveWith(t, r, s, Ready, MoveOptions{})
		refused(t, err, "rule: a story needs an '## Acceptance criteria' section with at least one checkbox before it is ready")
	})
	t.Run("criteria-present at in-progress to ready", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [ ] one\n")
		s.Body = strings.Replace(s.Body, "- [ ] one\n", "", 1)
		_, err := moveWith(t, r, s, Ready, MoveOptions{})
		refused(t, err, "rule: a story needs an '## Acceptance criteria' section with at least one checkbox before it is ready")
	})
	t.Run("not-draft, and Finalize lets it through", func(t *testing.T) {
		r := newProject(t)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [ ] one\n")
		s.Draft = true
		_, err := moveWith(t, r, s, Ready, MoveOptions{})
		refused(t, err, "rule: S-0001 is a draft: finalize it first (flai edit S-0001 --no-draft, or flai move S-0001 ready --yes)")
		w, err := moveWith(t, r, s, Ready, MoveOptions{Finalize: true, By: "operator"})
		letThrough(t, w, err)
		if s.Draft || s.Status != Ready || s.Finalized == nil || s.Finalized.By != "operator" {
			t.Errorf("finalized move: draft %v, status %s, finalized %+v", s.Draft, s.Status, s.Finalized)
		}
	})
	t.Run("has-task", func(t *testing.T) {
		r := newProject(t)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [x] one\n")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, InProgress, "")
		_, err := moveWith(t, r, s, Review, MoveOptions{})
		refused(t, err, `rule: a story needs at least one task before it goes to review (flai task new --story S-0001 "...")`)
	})
	t.Run("no-open-question", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		writeNarrative(t, r, s.ID, "## Open questions\n- Which way?\n")
		_, err := moveWith(t, r, s, Review, MoveOptions{})
		refused(t, err, `rule: S-0001 has an open question in its narrative (`+r.NarrativePath(s.ID)+`): "Which way?"; it needs an answer before review (the operator answers it from the dashboard's inbox, or: flai stream answer S-0001 "Which way?" "<answer>")`)
	})
	t.Run("clean-worktree", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		dirtyWorktree(t, r, s.ID, " M flai/x.go\n?? docs/y.md\n", nil)
		_, err := moveWith(t, r, s, Review, MoveOptions{})
		want := "rule: the worktree .flai-cache/worktrees/S-0001 has uncommitted changes (flai/x.go, docs/y.md); commit them on story/S-0001, or discard them, before it goes to review"
		refused(t, err, want)
		if got := "rule: " + r.UncommittedRule(s.ID, []string{"flai/x.go", "docs/y.md"}, "it goes to review"); got != want {
			t.Errorf("the refusal is not UncommittedRule's text: %q", got)
		}
	})
	t.Run("criteria-ticked at done", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n- [x] two\n")
		mustMove(t, r, s, Review, "")
		s.Body = strings.Replace(s.Body, "- [x] one", "- [ ] one", 1)
		tk, _ := r.Get("T-0001")
		mustMove(t, r, tk, Cancelled, "not needed")
		_, err := moveWith(t, r, s, Done, MoveOptions{})
		refused(t, err, "rule: S-0001 has unchecked acceptance criteria")
	})
	t.Run("children-closed, a story's open task", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		mustMove(t, r, s, Review, "")
		_, err := moveWith(t, r, s, Done, MoveOptions{})
		refused(t, err, "rule: S-0001 cannot be done while T-0001 is backlog")
	})
	t.Run("children-closed, an epic's open story", func(t *testing.T) {
		r := newProject(t)
		e := mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [x] one\n")
		done := ruleStory(t, r, "- [x] one\n")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, InProgress, "")
		done.Status = Done
		if err := r.Save(done); err != nil {
			t.Fatal(err)
		}
		mustMove(t, r, e, Ready, "")
		mustMove(t, r, e, InProgress, "")
		mustMove(t, r, e, Review, "")
		_, err := moveWith(t, r, e, Done, MoveOptions{})
		refused(t, err, "rule: E-0001 cannot be done while S-0001 is in-progress")
		mustMove(t, r, s, Cancelled, "dropped")
		w, err := moveWith(t, r, e, Done, MoveOptions{})
		letThrough(t, w, err) // a done story and a cancelled one are closed
	})
	t.Run("reason-given", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		tk, _ := r.Get("T-0001")
		_, err := moveWith(t, r, tk, Cancelled, MoveOptions{})
		refused(t, err, "rule: moving T-0001 to cancelled needs --reason")
		_, err = moveWith(t, r, s, Cancelled, MoveOptions{Reason: "  "})
		refused(t, err, "rule: moving S-0001 to cancelled needs --reason")
		mustMove(t, r, s, Review, "")
		_, err = moveWith(t, r, s, InProgress, MoveOptions{})
		refused(t, err, "rule: moving S-0001 to in-progress needs --reason")
	})
	t.Run("parent-open", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		tk, _ := r.Get("T-0001")
		mustMove(t, r, tk, Cancelled, "gone")
		mustMove(t, r, s, Cancelled, "gone")
		_, err := moveWith(t, r, tk, Backlog, MoveOptions{})
		refused(t, err, "rule: T-0001 cannot go back to backlog while its parent S-0001 is cancelled; move S-0001 back first")
	})
}

// Each rule the baseline warns with lets its move through and says why.
func TestBaselineRulesWarn(t *testing.T) {
	t.Run("clean-worktree unread", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		dirtyWorktree(t, r, s.ID, "", errors.New("exit status 128"))
		w, err := moveWith(t, r, s, Review, MoveOptions{})
		letThrough(t, w, err, "S-0001's worktree was not checked for uncommitted changes: git status in .flai-cache/worktrees/S-0001: exit status 128",
			headUnread("exit status 128"))
	})
	t.Run("not-blocked at ready to in-progress", func(t *testing.T) {
		r := newProject(t)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [ ] one\n")
		mustMove(t, r, s, Ready, "")
		if err := BlockItem(s, "waiting", t0); err != nil {
			t.Fatal(err)
		}
		w, err := moveWith(t, r, s, InProgress, MoveOptions{})
		letThrough(t, w, err, "S-0001 has an open blocked interval")
	})
	t.Run("not-blocked at review to in-progress", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		mustMove(t, r, s, Review, "")
		if err := BlockItem(s, "waiting", t0); err != nil {
			t.Fatal(err)
		}
		w, err := moveWith(t, r, s, InProgress, MoveOptions{Reason: "redo"})
		letThrough(t, w, err, "S-0001 has an open blocked interval")
	})
	t.Run("not-blocked on a task", func(t *testing.T) {
		r := newProject(t)
		storyInProgress(t, r, "- [x] one\n")
		tk, _ := r.Get("T-0001")
		mustMove(t, r, tk, Ready, "")
		if err := BlockItem(tk, "waiting", t0); err != nil {
			t.Fatal(err)
		}
		w, err := moveWith(t, r, tk, InProgress, MoveOptions{})
		letThrough(t, w, err, "T-0001 has an open blocked interval")
	})
	t.Run("not-held", func(t *testing.T) {
		r := newProject(t)
		first := storyInProgress(t, r, "- [ ] one\n")
		first.Touches = []string{"a.go"}
		if err := r.Save(first); err != nil {
			t.Fatal(err)
		}
		s := ruleStory(t, r, "- [ ] one\n", "a.go")
		mustMove(t, r, s, Ready, "")
		w, err := moveWith(t, r, s, InProgress, MoveOptions{})
		letThrough(t, w, err, "S-0002 is held (overlap): touches a.go, which S-0001 (in progress) touches too; starts when S-0001 moves to review, is cancelled, or is sent back")
	})
	t.Run("after-done at in-progress to ready", func(t *testing.T) {
		r := newProject(t)
		first := storyInProgress(t, r, "- [ ] one\n")
		first.Touches = []string{"a.go"}
		if err := r.Save(first); err != nil {
			t.Fatal(err)
		}
		s := ruleStory(t, r, "- [ ] one\n", "b.go")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, InProgress, "")
		s.After = []string{"S-0001"}
		if err := r.Save(s); err != nil {
			t.Fatal(err)
		}
		w, err := moveWith(t, r, s, Ready, MoveOptions{})
		letThrough(t, w, err, "S-0002 goes to ready held (after): waits for S-0001 (in progress); starts when S-0001 is done; flai serve starts no agent for it until then")
	})
	t.Run("task-after", func(t *testing.T) {
		r := newProject(t)
		storyInProgress(t, r, "- [ ] one\n")
		tk := mustCreate(t, r, Task, "T2", "S-0001")
		tk.After = []string{"T-0001"}
		if err := r.Save(tk); err != nil {
			t.Fatal(err)
		}
		mustMove(t, r, tk, Ready, "")
		w, err := moveWith(t, r, tk, InProgress, MoveOptions{})
		letThrough(t, w, err, "T-0002 is waiting (after): waits for T-0001 (ready); ready to start when T-0001 is done or cancelled")
	})
}

// The rules run in the order the transition lists them: the first that
// refuses stops the move, and warnings come in the listed order, the WIP
// limit's last.
func TestMoveRunsTheRulesInTheirOrder(t *testing.T) {
	t.Run("refusals at in-progress to review", func(t *testing.T) {
		r := newProject(t)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [x] one\n")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, InProgress, "")
		writeNarrative(t, r, s.ID, "## Open questions\n- Which way?\n")
		dirtyWorktree(t, r, s.ID, " M a.go\n", nil)
		_, err := moveWith(t, r, s, Review, MoveOptions{})
		refused(t, err, `rule: a story needs at least one task before it goes to review (flai task new --story S-0001 "...")`)
		mustCreate(t, r, Task, "T", s.ID)
		_, err = moveWith(t, r, s, Review, MoveOptions{})
		if err == nil || !strings.HasPrefix(err.Error(), "rule: S-0001 has an open question in its narrative") {
			t.Errorf("no-open-question comes before clean-worktree: %v", err)
		}
		writeNarrative(t, r, s.ID, "## Open questions\n")
		_, err = moveWith(t, r, s, Review, MoveOptions{})
		refused(t, err, "rule: the worktree .flai-cache/worktrees/S-0001 has uncommitted changes (a.go); commit them on story/S-0001, or discard them, before it goes to review")
		r.Git = statusRunner{}
		w, err := moveWith(t, r, s, Review, MoveOptions{})
		letThrough(t, w, err, headUnread("git named no commit"))
	})
	t.Run("refusals at backlog to ready", func(t *testing.T) {
		r := newProject(t)
		mustCreate(t, r, Epic, "E", "")
		s := mustCreate(t, r, Story, "S", "E-0001")
		s.Draft = true
		_, err := moveWith(t, r, s, Ready, MoveOptions{})
		refused(t, err, "rule: a story needs an '## Acceptance criteria' section with at least one checkbox before it is ready")
	})
	t.Run("refusals at review to done", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		mustMove(t, r, s, Review, "")
		s.Body = strings.Replace(s.Body, "- [x] one", "- [ ] one", 1)
		_, err := moveWith(t, r, s, Done, MoveOptions{})
		refused(t, err, "rule: S-0001 cannot be done while T-0001 is backlog")
	})
	t.Run("warnings at ready to in-progress, the WIP limit last", func(t *testing.T) {
		r := newProject(t)
		first := storyInProgress(t, r, "- [ ] one\n")
		first.Touches = []string{"a.go"}
		if err := r.Save(first); err != nil {
			t.Fatal(err)
		}
		s := ruleStory(t, r, "- [ ] one\n", "a.go")
		mustMove(t, r, s, Ready, "")
		if err := BlockItem(s, "waiting", t0); err != nil {
			t.Fatal(err)
		}
		board, err := r.LoadBoard()
		if err != nil {
			t.Fatal(err)
		}
		board.WIPLimits[InProgress] = 1
		w, err := moveWith(t, r, s, InProgress, MoveOptions{Board: board})
		letThrough(t, w, err,
			"S-0002 has an open blocked interval",
			"S-0002 is held (overlap): touches a.go, which S-0001 (in progress) touches too; starts when S-0001 moves to review, is cancelled, or is sent back",
			"WIP limit for in-progress is 1, this makes 2")
	})
	t.Run("warnings at in-progress to review", func(t *testing.T) {
		r := repoWithWorkflow(t, warnOfCriteria(t))
		s := storyInProgress(t, r, "- [ ] one\n- [x] two\n")
		dirtyWorktree(t, r, s.ID, "", errors.New("exit status 128"))
		w, err := moveWith(t, r, s, Review, MoveOptions{})
		letThrough(t, w, err,
			"S-0001's worktree was not checked for uncommitted changes: git status in .flai-cache/worktrees/S-0001: exit status 128",
			reviewWithUnticked,
			headUnread("exit status 128"))
	})
}

// ownWorkflow is a board of the operator's own: not-blocked refuses where
// the baseline warns, has-task and criteria-ticked warn where it refuses,
// ready to backlog lists rules for stories that a task's move skips, and the
// moves the baseline gives reason-given, parent-open, and children-closed
// list none.
const ownWorkflow = `---
title: Board
updated: 2026-11-14
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit], rules: [criteria-present]}
  - {from: ready, to: in-progress, effects: [pull], rules: [{rule: not-blocked, severity: refuse}]}
  - {from: in-progress, to: review, rules: [{rule: has-task, severity: warn}]}
  - {from: review, to: done, types: [epic, story], by: [acceptance], effects: [accept], rules: [{rule: criteria-ticked, severity: warn}]}
  - {from: review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: review, to: in-progress, effects: [send-back]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog, rules: [has-task, criteria-present]}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel]}
  - {from: review, to: cancelled, by: [cascade], effects: [cancel]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// S-0738: a workflow of the operator's own sets each rule's severity, skips
// a rule for a type it does not apply to, and runs no rule a transition
// does not list.
func TestMoveRunsTheRepositorysOwnRules(t *testing.T) {
	t.Run("a warning rule set to refuse refuses with its warning", func(t *testing.T) {
		r := repoWithWorkflow(t, ownWorkflow)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [ ] one\n")
		mustMove(t, r, s, Ready, "")
		if err := BlockItem(s, "waiting", t0); err != nil {
			t.Fatal(err)
		}
		_, err := moveWith(t, r, s, InProgress, MoveOptions{})
		refused(t, err, "rule: S-0001 has an open blocked interval")
	})
	t.Run("a refusing rule set to warn lets the move through", func(t *testing.T) {
		r := repoWithWorkflow(t, ownWorkflow)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [ ] one\n- [x] two\n")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, InProgress, "")
		w, err := moveWith(t, r, s, Review, MoveOptions{})
		letThrough(t, w, err, `a story needs at least one task before it goes to review (flai task new --story S-0001 "...")`)
		w, err = moveWith(t, r, s, Done, MoveOptions{})
		letThrough(t, w, err, strings.Replace(reviewWithUnticked, " goes to review ", " goes to done ", 1))
	})
	t.Run("a rule is skipped for a type it does not apply to", func(t *testing.T) {
		r := repoWithWorkflow(t, ownWorkflow)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [ ] one\n")
		tk := mustCreate(t, r, Task, "T", s.ID)
		mustMove(t, r, tk, Ready, "")
		w, err := moveWith(t, r, tk, Backlog, MoveOptions{})
		letThrough(t, w, err) // has-task and criteria-present check stories alone
		lone := ruleStory(t, r, "- [ ] one\n")
		mustMove(t, r, lone, Ready, "")
		_, err = moveWith(t, r, lone, Backlog, MoveOptions{})
		refused(t, err, `rule: a story needs at least one task before it goes to backlog (flai task new --story S-0002 "...")`)
	})
	t.Run("a transition with no rules lets through what the baseline refuses", func(t *testing.T) {
		r := repoWithWorkflow(t, ownWorkflow)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [x] one\n")
		mustCreate(t, r, Task, "T", s.ID)
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, InProgress, "")
		mustMove(t, r, s, Review, "")
		w, err := moveWith(t, r, s, InProgress, MoveOptions{})
		letThrough(t, w, err) // reason-given
		mustMove(t, r, s, Review, "")
		w, err = moveWith(t, r, s, Done, MoveOptions{})
		letThrough(t, w, err) // children-closed: T-0001 is in backlog
		other := ruleStory(t, r, "- [ ] one\n")
		tk := mustCreate(t, r, Task, "T2", other.ID)
		w, err = moveWith(t, r, tk, Cancelled, MoveOptions{})
		letThrough(t, w, err) // reason-given
		if err := r.Save(tk); err != nil {
			t.Fatal(err)
		}
		mustMove(t, r, other, Cancelled, "")
		w, err = moveWith(t, r, tk, Backlog, MoveOptions{})
		letThrough(t, w, err) // parent-open: S-0002 is cancelled
	})
}

// skipBoard has newProject's repository run the baseline with each pair of
// old and new strings replaced once, as its own workflow file, and gives the
// file's text.
func skipBoard(t *testing.T, r *Repo, edits ...string) string {
	t.Helper()
	data, err := os.ReadFile("../workflow/baseline/board.md")
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for i := 0; i+1 < len(edits); i += 2 {
		if !strings.Contains(text, edits[i]) {
			t.Fatalf("the baseline lacks %q", edits[i])
		}
		text = strings.Replace(text, edits[i], edits[i+1], 1)
	}
	path := filepath.Join(r.Root, "design", "workflows", "board.md")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := r.ReloadFlow(); err != nil {
		t.Fatalf("the board is refused: %v", err)
	}
	return text
}

// skipWarning is the warning of a move of id to the state to that skipped
// rule, listed on line of the project's workflow file.
func skipWarning(id, to, rule string, line int) string {
	return fmt.Sprintf("%s goes to %s without rule %s, which this flai does not implement (design/workflows/board.md:%d, ADR-0427): upgrade flai to have it checked, or correct the rule's name", id, to, rule, line)
}

// S-1109 (I-0518, ADR-0427): a move by a transition that lists rules this
// flai lacks is made with a warning naming each, whatever severity the file
// gives it; the transition's other rules still refuse, and a move by another
// transition warns of nothing.
func TestAMoveSkipsAnUnknownRuleWithAWarning(t *testing.T) {
	captureWarnings(t)
	for _, entry := range []string{"signed-off", "{rule: signed-off, severity: warn}", "{rule: signed-off, severity: refuse}"} {
		t.Run(entry, func(t *testing.T) {
			r := newProject(t)
			skipBoard(t, r, "rules: [criteria-present, not-draft, after-done]}", "rules: ["+entry+", criteria-present, not-draft, after-done, two-looks]}")
			mustCreate(t, r, Epic, "E", "")
			s := mustCreate(t, r, Story, "S", "E-0001")
			body := s.Body
			s.Body = strings.Replace(body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n", 1)
			if w, err := moveWith(t, r, s, Ready, MoveOptions{}); err == nil || !strings.HasPrefix(err.Error(), "rule: ") || len(w) != 0 {
				t.Errorf("a story with no criteria: %q, %v; want criteria-present's refusal alone", w, err)
			}
			if s.Status != Backlog || len(s.Transitions) != 0 {
				t.Errorf("a refused move left the story %s with %d transitions", s.Status, len(s.Transitions))
			}
			s.Body = strings.Replace(body, "## Acceptance criteria\n- [ ]\n", "## Acceptance criteria\n- [ ] one\n", 1)
			w, err := moveWith(t, r, s, Ready, MoveOptions{})
			letThrough(t, w, err, skipWarning("S-0001", Ready, "signed-off", 13), skipWarning("S-0001", Ready, "two-looks", 13))
			w, err = moveWith(t, r, s, InProgress, MoveOptions{})
			letThrough(t, w, err)
		})
	}
}

// S-1109 (ADR-0427): the moves flai makes with a story's or an epic's say
// what they skipped too: the walk of the epic that follows its story, and
// each item a cancellation takes along.
func TestTheMovesThatGoWithAMoveNameTheRulesTheySkip(t *testing.T) {
	captureWarnings(t)
	r := followProject(t, Backlog, Backlog)
	text := skipBoard(t, r, "after-done]}", "after-done, signed-off]}", "task-after]}", "task-after, two-looks]}")
	for _, l := range []string{"signed-off", "two-looks"} {
		if strings.Count(text, l) != 1 {
			t.Fatalf("the board names %s %d times, want once", l, strings.Count(text, l))
		}
	}
	letThrough(t, move(t, r, "S-0001", Ready, "").Warnings, nil, skipWarning("S-0001", Ready, "signed-off", 13), skipWarning("E-0001", Ready, "signed-off", 13))

	r = newProject(t)
	mustCreate(t, r, Epic, "E", "")
	mustCreate(t, r, Story, "S", "E-0001")
	text = skipBoard(t, r, "rules: [reason-given]}", "rules: [reason-given, signed-off]}")
	line := 0
	for i, l := range strings.Split(text, "\n") {
		if strings.Contains(l, "signed-off") {
			line = i + 1
		}
	}
	res := move(t, r, "E-0001", Cancelled, "not wanted")
	if len(res.Cancelled) != 1 || res.Cancelled[0].ID != "S-0001" {
		t.Fatalf("the cancellation took %+v, want S-0001", res.Cancelled)
	}
	letThrough(t, res.Warnings, nil, skipWarning("E-0001", Cancelled, "signed-off", line), skipWarning("S-0001", Cancelled, "signed-off", line))
}

// S-1109 (ADR-0427): Transition, by which flai serve and the merge queue move
// a story without reading its warnings, logs each rule the move skipped, once,
// and no other warning.
func TestTransitionLogsTheRulesItSkips(t *testing.T) {
	logs := captureWarnings(t)
	r := followProject(t, Backlog, Backlog)
	skipBoard(t, r, "after-done]}", "after-done, signed-off]}", "not-draft,", "{rule: not-draft, severity: warn},")
	s, err := r.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	s.Draft = true
	logs.Reset()
	warnings, err := r.Transition(s, Ready, "flai", "", t1)
	if err != nil || len(warnings) != 3 {
		t.Fatalf("the move: %q, %v; want the draft's warning and one skipped rule for the story and for its epic", warnings, err)
	}
	for _, want := range []string{skipWarning("S-0001", Ready, "signed-off", 13), skipWarning("E-0001", Ready, "signed-off", 13)} {
		if n := strings.Count(logs.String(), want); n != 1 {
			t.Errorf("the log says %q %d times, want once:\n%s", want, n, logs.String())
		}
	}
	if n := strings.Count(logs.String(), "\n"); n != 2 {
		t.Errorf("the log has %d lines, want the two skipped rules alone:\n%s", n, logs.String())
	}
}

// Every rule of the vocabulary has its check, and nothing else has one.
func TestEveryRuleHasACheck(t *testing.T) {
	for _, rule := range workflow.Vocabulary {
		if ruleChecks[rule.Name] == nil {
			t.Errorf("rule %s has no check in ruleChecks", rule.Name)
		}
	}
	for name := range ruleChecks {
		if _, ok := workflow.LookupRule(name); !ok {
			t.Errorf("ruleChecks has %s, which workflow.Vocabulary lacks", name)
		}
	}
	if len(ruleChecks) != len(workflow.Vocabulary) {
		t.Errorf("ruleChecks has %d checks for %d rules", len(ruleChecks), len(workflow.Vocabulary))
	}
}

// S-0807: the tests below hold the verified rule (ADR-0312 §2) to the verify
// record at the story's branch's head.

// headRunner answers git rev-parse with head and every other git command,
// git status among them, with nothing, as a clean worktree at head would.
type headRunner struct{ head string }

func (h headRunner) Run(_, _ string, args ...string) (string, error) {
	if len(args) > 0 && args[0] == "rev-parse" {
		return h.head, nil
	}
	return "", nil
}

func (h headRunner) RunInput(dir, name, _ string, args ...string) (string, error) {
	return h.Run(dir, name, args...)
}

func (headRunner) LookPath(name string) (string, error) { return name, nil }

const (
	verifiedHead = "1111111aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	olderHead    = "2222222bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

// verifyStory is S-0001 in progress with its criteria ticked and a task, in
// a project whose move to review gives v, nil for the baseline's, with a
// worktree at verifiedHead.
func verifyStory(t *testing.T, v *workflow.Verify) (*Repo, *Item) {
	t.Helper()
	r := newProject(t)
	if v != nil {
		w := workflow.Baseline()
		for i, tr := range w.Transitions {
			if tr.To == Review && slices.Contains(tr.From, InProgress) {
				w.Transitions[i].Verify = v
			}
		}
		r.Workflow = &w
	}
	s := storyInProgress(t, r, "- [x] one\n")
	if err := os.MkdirAll(r.WorktreePath(s.ID), 0o755); err != nil {
		t.Fatal(err)
	}
	r.Git = headRunner{head: verifiedHead}
	return r, s
}

// suite is a suite's entry at commit, clean, whose tiers ended in the states
// given as name, state pairs; it passed when every tier passed.
func suite(name, commit string, tiers ...string) verifyrecord.Suite {
	s := verifyrecord.Suite{Name: name, Passed: true, Commit: commit, Clean: true}
	for i := 0; i+1 < len(tiers); i += 2 {
		state := verifyrecord.State(tiers[i+1])
		s.Tiers = append(s.Tiers, verifyrecord.Tier{Name: tiers[i], State: state})
		s.Passed = s.Passed && state == verifyrecord.Passed
	}
	return s
}

// keepRecord writes the record's verdict of S-0001 at commit: a clean run
// that passed when passed, holding suites.
func keepRecord(t *testing.T, r *Repo, commit string, passed bool, suites ...verifyrecord.Suite) {
	t.Helper()
	rec := verifyrecord.Record{Story: "S-0001", Commit: commit, Passed: passed, Clean: true, SuiteRuns: suites}
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	path := verifyrecord.CommitPath(r.CacheDir(), "S-0001", commit)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// notVerified is verified's text for S-0001's move to review needing what
// and failing for why.
func notVerified(what, why string) string {
	return "moving S-0001 to review needs its last flai verify to have passed " + what + " at its branch's head, but " + why + "; run flai verify S-0001, then move it again"
}

var (
	staticBehavior = &workflow.Verify{Suites: workflow.Suites{Names: []string{"static", "behavior"}}}
	everySuite     = &workflow.Verify{Suites: workflow.Suites{All: true}}
)

func TestVerifiedPassesWhenTheSuitesPassedAtTheHead(t *testing.T) {
	r, s := verifyStory(t, staticBehavior)
	keepRecord(t, r, verifiedHead, true,
		suite("static", verifiedHead, "gofmt", "passed", "vet", "passed"),
		suite("behavior", verifiedHead, "go-test", "passed"),
		suite("smoke", verifiedHead, "smoke", "failed"))
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err) // smoke is not a suite the move needs
}

func TestVerifiedRefusesASuiteThatDidNotPass(t *testing.T) {
	r, s := verifyStory(t, staticBehavior)
	keepRecord(t, r, verifiedHead, false,
		suite("static", verifiedHead, "gofmt", "passed", "vet", "passed"),
		suite("behavior", verifiedHead, "go-test", "failed", "go-race", "not-reached"))
	_, err := moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("suites static, behavior", "at 1111111 it did not pass behavior (0 of 2 tiers passed)"))
}

// A tier left to the merge queue runs in its batch, and the close-out passes
// without it (ADR-0174), so the move needs no more of it.
func TestVerifiedPassesASuiteLeftToTheMergeQueue(t *testing.T) {
	r, s := verifyStory(t, staticBehavior)
	keepRecord(t, r, verifiedHead, true,
		suite("static", verifiedHead, "gofmt", "passed"),
		suite("behavior", verifiedHead, "go-test", "passed", "integration", "queued"))
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err)
}

func TestVerifiedWarnsAtWarn(t *testing.T) {
	r, s := verifyStory(t, nil) // the baseline: every suite, at warn
	keepRecord(t, r, verifiedHead, false, suite("static", verifiedHead, "gofmt", "failed"))
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err, notVerified("every suite", "at 1111111 it did not pass static (0 of 1 tiers passed)"))
	if s.Status != Review {
		t.Errorf("the move at warn went through to %s, want review", s.Status)
	}
	other, o := verifyStory(t, nil)
	keepRecord(t, other, verifiedHead, true, suite("static", verifiedHead, "gofmt", "passed"))
	w, err = moveWith(t, other, o, Review, MoveOptions{})
	letThrough(t, w, err) // the warning is gone once every suite passed at the head
}

func TestVerifiedRefusesARecordAtAnOlderCommit(t *testing.T) {
	r, s := verifyStory(t, staticBehavior)
	keepRecord(t, r, olderHead, true,
		suite("static", olderHead, "gofmt", "passed"),
		suite("behavior", olderHead, "go-test", "passed"))
	_, err := moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("suites static, behavior", "flai verify recorded no run of it at its head 1111111"))
}

func TestVerifiedRefusesASuiteNotVerifiedCleanAtTheHead(t *testing.T) {
	r, s := verifyStory(t, staticBehavior)
	dirty := suite("behavior", verifiedHead, "go-test", "passed")
	dirty.Clean = false
	keepRecord(t, r, verifiedHead, true, suite("static", verifiedHead, "gofmt", "passed"), dirty)
	_, err := moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("suites static, behavior", "at 1111111 it did not pass behavior (its tiers passed, but not in a clean run at the head)"))
}

// A suite the record holds no entry of is one the story's paths select no
// tier of when the run passed, and is not verified when the run did not.
func TestVerifiedReadsAMissingSuiteByTheRun(t *testing.T) {
	r, s := verifyStory(t, staticBehavior)
	keepRecord(t, r, verifiedHead, true, suite("static", verifiedHead, "gofmt", "passed"))
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err)

	r, s = verifyStory(t, staticBehavior)
	keepRecord(t, r, verifiedHead, false, suite("static", verifiedHead, "gofmt", "passed"))
	_, err = moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("suites static, behavior", "at 1111111 it did not pass behavior (not in the record, whose run did not pass)"))
}

func TestVerifiedAllNeedsEverySuiteTheRecordHolds(t *testing.T) {
	r, s := verifyStory(t, everySuite)
	keepRecord(t, r, verifiedHead, false,
		suite("static", verifiedHead, "gofmt", "passed"),
		suite("smoke", verifiedHead, "smoke", "failed"))
	_, err := moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("every suite", "at 1111111 it did not pass smoke (0 of 1 tiers passed)"))

	r, s = verifyStory(t, everySuite)
	keepRecord(t, r, verifiedHead, false)
	_, err = moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("every suite", "its run at 1111111 did not pass"))

	r, s = verifyStory(t, everySuite)
	keepRecord(t, r, verifiedHead, true, suite("static", verifiedHead, "gofmt", "passed"), suite("smoke", verifiedHead, "smoke", "passed"))
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err)
}

func TestVerifiedRefusesAStoryWithNoWorktree(t *testing.T) {
	r, s := verifyStory(t, everySuite)
	if err := os.Remove(r.WorktreePath(s.ID)); err != nil {
		t.Fatal(err)
	}
	_, err := moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("every suite", "it has no worktree at .flai-cache/worktrees/S-0001"))
}

func TestVerifiedIsSkippedWithoutGit(t *testing.T) {
	r, s := verifyStory(t, everySuite)
	r.Git = nil
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err)
}

// A record written before suites were recorded groups its tiers by the
// manifest's suites.
func TestVerifiedGroupsAnOldRecordByTheManifestsSuites(t *testing.T) {
	r, s := verifyStory(t, &workflow.Verify{Suites: workflow.Suites{Names: []string{"static"}}})
	r.Manifest.Tests = []manifest.TestTier{{Name: "gofmt", Suite: "static"}, {Name: "vet", Suite: "static"}}
	rec := verifyrecord.Record{Story: "S-0001", Commit: verifiedHead, Passed: false, Clean: true, Steps: []verifyrecord.Step{
		{Name: "gofmt", Tier: true, State: verifyrecord.Passed}, {Name: "vet", Tier: true, State: verifyrecord.Failed}}}
	data, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	path := verifyrecord.CommitPath(r.CacheDir(), "S-0001", verifiedHead)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("suite static", "at 1111111 it did not pass static (1 of 2 tiers passed)"))
}

// The acceptance is not held by verified: S-0808 makes its gates read its
// verify (ADR-0312 §3).
func TestVerifiedDoesNotHoldTheAcceptance(t *testing.T) {
	r, s := verifyStory(t, nil)
	keepRecord(t, r, verifiedHead, true, suite("static", verifiedHead, "gofmt", "passed"))
	mustMove(t, r, s, Review, "")
	if err := os.RemoveAll(r.WorktreePath(s.ID)); err != nil {
		t.Fatal(err)
	}
	tk, _ := r.Get("T-0001")
	mustMove(t, r, tk, Cancelled, "not needed")
	w, err := moveWith(t, r, s, Done, MoveOptions{})
	letThrough(t, w, err)
}

// klusterAnswer is a KlusterCheck that answers v and err, counting in asked
// the stories it was asked of.
func klusterAnswer(v KlusterVerdict, err error, asked *[]string) KlusterCheck {
	return func(story string) (KlusterVerdict, error) {
		*asked = append(*asked, story)
		return v, err
	}
}

// S-0810, ADR-0312: Move evaluates kluster-verified with the move's
// KlusterCheck where the transition names it, at the rule's severity: the
// baseline warns on the move to review, a file that says refuse refuses, a
// transition that does not name it never asks, and a cluster that does not
// apply, or a check that could not be made, never holds the story (§5).
func TestMoveChecksKlusterVerifiedWithTheMovesCheck(t *testing.T) {
	notPassed := KlusterVerdict{Applies: true, Refusal: "S-0001's namespace is not deployed", Warning: "S-0001's namespace is not deployed; the move is made"}
	refusing := strings.Replace(otherWorkflow, "{from: in-progress, to: testing}", "{from: in-progress, to: testing, rules: [{rule: kluster-verified, severity: refuse}]}", 1)
	t.Run("the baseline warns on the move to review", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		w, err := moveWith(t, r, s, Review, MoveOptions{Kluster: klusterAnswer(notPassed, nil, &asked)})
		letThrough(t, w, err, notPassed.Warning)
		if !slices.Equal(asked, []string{"S-0001"}) {
			t.Errorf("the check was asked of %v, want S-0001", asked)
		}
	})
	t.Run("the baseline says nothing without a check", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		w, err := moveWith(t, r, s, Review, MoveOptions{})
		letThrough(t, w, err)
	})
	t.Run("a file that says refuse refuses", func(t *testing.T) {
		r := repoWithWorkflow(t, refusing)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		_, err := moveWith(t, r, s, "testing", MoveOptions{Kluster: klusterAnswer(notPassed, nil, &asked)})
		refused(t, err, "rule: "+notPassed.Refusal)
		if s.Status != InProgress {
			t.Errorf("a refused move changes nothing: %s", s.Status)
		}
	})
	for _, c := range []struct {
		name string
		v    KlusterVerdict
		err  error
		want []string
	}{
		{"a namespace that passed moves", KlusterVerdict{Applies: true, Passed: true}, nil, nil},
		{"no cluster to judge moves", KlusterVerdict{}, nil, nil},
		{"a check that could not be made warns and moves", KlusterVerdict{}, errors.New("the record does not parse"), []string{"S-0001 went to testing, but what its kluster namespace shows at its head was not read: the record does not parse"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := repoWithWorkflow(t, refusing)
			s := storyInProgress(t, r, "- [x] one\n")
			var asked []string
			w, err := moveWith(t, r, s, "testing", MoveOptions{Kluster: klusterAnswer(c.v, c.err, &asked)})
			letThrough(t, w, err, c.want...)
			if len(asked) != 1 {
				t.Errorf("the check was asked %d times, want once", len(asked))
			}
		})
	}
	t.Run("a transition that does not name it never asks", func(t *testing.T) {
		r := repoWithWorkflow(t, otherWorkflow)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		check := klusterAnswer(notPassed, nil, &asked)
		for _, to := range []string{"testing", Review} {
			w, err := moveWith(t, r, s, to, MoveOptions{Kluster: check})
			letThrough(t, w, err)
		}
		if len(asked) != 0 {
			t.Errorf("the check was asked of %v, want none", asked)
		}
	})
}

// I-0403: a move rule names the state the move goes to, not review, so on a
// workflow that puts the review rules on the move into an added state,
// testing, each refusal and warning names testing; on the baseline they
// still name review.
func TestMoveRulesNameTheStateTheMoveGoesTo(t *testing.T) {
	from := "  - {from: doing, to: testing}\n"
	if !strings.Contains(testFlowFile, from) {
		t.Fatalf("the fixture lost its move into testing, %q", from)
	}
	text := strings.Replace(testFlowFile, from, "  - {from: doing, to: testing, rules: [has-task, no-open-question, clean-worktree, {rule: criteria-ticked, severity: warn}]}\n", 1)
	// inDoing makes S-0001 with criteria, moves it to doing, and gives it a
	// task when task is true.
	inDoing := func(t *testing.T, criteria string, task bool) (*Repo, *Item) {
		t.Helper()
		r := repoWithWorkflow(t, text)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, criteria)
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, fixtureDoing, "")
		if task {
			mustCreate(t, r, Task, "T", s.ID)
		}
		return r, s
	}
	t.Run("has-task", func(t *testing.T) {
		r, s := inDoing(t, "- [x] one\n", false)
		_, err := moveWith(t, r, s, fixtureTesting, MoveOptions{})
		refused(t, err, `rule: a story needs at least one task before it goes to testing (flai task new --story S-0001 "...")`)
	})
	t.Run("no-open-question", func(t *testing.T) {
		r, s := inDoing(t, "- [x] one\n", true)
		writeNarrative(t, r, s.ID, "## Open questions\n- Which way?\n")
		_, err := moveWith(t, r, s, fixtureTesting, MoveOptions{})
		refused(t, err, `rule: S-0001 has an open question in its narrative (`+r.NarrativePath(s.ID)+`): "Which way?"; it needs an answer before testing (the operator answers it from the dashboard's inbox, or: flai stream answer S-0001 "Which way?" "<answer>")`)
	})
	t.Run("clean-worktree", func(t *testing.T) {
		r, s := inDoing(t, "- [x] one\n", true)
		dirtyWorktree(t, r, s.ID, " M flai/x.go\n", nil)
		_, err := moveWith(t, r, s, fixtureTesting, MoveOptions{})
		refused(t, err, "rule: the worktree .flai-cache/worktrees/S-0001 has uncommitted changes (flai/x.go); commit them on story/S-0001, or discard them, before it goes to testing")
	})
	t.Run("criteria-ticked", func(t *testing.T) {
		r, s := inDoing(t, "- [ ] one\n- [x] two\n", true)
		w, err := moveWith(t, r, s, fixtureTesting, MoveOptions{})
		letThrough(t, w, err, "S-0001 goes to testing with unticked acceptance criteria (1 of 2): tick each one verified with flai criteria tick S-0001 <n>, and say in its notes why any other is left unticked")
	})
}

// ADR-0359 §2, I-0429: under a move to review whose verify gives when
// {integration: ["flai/**"]}, the close-out of a story that changed only
// scripts/integration.sh leaves integration to the merge queue, queued, and
// the move passes; one that changed flai/x.go ran integration, and the move
// needs it passed.
func TestVerifiedJudgesASuiteVerifysWhenLeftToTheMergeQueue(t *testing.T) {
	when := &workflow.Verify{Suites: workflow.Suites{All: true}, When: map[string][]string{"integration": {"flai/**"}}}
	r, s := verifyStory(t, when)
	keepRecord(t, r, verifiedHead, true,
		suite("behavior", verifiedHead, "go-test", "passed"),
		suite("integration", verifiedHead, "integration", "queued"))
	w, err := moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err)

	r, s = verifyStory(t, when)
	keepRecord(t, r, verifiedHead, true,
		suite("behavior", verifiedHead, "go-test", "passed"),
		suite("integration", verifiedHead, "integration", "passed"))
	w, err = moveWith(t, r, s, Review, MoveOptions{})
	letThrough(t, w, err)

	r, s = verifyStory(t, when)
	keepRecord(t, r, verifiedHead, false,
		suite("behavior", verifiedHead, "go-test", "passed"),
		suite("integration", verifiedHead, "integration", "failed"))
	_, err = moveWith(t, r, s, Review, MoveOptions{})
	refused(t, err, "rule: "+notVerified("every suite", "at 1111111 it did not pass integration (0 of 1 tiers passed)"))
}

// rebaseAnswer is a RebaseCheck that answers why and err, recording each
// story it is asked of in asked.
func rebaseAnswer(why string, err error, asked *[]string) RebaseCheck {
	return func(story string) (string, error) {
		*asked = append(*asked, story)
		return why, err
	}
}

// S-1027: the baseline's move to review refuses a story whose branch has
// not rebased onto main, as the move's RebaseCheck says, and names what to
// do; a branch the check finds rebased moves; a check that could not be made
// warns and moves; with no check the rule says nothing; and a file that
// gives the rule warn warns.
func TestMoveChecksRebasedWithTheMovesCheck(t *testing.T) {
	const behind = "the branch does not contain main, 1 commit behind it, which changes paths outside flai's folders (wip/): flai/a.go"
	t.Run("a branch that lacks main's code is refused", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		_, err := moveWith(t, r, s, Review, MoveOptions{Rebase: rebaseAnswer(behind, nil, &asked)})
		refused(t, err, "rule: S-0001 cannot go to review until its branch has rebased onto the main branch: "+behind+"; run flai stream sync S-0001, resolve what it lists, and move it again")
		if s.Status != InProgress || !slices.Equal(asked, []string{"S-0001"}) {
			t.Errorf("status %s, asked of %v; want in-progress, asked of S-0001", s.Status, asked)
		}
	})
	t.Run("an unfinished rebase is refused", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		_, err := moveWith(t, r, s, Review, MoveOptions{Rebase: rebaseAnswer("a rebase is unfinished in its worktree .flai-cache/worktrees/S-0001", nil, &asked)})
		refused(t, err, "rule: S-0001 cannot go to review until its branch has rebased onto the main branch: a rebase is unfinished in its worktree .flai-cache/worktrees/S-0001; run flai stream sync S-0001, resolve what it lists, and move it again")
	})
	t.Run("a rebased branch moves", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		w, err := moveWith(t, r, s, Review, MoveOptions{Rebase: rebaseAnswer("", nil, &asked)})
		letThrough(t, w, err)
		if len(asked) != 1 {
			t.Errorf("the check was asked %d times, want once", len(asked))
		}
	})
	t.Run("a check that could not be made warns and moves", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		w, err := moveWith(t, r, s, Review, MoveOptions{Rebase: rebaseAnswer("", errors.New("no main branch"), &asked)})
		letThrough(t, w, err, "S-0001 went to review, but whether its branch has rebased onto the main branch was not read: no main branch")
	})
	t.Run("the baseline says nothing without a check", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		w, err := moveWith(t, r, s, Review, MoveOptions{})
		letThrough(t, w, err)
	})
	t.Run("a file that says warn warns", func(t *testing.T) {
		r := repoWithWorkflow(t, strings.Replace(otherWorkflow, "{from: in-progress, to: testing}", "{from: in-progress, to: testing, rules: [{rule: rebased, severity: warn}]}", 1))
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		w, err := moveWith(t, r, s, "testing", MoveOptions{Rebase: rebaseAnswer(behind, nil, &asked)})
		letThrough(t, w, err, "S-0001 goes to testing though its branch has not rebased onto the main branch: "+behind+"; run flai stream sync S-0001 and resolve what it lists")
	})
}

// laneWorkflow is the baseline with a validating lane after review, as this
// repository's board has it (ADR-0394): a story goes from review to validate,
// a waiting state too, and is accepted from there.
const laneWorkflow = `---
title: Board
updated: 2026-12-28
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: review, kind: waiting, limit: true}
  - {name: validate, kind: waiting, limit: true}
  - {name: done, kind: accepted}
  - {name: cancelled, kind: cancelled}
transitions:
  - {from: backlog, to: ready, effects: [commit]}
  - {from: ready, to: in-progress, effects: [pull]}
  - {from: in-progress, to: review, rules: [criteria-ticked]}
  - {from: review, to: validate, types: [epic, story]}
  - {from: validate, to: done, types: [epic, story], by: [acceptance], effects: [accept]}
  - {from: review, to: done, types: [task]}
  - {from: in-progress, to: done, types: [task]}
  - {from: review, to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: validate, to: in-progress, effects: [send-back], rules: [reason-given]}
  - {from: validate, to: review, types: [epic, story], rules: [reason-given]}
  - {from: in-progress, to: ready}
  - {from: ready, to: backlog}
  - {from: [backlog, ready, in-progress], to: cancelled, effects: [cancel], rules: [reason-given]}
  - {from: [review, validate], to: cancelled, by: [cascade], effects: [cancel], rules: [reason-given]}
  - {from: cancelled, to: backlog, effects: [reopen]}
---
`

// answeredResolver is an AnswerResolver that answers done and err,
// recording each story it is asked of, and the state it was asked in, in
// asked.
func answeredResolver(done Resolution, err error, asked *[]string) AnswerResolver {
	return func(story *Item) (Resolution, error) {
		*asked = append(*asked, story.ID+" "+story.Status)
		return done, err
	}
}

// transitionChecked is r.TransitionChecked of it to to at t0, by agent-S-0001,
// with the reason given and checks.
func transitionChecked(r *Repo, it *Item, to, reason string, checks MoveChecks) (*MoveResult, error) {
	return r.TransitionChecked(it, to, "agent-S-0001", reason, t0, false, checks)
}

// S-1062 criterion 3, ADR-0403 §3: a story's move from a state of the active
// kind into one of the waiting kind asks the move's AnswerResolver once, after
// its rules pass, and reports what it resolved and its warning; no other move
// asks it: not a task's, not a move back or along the lane, not one between
// two active states, and not one a rule refused.
func TestTheMoveToReviewAsksTheResolverAlone(t *testing.T) {
	done := Resolution{Threads: []string{"TH-0001"}, Undo: func() error { return nil }, Warning: "the narrative was not mirrored"}
	t.Run("the baseline's move to review", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		task, err := r.Get("T-0001")
		if err != nil {
			t.Fatal(err)
		}
		var asked []string
		checks := MoveChecks{ResolveAnswered: answeredResolver(done, nil, &asked)}
		for _, to := range []string{Ready, InProgress, Review} {
			if _, err := transitionChecked(r, task, to, "", checks); err != nil {
				t.Fatal(err)
			}
		}
		res, err := transitionChecked(r, s, Review, "", checks)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(asked, []string{"S-0001 review"}) || !slices.Equal(res.ResolvedThreads, []string{"TH-0001"}) || !slices.Contains(res.Warnings, done.Warning) {
			t.Errorf("asked of %v, resolved %v, warnings %q; want S-0001 asked once at its move to review, TH-0001, and the resolver's warning", asked, res.ResolvedThreads, res.Warnings)
		}
		for _, back := range []struct{ to, reason string }{{InProgress, "tests missing"}, {Ready, ""}} {
			if _, err := transitionChecked(r, s, back.to, back.reason, checks); err != nil {
				t.Fatal(err)
			}
		}
		if len(asked) != 1 {
			t.Errorf("moves back asked the resolver: %v", asked)
		}
	})
	t.Run("a move a rule refuses", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [ ] one\n")
		var asked []string
		if _, err := transitionChecked(r, s, Review, "", MoveChecks{ResolveAnswered: answeredResolver(done, nil, &asked)}); err == nil || !strings.Contains(err.Error(), "neither ticked nor waived") {
			t.Fatalf("an unticked criterion must refuse the move: %v", err)
		}
		if len(asked) != 0 {
			t.Errorf("a refused move asked the resolver: %v", asked)
		}
	})
	t.Run("a validating lane after review", func(t *testing.T) {
		r := repoWithWorkflow(t, laneWorkflow)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		checks := MoveChecks{ResolveAnswered: answeredResolver(done, nil, &asked)}
		for _, mv := range []struct{ to, reason string }{{Review, ""}, {"validate", ""}, {Review, "landing refused"}, {"validate", ""}, {InProgress, "checks failed"}} {
			if _, err := transitionChecked(r, s, mv.to, mv.reason, checks); err != nil {
				t.Fatalf("move to %s: %v", mv.to, err)
			}
		}
		if !slices.Equal(asked, []string{"S-0001 review"}) {
			t.Errorf("asked of %v; want S-0001 once, at its move to review, never along the lane", asked)
		}
	})
	t.Run("a board with a state of its own before review", func(t *testing.T) {
		r := repoWithWorkflow(t, otherWorkflow)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		checks := MoveChecks{ResolveAnswered: answeredResolver(done, nil, &asked)}
		for _, to := range []string{"testing", Review} {
			if _, err := transitionChecked(r, s, to, "", checks); err != nil {
				t.Fatalf("move to %s: %v", to, err)
			}
		}
		if !slices.Equal(asked, []string{"S-0001 acceptance-review"}) {
			t.Errorf("asked of %v; want S-0001 once, at its move into acceptance-review, not into testing", asked)
		}
	})
	t.Run("TransitionAll passes no resolver", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		res, err := r.TransitionAll(s, Review, "flai", "", t0, false)
		if err != nil || len(res.ResolvedThreads) != 0 {
			t.Errorf("TransitionAll: %v, resolved %v; want the move and nothing resolved", err, res.ResolvedThreads)
		}
	})
}

// S-1062 criterion 5, ADR-0403 §3: a resolve that fails refuses the move with
// its error, which names the thread, and saves nothing: the story stays in
// progress, in its file as on the board.
func TestAFailedResolveRefusesTheMoveToReview(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [x] one\n")
	before, err := os.ReadFile(s.Path)
	if err != nil {
		t.Fatal(err)
	}
	board, err := os.ReadFile(filepath.Join(r.KanbanDir(), BoardFile))
	if err != nil {
		t.Fatal(err)
	}
	var asked []string
	_, err = transitionChecked(r, s, Review, "", MoveChecks{ResolveAnswered: answeredResolver(Resolution{}, errors.New("resolve TH-0001, answered by alex at 2026-09-15T19:00:00Z: permission denied; no thread was resolved"), &asked)})
	refused(t, err, "S-0001 stays in-progress: resolve TH-0001, answered by alex at 2026-09-15T19:00:00Z: permission denied; no thread was resolved")
	if after, _ := os.ReadFile(s.Path); string(after) != string(before) {
		t.Errorf("the story's file changed:\n%s", after)
	}
	if after, _ := os.ReadFile(filepath.Join(r.KanbanDir(), BoardFile)); string(after) != string(board) {
		t.Errorf("the board changed:\n%s", after)
	}
}

// ADR-0403 §3: a save of the move that fails after the resolve opens the
// threads it resolved again, and says so, or says that it could not.
func TestASaveThatFailsAfterTheResolveUndoesIt(t *testing.T) {
	for _, tc := range []struct {
		name    string
		undoErr error
		says    string
	}{
		{"the undo opens them again", nil, "the threads resolved with the move (TH-0001, TH-0002) are open again as they were"},
		{"the undo fails", errors.New("write back TH-0002: denied"), "and the threads resolved with the move (TH-0001, TH-0002) could not all be opened again: write back TH-0002: denied"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newProject(t)
			s := storyInProgress(t, r, "- [x] one\n")
			undone := 0
			resolver := func(story *Item) (Resolution, error) {
				// another writer moves the story meanwhile, so that the
				// move's save of it conflicts
				data, err := os.ReadFile(story.Path)
				if err != nil {
					return Resolution{}, err
				}
				if err := os.WriteFile(story.Path, []byte(strings.Replace(string(data), "status: in-progress", "status: ready", 1)), 0o644); err != nil {
					return Resolution{}, err
				}
				return Resolution{Threads: []string{"TH-0001", "TH-0002"}, Undo: func() error { undone++; return tc.undoErr }}, nil
			}
			_, err := transitionChecked(r, s, Review, "", MoveChecks{ResolveAnswered: resolver})
			var conflict *ConflictError
			if !errors.As(err, &conflict) || !strings.Contains(err.Error(), tc.says) {
				t.Fatalf("the move's failed save: %v; want a conflict saying %q", err, tc.says)
			}
			if undone != 1 {
				t.Errorf("the undo ran %d times, want once", undone)
			}
		})
	}
}

// evMoveAnswer is an EvidenceCheck that answers why of each entry by its
// criterion's words, and err, recording in asked the words it was asked of.
func evMoveAnswer(why map[string]string, err error, asked *[]string) EvidenceCheck {
	return func(story string, e Evidence) (string, error) {
		*asked = append(*asked, story+": "+e.Criterion)
		return why[e.Criterion], err
	}
}

// evMoveEntry is evidence of the criterion with these words, of a commit
// and a file.
func evMoveEntry(words string) Evidence {
	return Evidence{Criterion: words, Commit: strings.Repeat("a", 40), Files: []string{"flai/x.go"}, Test: "go test ./x", By: "agent-S-0001", At: "2026-12-28T20:00:00Z"}
}

// evMoveStale is the refusal's words of evidence that no longer holds, after
// "while " or "though ", for one criterion or more.
func evMoveStale(many bool, why string) string {
	which, them := "criterion", "it"
	if many {
		which, them = "criteria", "each"
	}
	return "the evidence of a ticked acceptance " + which + " no longer holds at its branch's head: " + why + "; check " + them + " again at the head and tick it again with evidence from the head (criteria_tick with evidence, or flai criteria tick S-0001 <n> --commit <rev> --file <path> --test \"<what>\") (ADR-0404)"
}

// S-1064 criterion 3, ADR-0404 §4, §5: the move to review refuses a story
// with a ticked criterion whose evidence the move's EvidenceCheck finds no
// longer holds at the branch's head, naming each by number and why, and
// says to tick it again from the head; evidence that holds, a ticked
// criterion with none, or no check lets it through; a check that could not
// be made warns and lets it through; the acceptance does not judge it; and an
// entry naming a task holds while the task is done.
func TestMoveChecksTheEvidenceOfTickedCriteria(t *testing.T) {
	const commitGone = "names commit aaaaaaa, which is not story/S-0001's head or an ancestor of it"
	const fileGone = "names flai/x.go, which story/S-0001 no longer changes against the main branch"
	t.Run("evidence that no longer holds is refused, naming each criterion", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n- [x] two\n- [x] three\n")
		s.Evidence = []Evidence{evMoveEntry("one"), evMoveEntry("two"), evMoveEntry("three")}
		var asked []string
		_, err := moveWith(t, r, s, Review, MoveOptions{Evidence: evMoveAnswer(map[string]string{"one": commitGone, "three": fileGone}, nil, &asked)})
		refused(t, err, "rule: S-0001 cannot go to review while "+evMoveStale(true, "criterion 1 "+commitGone+"; criterion 3 "+fileGone))
		if s.Status != InProgress || !slices.Equal(asked, []string{"S-0001: one", "S-0001: two", "S-0001: three"}) {
			t.Errorf("status %s, asked of %v; want in-progress, asked of each entry", s.Status, asked)
		}
	})
	t.Run("an unticked criterion and stale evidence are refused together", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [ ] one\n- [x] two\n")
		s.Evidence = []Evidence{evMoveEntry("two")}
		var asked []string
		_, err := moveWith(t, r, s, Review, MoveOptions{Evidence: evMoveAnswer(map[string]string{"two": commitGone}, nil, &asked)})
		refused(t, err, "rule: S-0001 cannot go to review while acceptance criterion 1 is neither ticked nor waived: tick each one you verified, with its evidence, with flai criteria tick S-0001 <n> --commit <rev> --file <path> --test \"<what>\" (or criteria_tick with evidence); for one you cannot verify, say why in the story's notes and ask the operator, on a thread on the story opened with ask_waiver (thread_open, or flai thread new --ask-waiver <n>), to waive it with flai criteria waive S-0001 <n> --reason \"<why>\" (ADR-0379); and "+evMoveStale(false, "criterion 2 "+commitGone))
	})
	t.Run("evidence that holds moves", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		s.Evidence = []Evidence{evMoveEntry("one")}
		var asked []string
		w, err := moveWith(t, r, s, Review, MoveOptions{Evidence: evMoveAnswer(nil, nil, &asked)})
		letThrough(t, w, err)
		if len(asked) != 1 {
			t.Errorf("the check was asked %v, want once", asked)
		}
	})
	t.Run("a ticked criterion with no evidence moves", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		var asked []string
		w, err := moveWith(t, r, s, Review, MoveOptions{Evidence: evMoveAnswer(map[string]string{"one": commitGone}, nil, &asked)})
		letThrough(t, w, err)
		if len(asked) != 0 {
			t.Errorf("the check was asked %v, want never", asked)
		}
	})
	t.Run("without a check a commit and files are not judged", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		s.Evidence = []Evidence{evMoveEntry("one")}
		w, err := moveWith(t, r, s, Review, MoveOptions{})
		letThrough(t, w, err)
	})
	t.Run("a check that could not be made warns and moves", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n- [x] two\n")
		s.Evidence = []Evidence{evMoveEntry("one"), evMoveEntry("two")}
		var asked []string
		w, err := moveWith(t, r, s, Review, MoveOptions{Evidence: evMoveAnswer(nil, errors.New("git cannot read the worktree"), &asked)})
		letThrough(t, w, err, "S-0001 went to review, but whether the evidence of its ticked acceptance criteria holds at its branch's head was not read: git cannot read the worktree")
		if len(asked) != 1 {
			t.Errorf("the check was asked %v, want once: its error ends the asking", asked)
		}
	})
	t.Run("a file that says warn warns", func(t *testing.T) {
		r := repoWithWorkflow(t, warnOfCriteria(t))
		s := storyInProgress(t, r, "- [x] one\n")
		s.Evidence = []Evidence{evMoveEntry("one")}
		var asked []string
		w, err := moveWith(t, r, s, Review, MoveOptions{Evidence: evMoveAnswer(map[string]string{"one": fileGone}, nil, &asked)})
		letThrough(t, w, err, "S-0001 goes to review though "+evMoveStale(false, "criterion 1 "+fileGone))
	})
	t.Run("the acceptance does not judge the evidence", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		mustMove(t, r, s, Review, "")
		tk, _ := r.Get("T-0001")
		mustMove(t, r, tk, Cancelled, "not needed")
		s.Evidence = []Evidence{evMoveEntry("one")}
		var asked []string
		w, err := moveWith(t, r, s, Done, MoveOptions{Evidence: evMoveAnswer(map[string]string{"one": commitGone}, nil, &asked)})
		letThrough(t, w, err)
		if len(asked) != 0 {
			t.Errorf("the check was asked %v, want never", asked)
		}
	})
	t.Run("an entry naming a task holds while the task is done", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		s.Formula = "fix"
		s.Evidence = []Evidence{{Criterion: "one", Task: "T-0001", By: "flai", At: "2026-12-28T20:00:00Z"}}
		var asked []string
		check := MoveOptions{Evidence: evMoveAnswer(map[string]string{"one": commitGone}, nil, &asked)}
		tk, _ := r.Get("T-0001")
		mustMove(t, r, tk, Ready, "")
		mustMove(t, r, tk, InProgress, "")
		_, err := moveWith(t, r, s, Review, check)
		refused(t, err, "rule: S-0001 cannot go to review while "+evMoveStale(false, "criterion 1 names task T-0001, which is in-progress, not done or cancelled"))
		s.Evidence[0].Task = "T-0009"
		_, err = moveWith(t, r, s, Review, check)
		refused(t, err, "rule: S-0001 cannot go to review while "+evMoveStale(false, "criterion 1 names task T-0009, which is not one of S-0001's tasks"))
		s.Evidence[0].Task = "T-0001"
		mustMove(t, r, tk, Done, "")
		w, err := moveWith(t, r, s, Review, check)
		letThrough(t, w, err)
		if len(asked) != 0 {
			t.Errorf("the check was asked %v of an entry naming a task, want never", asked)
		}
	})
}

// ADR-0410 §1, S-1067: no-open-question reads, beside the narrative's own
// questions, every thread not resolved that the move's ThreadCheck lists on
// the story, on one of its tasks, or on its narrative, and refuses the move
// naming each, its title, and whom it awaits; it passes over each the move to
// review resolves itself, refuses on a thread that cannot be read, saying
// so, and without a ThreadCheck reads the narrative alone.
func TestNoOpenQuestionReadsTheThreadsOnTheStory(t *testing.T) {
	lists := func(list []OpenThread, err error) ThreadCheck {
		return func(*Item) ([]OpenThread, error) { return list, err }
	}
	sentBack := OpenThread{ID: "TH-0002", Title: "Acceptance sent back: fix it", Awaits: "S-0001's agent (agent-S-0001)", AtReview: true}
	asked := OpenThread{ID: "TH-0003", Title: "Which way?", Awaits: "the operator"}
	planners := OpenThread{ID: "TH-0004", Title: "Split it?", Awaits: "S-0001's agent (agent-S-0001)"}
	settle := `; answer each that awaits its agent and resolve each whose answer is carried out (thread_resolve, or flai thread resolve <id> --reason "<what was done>"), and S-0001 stays in-progress until the operator settles each that awaits them (ADR-0410)`
	t.Run("an open thread refuses, naming it and whom it awaits", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		_, err := moveWith(t, r, s, Review, MoveOptions{OpenThreads: lists([]OpenThread{asked}, nil)})
		refused(t, err, `rule: S-0001 cannot go to review while a thread on it, on one of its tasks, or on its narrative is not resolved: TH-0003 "Which way?" awaits the operator`+settle)
	})
	t.Run("each thread that holds the move is named, and the one the move resolves is not", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		_, err := moveWith(t, r, s, Review, MoveOptions{OpenThreads: lists([]OpenThread{sentBack, asked, planners}, nil)})
		refused(t, err, `rule: S-0001 cannot go to review while threads on it, on its tasks, or on its narrative are not resolved: TH-0003 "Which way?" awaits the operator; TH-0004 "Split it?" awaits S-0001's agent (agent-S-0001)`+settle)
	})
	t.Run("passes with every thread resolved", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		if _, err := moveWith(t, r, s, Review, MoveOptions{OpenThreads: lists(nil, nil)}); err != nil {
			t.Fatalf("the move was refused: %v", err)
		}
	})
	t.Run("passes over the threads the move to review resolves", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		answered := OpenThread{ID: "TH-0005", Title: "Which name?", Awaits: "S-0001's agent (agent-S-0001)", AtReview: true}
		if _, err := moveWith(t, r, s, Review, MoveOptions{OpenThreads: lists([]OpenThread{sentBack, answered}, nil)}); err != nil {
			t.Fatalf("the move was refused: %v", err)
		}
	})
	t.Run("a thread that cannot be read refuses, saying so", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		_, err := moveWith(t, r, s, Review, MoveOptions{OpenThreads: lists(nil, errors.New("wip/threads/TH-0009-x.md: no front matter"))})
		refused(t, err, "rule: S-0001 cannot go to review while the threads that may be on it cannot be read: wip/threads/TH-0009-x.md: no front matter; fix or remove the thread file it names and move S-0001 again (ADR-0410)")
	})
	t.Run("the narrative's question and a thread are both named", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		writeNarrative(t, r, s.ID, "## Open questions\n- Which way?\n")
		_, err := moveWith(t, r, s, Review, MoveOptions{OpenThreads: lists([]OpenThread{asked}, nil)})
		refused(t, err, `rule: S-0001 has an open question in its narrative (`+r.NarrativePath(s.ID)+`): "Which way?"; it needs an answer before review (the operator answers it from the dashboard's inbox, or: flai stream answer S-0001 "Which way?" "<answer>"); and S-0001 cannot go to review while a thread on it, on one of its tasks, or on its narrative is not resolved: TH-0003 "Which way?" awaits the operator`+settle)
	})
	t.Run("without a ThreadCheck the threads are not read", func(t *testing.T) {
		r := newProject(t)
		s := storyInProgress(t, r, "- [x] one\n")
		if _, err := moveWith(t, r, s, Review, MoveOptions{}); err != nil {
			t.Fatalf("the move was refused: %v", err)
		}
	})
	t.Run("a workflow whose move does not name the rule reads no thread", func(t *testing.T) {
		r := repoWithWorkflow(t, testFlowFile)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [x] one\n")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, fixtureDoing, "")
		asks := 0
		check := func(*Item) ([]OpenThread, error) { asks++; return []OpenThread{asked}, nil }
		if _, err := moveWith(t, r, s, fixtureTesting, MoveOptions{OpenThreads: check}); err != nil {
			t.Fatalf("the move was refused: %v", err)
		}
		if asks != 0 {
			t.Errorf("the ThreadCheck was asked %d times on a move without the rule", asks)
		}
	})
	t.Run("on a move that is not to review, a thread the move to review resolves holds it", func(t *testing.T) {
		text := strings.Replace(testFlowFile, "  - {from: doing, to: testing}\n", "  - {from: doing, to: testing, rules: [no-open-question]}\n", 1)
		r := repoWithWorkflow(t, text)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [x] one\n")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, fixtureDoing, "")
		_, err := moveWith(t, r, s, fixtureTesting, MoveOptions{OpenThreads: lists([]OpenThread{sentBack}, nil)})
		refused(t, err, `rule: S-0001 cannot go to testing while a thread on it, on one of its tasks, or on its narrative is not resolved: TH-0002 "Acceptance sent back: fix it" awaits S-0001's agent (agent-S-0001); answer each that awaits its agent and resolve each whose answer is carried out (thread_resolve, or flai thread resolve <id> --reason "<what was done>"), and S-0001 stays doing until the operator settles each that awaits them (ADR-0410)`)
	})
	t.Run("at the severity warn, a thread warns and lets the move through", func(t *testing.T) {
		text := strings.Replace(testFlowFile, "rules: [has-task, no-open-question, clean-worktree,", "rules: [has-task, {rule: no-open-question, severity: warn}, clean-worktree,", 1)
		r := repoWithWorkflow(t, text)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [x] one\n")
		mustMove(t, r, s, Ready, "")
		mustMove(t, r, s, fixtureDoing, "")
		mustCreate(t, r, Task, "T", s.ID)
		w, err := moveWith(t, r, s, Review, MoveOptions{OpenThreads: lists([]OpenThread{asked}, nil)})
		letThrough(t, w, err, `S-0001 cannot go to review while a thread on it, on one of its tasks, or on its narrative is not resolved: TH-0003 "Which way?" awaits the operator; answer each that awaits its agent and resolve each whose answer is carried out (thread_resolve, or flai thread resolve <id> --reason "<what was done>"), and S-0001 stays doing until the operator settles each that awaits them (ADR-0410)`)
	})
}

// ADR-0410 §1: TransitionChecked hands the move's ThreadCheck to the rule, so
// the move to review is refused, and nothing is written, while a thread
// holds it; and passes once none does.
func TestTransitionCheckedReadsTheThreadsOnTheStory(t *testing.T) {
	r := newProject(t)
	s := storyInProgress(t, r, "- [x] one\n")
	held := []OpenThread{{ID: "TH-0001", Title: "Which way?", Awaits: "the operator"}}
	checks := MoveChecks{OpenThreads: func(*Item) ([]OpenThread, error) { return held, nil }}
	if _, err := r.TransitionChecked(s, Review, "agent-S-0001", "", t0, false, checks); err == nil || !strings.Contains(err.Error(), `TH-0001 "Which way?" awaits the operator`) {
		t.Fatalf("the move was not refused over TH-0001: %v", err)
	}
	if got, _ := r.Get(s.ID); got.Status != InProgress {
		t.Fatalf("the refused move left S-0001 %s", got.Status)
	}
	held = nil
	if _, err := r.TransitionChecked(s, Review, "agent-S-0001", "", t0, false, checks); err != nil {
		t.Fatalf("the move was refused with no thread holding it: %v", err)
	}
}
