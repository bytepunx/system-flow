package preview

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/closeout"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-1078, ADR-0409 §5: an acceptance by hand from the validating lane reads
// two records of the lane's suites, the state job of the story's entry and
// its last flai verify. Either one passed at the branch's head lets it land,
// the other unreadable or not. A head that cannot be read refuses it whatever
// both hold, since neither can be held against it.
func TestTheLaneSuitesGateRefusesAHeadItCannotRead(t *testing.T) {
	at := time.Date(2026, 12, 29, 16, 0, 0, 0, time.UTC)
	repo, s := forgeRepo(t, "local", at)
	board, err := os.ReadFile("../../../template/root/design/workflows/board.md")
	if err != nil {
		t.Skip("monorepo not present")
	}
	w := parseFlow(t, string(board))
	repo.Workflow = w
	if s, err = repo.Get(s.ID); err != nil {
		t.Fatal(err)
	}
	entry := at.Add(time.Hour)
	s.Status = "validate"
	s.Transitions = append(s.Transitions, workitem.Transition{To: "validate", At: entry.Format(time.RFC3339), By: "flai"})
	need := w.StateRuns(s.Status)
	if need == nil || need.Suites == nil || need.Suites.All || len(need.Suites.Names) == 0 {
		t.Fatalf("the template's lane must name its suites: %+v", need)
	}
	code := 0
	job := closeout.Job{ID: s.ID + "-20261229T170000Z", Story: s.ID, Kind: closeout.KindState, By: "flai", State: s.Status, Entry: entry,
		Started: entry, Ended: entry.Add(time.Minute), ExitCode: &code, Head: forgeHead, Commit: forgeHead,
		Verdict: closeout.VerdictPassed, Outcome: closeout.OutcomeStayedInState}
	dir := closeout.Dir(repo.CacheDir())
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := closeout.WriteJob(dir, job); err != nil {
		t.Fatal(err)
	}
	passed := verify.Report{Story: s.ID, Commit: forgeHead, Passed: true, Suites: need.Suites.Names}
	for name, c := range map[string]struct {
		last lastVerify
		want string
	}{
		"both passed at the head":                 {last: lastVerify{head: forgeHead, ok: true, rep: passed}},
		"the report unreadable, the job passed":   {last: lastVerify{head: forgeHead, err: errors.New("read the report: boom")}},
		"the head unreadable, both passed before": {last: lastVerify{headErr: errors.New("boom"), ok: true, rep: passed}, want: "cannot read the head of story/" + s.ID + ": boom"},
	} {
		res := &Acceptance{ID: s.ID, Branch: "story/" + s.ID}
		laneSuitesGate(repo, s, res, AcceptOptions{}, c.last)
		b := res.VerifySuitesBlocker
		switch {
		case c.want == "" && (b != nil || len(res.Blockers) > 0):
			t.Errorf("%s must hold nothing: %+v %q", name, b, res.Blockers)
		case c.want != "" && (b == nil || b.Code != BlockVerifySuites || !strings.Contains(b.Message, c.want)):
			t.Errorf("%s must be refused as verify_suites with %q: %+v", name, c.want, b)
		}
	}
}
