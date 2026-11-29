package mcpserver

import (
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ADR-0331 §3: resolve runs flai accept <story> --resolve --by orchestrator
// --json on the host, journals it under mcp.resolve as the orchestrator's,
// and answers flai's answer: the job, whether it started, its log, and what
// it does.
func TestResolveAsksTheHostForTheOrchestratorsRebaseAndResolve(t *testing.T) {
	t.Parallel()
	f, host := acceptFixture(t, guard.RoleOrchestrate, true)
	host.ran.Stdout = []byte(`{"id":"S-0001","job":"S-0001-20261129T090000Z","started":true,"running":false,"log":"/p/.flai-cache/closeout/S-0001.log","reason":"rebase and resolve job S-0001-20261129T090000Z started for S-0001"}`)
	out, failed := f.call(t, "resolve", map[string]any{"story": "S-1"})
	if failed != "" {
		t.Fatal(failed)
	}
	want := []string{"accept", "S-0001", "--resolve", "--by=orchestrator", "--json"}
	if len(host.args) != 1 || !reflect.DeepEqual(host.args[0], want) || host.stdin[0] != "" {
		t.Fatalf("flai ran %v, want %v", host.args, want)
	}
	if out["story"] != "S-0001" || out["job"] != "S-0001-20261129T090000Z" || out["started"] != true || out["log"] != "/p/.flai-cache/closeout/S-0001.log" ||
		out["reason"] != "rebase and resolve job S-0001-20261129T090000Z started for S-0001" {
		t.Errorf("the answer is flai's: %v", out)
	}
	if len(host.journal) != 1 || host.journal[0].Method != "mcp.resolve" || host.journal[0].Outcome != "done" || host.journal[0].By != workitem.ActivityOrchestrator {
		t.Errorf("the request is journalled under mcp.resolve as the orchestrator's: %+v", host.journal)
	}
}

// ADR-0331 §2: flai's refusal (exit 4), of a story its verify does not hold,
// is the tool's error with flai's words and the refusal's data, and the
// request is journalled as failed.
func TestResolveAnswersTheHostsRefusal(t *testing.T) {
	t.Parallel()
	f, host := acceptFixture(t, guard.RoleOrchestrate, true)
	why := "the orchestrator asks for a story's rebase and resolve only while its verify holds it, and S-0001's last flai verify passed at its head abc1234 and covers the main branch; what holds it is thread_open, which a rebase and resolve settles none of, so S-0001 stays the operator's (ADR-0331)"
	host.ran = hostapi.Ran{Exit: 4, Stdout: []byte(`{"refused":{"id":"S-0001","reason":"` + why + `"}}`), Events: []map[string]any{{"level": "FATAL", "err": why}}}
	_, failed := f.call(t, "resolve", map[string]any{"story": "S-0001"})
	if !strings.HasPrefix(failed, why) || !strings.Contains(failed, `"id":"S-0001"`) {
		t.Errorf("the refusal is flai's, with its data: %q", failed)
	}
	if len(host.journal) != 1 || host.journal[0].Outcome != "failed" {
		t.Errorf("the refused request is journalled as failed: %+v", host.journal)
	}
}

// ADR-0331 §3: resolve is refused, running nothing, to anyone but the
// orchestrator and while accept_reviews is off.
func TestResolveIsRefusedOutsideTheOrchestratorsPermission(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		why    string
		role   string
		permit bool
		want   string
	}{
		{"a story's agent", "", true, "resolve is the orchestrator's"},
		{"the planner", guard.RolePlan, true, "resolve is the orchestrator's"},
		{"accept_reviews off", guard.RoleOrchestrate, false, "the orchestrator asks for a story's rebase and resolve only with orchestration.permissions.accept_reviews, which is off"},
	} {
		f, host := acceptFixture(t, c.role, c.permit)
		_, failed := f.call(t, "resolve", map[string]any{"story": "S-0001"})
		if !strings.Contains(failed, c.want) {
			t.Errorf("%s: refused with %q, want %q", c.why, failed, c.want)
		}
		if len(host.args) != 0 || len(host.journal) != 0 {
			t.Errorf("%s: flai ran %v and journalled %+v", c.why, host.args, host.journal)
		}
	}
}
