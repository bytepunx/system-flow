package hostapi

import (
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-1137, ADR-0433 §7: threads.list carries the request for an acceptance a
// thread makes, with what became of it, and nothing of the kind on any other
// thread. What cannot be read, as an agreement where there is no git, leaves
// the thread in the list with why.
func TestThreadsListServesTheRequestForAnAcceptance(t *testing.T) {
	p := harbour(t)
	repo, err := workitem.Open(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	it, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	it.Status = workitem.Review
	if err := repo.Save(it); err != nil {
		t.Fatal(err)
	}
	th, err := threads.New(repo, threads.NewOptions{On: "S-0001", Title: "May it land?", Author: "orchestrator", Text: "It changes a setting.", AskAcceptance: true, Now: t0})
	if err != nil {
		t.Fatal(err)
	}
	type ask struct {
		State string `json:"state"`
		Story string `json:"story"`
		Why   string `json:"why"`
		Error string `json:"error"`
	}
	list := func() ask {
		t.Helper()
		var out []struct {
			ID  string `json:"id"`
			Ask *ask   `json:"acceptance_ask"`
		}
		if err := call(t, p, "threads.list", `{"all":true}`, &out); err != nil {
			t.Fatal(err)
		}
		var got *ask
		for _, x := range out {
			switch {
			case x.ID == th.ID:
				got = x.Ask
			case x.Ask != nil:
				t.Errorf("%s makes no request and is served one: %+v", x.ID, x.Ask)
			}
		}
		if got == nil {
			t.Fatalf("%s is served no request: %+v", th.ID, out)
		}
		return *got
	}
	if got := list(); got != (ask{State: "undecided", Story: "S-0001", Why: "the delegate has not decided it yet"}) {
		t.Errorf("before the decision: %+v", got)
	}
	files := []threads.AgreedFile{{Path: ".claude/settings.json", Deleted: true}}
	if _, err := threads.Decide(repo, th.ID, threads.DecideOptions{Accept: &threads.Agreement{Commit: strings.Repeat("a", 40), Files: files}, Verdict: "It may land.", Reason: "I read it."}, t0); err != nil {
		t.Fatal(err)
	}
	if got := list(); got.State != "unknown" || got.Why != "" || !strings.Contains(got.Error, "cannot tell what became of the request on "+th.ID) {
		t.Errorf("with no git to read the branch: %+v", got)
	}
}
