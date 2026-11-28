package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
)

// S-0852 criterion 1, ADR-0322 §4 (I-0415): the Accepter the MCP tool accept
// runs ends the orchestrator's command line with a --keep-removal and
// --reason pair for each keep, in order, in the acceptance and in its dry
// run, the path cleaned and the reason on one line.
func TestAccepterPassesTheOrchestratorsKeeps(t *testing.T) {
	p := withDocs(t)
	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n    keep_removals: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	keeps := []KeptRemoval{{Path: "./design/system/workflow.md", Reason: "the story built   the publish"}, {Path: "docs/operators/runbooks/change-the-board.md", Reason: "the same rewrite"}}
	kept := []string{"--keep-removal=design/system/workflow.md", "--reason=the story built the publish", "--keep-removal=docs/operators/runbooks/change-the-board.md", "--reason=the same rewrite", "--json"}
	for _, c := range []struct {
		why    string
		dryRun bool
		want   []string
	}{
		{"the acceptance", false, append([]string{"accept", "S-0001", "--by=orchestrator", "--verified=abc1234", "--evidence=-"}, kept...)},
		{"the dry run", true, append([]string{"accept", "S-0001", "--by=orchestrator", "--dry-run", "--verified=abc1234", "--evidence=-"}, kept...)},
	} {
		rec := &recorder{ran: Ran{Stdout: []byte(`{"id":"S-0001"}`)}}
		ac := Accepter{Run: rec.run, Now: time.Now}
		if _, e := ac.Accept(context.Background(), p, "mcp.accept", "orchestrator", "S-0001", "abc1234", "Verdict: pass\n- 1: x.go", keeps, c.dryRun); e != nil {
			t.Fatalf("%s: %+v", c.why, e)
		}
		if len(rec.runs) != 1 || !reflect.DeepEqual(rec.runs[0].Args, c.want) || rec.runs[0].Stdin != "Verdict: pass\n- 1: x.go" {
			t.Errorf("%s: ran %+v, want %v with the evidence", c.why, rec.runs, c.want)
		}
	}
}

// ADR-0322 §4: the Accepter refuses, running nothing, a keep whose path is
// not one inside the checkout or whose reason is blank; and the dashboard's
// accept.run still refuses keep_removals with by orchestrator, so the
// dashboard's keep stays the operator's.
func TestAccepterRefusesABadKeepAndTheDashboardKeepsItsRefusal(t *testing.T) {
	p := withDocs(t)
	path := filepath.Join(p.Root, "system-flow.yaml")
	m, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(m, "orchestration:\n  permissions:\n    accept_reviews: true\n    keep_removals: true\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		why  string
		keep KeptRemoval
		want string
	}{
		{"a path outside the checkout", KeptRemoval{Path: "../x.md", Reason: "a rewrite"}, "is not a file inside the checkout"},
		{"a flag for a path", KeptRemoval{Path: "--yes", Reason: "a rewrite"}, "is not a path"},
		{"a blank reason", KeptRemoval{Path: "design/system/workflow.md", Reason: " \n "}, "is blank"},
	} {
		for _, dryRun := range []bool{false, true} {
			rec := &recorder{}
			_, e := Accepter{Run: rec.run, Now: time.Now}.Accept(context.Background(), p, "mcp.accept", "orchestrator", "S-0001", "abc1234", "Verdict: pass", []KeptRemoval{c.keep}, dryRun)
			if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, c.want) || len(rec.runs) != 0 {
				t.Errorf("%s, dry run %v: %+v, ran %d, want %q", c.why, dryRun, e, len(rec.runs), c.want)
			}
		}
	}

	rec := &recorder{}
	params := `{"id":"S-0001","by":"orchestrator","verified":"abc1234","evidence":"Verdict: pass","keep_removals":[{"path":"design/system/workflow.md","reason":"a rewrite"}],` + rid + `}`
	_, e := writeMethods(rec.run, time.Now, Host{})["accept.run"](context.Background(), p, json.RawMessage(params))
	if e == nil || !strings.Contains(e.Message, "keep_removals are the operator's acceptance only") || len(rec.runs) != 0 {
		t.Errorf("accept.run refuses the orchestrator's keeps: %+v, ran %d", e, len(rec.runs))
	}
}
