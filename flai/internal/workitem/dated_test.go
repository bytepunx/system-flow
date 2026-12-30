package workitem

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// the date the tests' stories wait for, after t0.
var untilDate = time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)

// S-1094, ADR-0418 § 3: DatedUntil reads back each reason DatedReason
// writes, and names no time for a reason that only resembles one.
func TestDatedUntilReadsOnlyFlaisReason(t *testing.T) {
	zone := time.FixedZone("CET", 3600)
	for _, tc := range []struct {
		until  time.Time
		why    string
		reason string
	}{
		{untilDate, "the weeks end then", "until 2027-01-04T00:00:00Z: the weeks end then"},
		{time.Date(2027, 1, 4, 9, 30, 15, 0, zone), "a: b", "until 2027-01-04T08:30:15Z: a: b"},
		{untilDate, "  two\nlines  ", "until 2027-01-04T00:00:00Z: two lines"},
	} {
		got := DatedReason(tc.until, tc.why)
		if got != tc.reason {
			t.Errorf("DatedReason = %q, want %q", got, tc.reason)
		}
		if at, ok := DatedUntil(got); !ok || !at.Equal(tc.until) {
			t.Errorf("DatedUntil(%q) = %v, %v", got, at, ok)
		}
	}
	for _, reason := range []string{
		"",
		"until 2027-01-04: x",
		"until 2027-01-04T00:00:00Z",
		"until 2027-01-04T00:00:00Z: ",
		"until 2027-01-04T00:00:00Z:x",
		"until 2027-01-04T00:00:00+01:00: x",
		"until 2027-01-04T00:00:00.5Z: x",
		"until 2027-13-04T00:00:00Z: x",
		"Until 2027-01-04T00:00:00Z: x",
		"wait until 2027-01-04T00:00:00Z: x",
		"until 2027-01-04T00:00:00Z: x\n",
		"no figure exists until 2027-01-04; unblock on or after that date",
		AwaitingOperatorReason("TH-0001"),
	} {
		if at, ok := DatedUntil(reason); ok {
			t.Errorf("DatedUntil(%q) = %v, want none", reason, at)
		}
	}
	if _, ok := (&Item{Blocked: []Block{{From: "a", Until: "b", Reason: DatedReason(untilDate, "x")}}}).BlockedUntil(); ok {
		t.Error("a closed interval still waits for its date")
	}
}

func TestParseUntilTakesADateOrAnRFC3339Time(t *testing.T) {
	for s, want := range map[string]time.Time{
		"2027-01-04":                untilDate,
		"2027-01-04T01:00:00+01:00": untilDate,
		"2027-01-04T00:00:00.9Z":    untilDate,
	} {
		if at, err := ParseUntil(s); err != nil || !at.Equal(want) {
			t.Errorf("ParseUntil(%q) = %v, %v", s, at, err)
		}
	}
	for _, s := range []string{"", "tomorrow", "2027-02-30", "04/01/2027", "2027-01-04 09:00", "2027-01-04T09:00:00"} {
		if at, err := ParseUntil(s); err == nil {
			t.Errorf("ParseUntil(%q) = %v, want it refused", s, at)
		}
	}
}

// blockUntil blocks s as the operator at t0, and returns it as it is on disk.
func blockUntil(t *testing.T, r *Repo, s *Item, until time.Time) (*Item, *MoveResult, error) {
	t.Helper()
	res, err := r.BlockUntil(s, until, "the weeks end then", "test", workflow.Mover{Who: workflow.MoverOperator}, t0, MoveChecks{})
	now, gerr := r.Get(s.ID)
	if gerr != nil {
		t.Fatal(gerr)
	}
	return now, res, err
}

// S-1094, ADR-0418 § 2: a story in progress blocked until a date is back in
// ready with the block open, in one write, its epic with it, under the
// baseline and a workflow with other names; flai serve's awaiting block is
// closed for the dated one.
func TestBlockUntilGivesUpTheLane(t *testing.T) {
	for _, tc := range []struct {
		name     string
		fixture  bool
		awaiting bool
	}{{name: "baseline"}, {name: "another workflow", fixture: true}, {name: "awaiting the operator", awaiting: true}} {
		t.Run(tc.name, func(t *testing.T) {
			r := newProject(t)
			state := InProgress
			if tc.fixture {
				withTestFlow(t, r)
				state = fixtureDoing
			}
			mustCreate(t, r, Epic, "E", "")
			s := ruleStory(t, r, "- [ ] works\n", "flai")
			for _, to := range []string{Ready, state} {
				if _, err := r.TransitionAll(s, to, "test", "", t0, false); err != nil {
					t.Fatal(err)
				}
			}
			if tc.awaiting {
				if err := BlockItem(s, AwaitingOperatorReason("TH-0001"), t0); err != nil {
					t.Fatal(err)
				}
				if err := r.Save(s); err != nil {
					t.Fatal(err)
				}
			}
			got, res, err := blockUntil(t, r, s, untilDate)
			if err != nil {
				t.Fatal(err)
			}
			reason, open := got.OpenBlock()
			if at, ok := got.BlockedUntil(); got.Status != Ready || !open || !ok || !at.Equal(untilDate) || reason != "until 2027-01-04T00:00:00Z: the weeks end then" {
				t.Errorf("%s, blocked %q (open %v)", got.Status, reason, open)
			}
			if res.Followed == nil || res.Followed.To != Ready {
				t.Errorf("its epic did not follow: %+v", res.Followed)
			}
			if tc.awaiting && (len(got.Blocked) != 2 || got.Blocked[0].Until == "") {
				t.Errorf("the awaiting block is not closed: %+v", got.Blocked)
			}
		})
	}
}

