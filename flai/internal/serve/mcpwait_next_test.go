//go:build !windows

package serve

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// S-1056, TH-1653: the operator's start, restart, and commit refused while
// the project's HTTP MCP server is not running carry Start the MCP server,
// then the step that takes the story on from where it is: Start its agent
// for a story in ready, Restart the agent for one in progress, which
// agent.start refuses, and nothing more for a commit, which the operator
// asks for again with its own button.
func TestARefusalWhileTheMCPServerIsDownOffersTheNextStepForTheStorysState(t *testing.T) {
	lab := mcpWaitLab(t, 0)
	ctx := context.Background()
	carries := func(t *testing.T, what string, err error, want ...actions.Action) {
		t.Helper()
		var carried interface{ Actions() []actions.Action }
		if !errors.As(err, &carried) {
			t.Fatalf("%s: %v carries no actions", what, err)
		}
		type step struct {
			Method string
			Params map[string]any
		}
		var got, exp []step
		for _, a := range carried.Actions() {
			got = append(got, step{a.Method, a.Params})
		}
		for _, a := range want {
			exp = append(exp, step{a.Method, a.Params})
		}
		if !reflect.DeepEqual(got, exp) {
			t.Errorf("%s carries %+v, want %+v", what, got, exp)
		}
	}

	id := lab.readyOn("Refused while the server is down", &manifest.Agent{Harness: mcpAskingHarness})
	_, err := Start(ctx, lab.o, lab.l.entry, id)
	carries(t, "the start of a story in ready", err, actions.StartMCP(), actions.StartAgent(id))

	lab.move(id, workitem.InProgress)
	_, err = Restart(ctx, lab.o, lab.l.entry, id)
	carries(t, "the restart of a story in progress", err, actions.StartMCP(), actions.RestartAgent(id))

	lab.move(id, workitem.Review)
	if err := os.MkdirAll(lab.repo.WorktreePath(id), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.o.Git = &worktreeGit{status: "?? docs/left.md"}
	_, err = Commit(ctx, lab.o, lab.l.entry, id)
	carries(t, "the commit of a story in review", err, actions.StartMCP())
}