func TestBlockUntilLeavesAStoryThatHoldsNoLaneWhereItIs(t *testing.T) {
	for _, state := range []string{Backlog, Ready, Review} {
		r := newProject(t)
		mustCreate(t, r, Epic, "E", "")
		s := ruleStory(t, r, "- [ ] works\n", "flai")
		s.Status = state
		if err := r.Save(s); err != nil {
			t.Fatal(err)
		}
		got, _, err := blockUntil(t, r, s, untilDate)
		if _, ok := got.BlockedUntil(); err != nil || got.Status != state || !ok {
			t.Errorf("in %s: %v, now %s, blocked %+v", state, err, got.Status, got.Blocked)
		}
	}
}

// S-1094: each refusal says why and writes nothing.
func TestBlockUntilRefusedWritesNothing(t *testing.T) {
	for _, tc := range []struct {
		name  string
		until time.Time
		item  func(t *testing.T, r *Repo) *Item
		want  string
	}{
		{"a date that has passed", t0.Add(-time.Hour), nil, "has come already"},
		{"now", t0, nil, "has come already"},
		{"an epic", untilDate, func(t *testing.T, r *Repo) *Item { it, _ := r.Get("E-0001"); return it }, "only a story"},
		{"a task", untilDate, func(t *testing.T, r *Repo) *Item { return mustCreate(t, r, Task, "T", "S-0001") }, "only a story"},
		{"blocked already", untilDate, func(t *testing.T, r *Repo) *Item {
			it, _ := r.Get("S-0001")
			if err := BlockItem(it, "waiting on the key", t0); err != nil {
				t.Fatal(err)
			}
			return it
		}, "already blocked: waiting on the key"},
		{"closed", untilDate, func(t *testing.T, r *Repo) *Item {
			it, _ := r.Get("S-0001")
			it.Status = Cancelled
			return it
		}, "cannot be blocked"},
		{"a rule of the move", untilDate, func(t *testing.T, r *Repo) *Item {
			it, _ := r.Get("S-0001")
			it.Body = strings.Replace(it.Body, "- [ ] works\n", "", 1)
			return it
		}, "criteri"},
		{"a workflow with no move back", untilDate, func(t *testing.T, r *Repo) *Item {
			withTestFlow(t, r)
			it, _ := r.Get("S-0001")
			it.Status = fixtureTesting
			return it
		}, "no move from there"},
		{"a move that is not the caller's", untilDate, func(t *testing.T, r *Repo) *Item {
			wf := workflow.Baseline()
			for i, tr := range wf.Transitions {
				if tr.To == Ready && len(tr.From) == 1 && tr.From[0] == InProgress {
					wf.Transitions[i].By = []string{workflow.ByFlai}
				}
			}
			r.Workflow = &wf
			it, _ := r.Get("S-0001")
			return it
		}, "rule:"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := newProject(t)
			it := storyInProgress(t, r, "- [ ] works\n")
			if tc.item != nil {
				if it = tc.item(t, r); it == nil {
					t.Fatal("no item")
				}
				if err := r.Save(it); err != nil {
					t.Fatal(err)
				}
			}
			before, err := os.ReadFile(it.Path)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := blockUntil(t, r, it, tc.until); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want %q", err, tc.want)
			}
			if after, err := os.ReadFile(it.Path); err != nil || string(after) != string(before) {
				t.Errorf("written on a refusal: %v\n%s", err, after)
			}
		})
	}
}

func TestBlockUntilWithNoReasonWritesNothing(t *testing.T) {
	r := newProject(t)
	it := storyInProgress(t, r, "- [ ] works\n")
	_, err := r.BlockUntil(it, untilDate, " \n", "test", workflow.Mover{Who: workflow.MoverOperator}, t0, MoveChecks{})
	if err == nil || !strings.Contains(err.Error(), "a reason is required") {
		t.Errorf("err = %v", err)
	}
	if got, err := r.Get(it.ID); err != nil || got.IsBlocked() || got.Status != InProgress {
		t.Errorf("written on a refusal: %v, %+v", err, got)
	}
}
