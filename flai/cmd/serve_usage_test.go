package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/serve"
)

// S-1044: flai serve agent usage --all, with no story of the project that flai
// serve kept an agent's log for, measures nothing and succeeds, so that the
// charts page's Measure usage passes on such a project; naming no story and
// giving no --all still refuses.
func TestServeAgentUsageAllWithNoLogMeasuresNothing(t *testing.T) {
	t.Parallel()
	cfg := filepath.Join(t.TempDir(), "cfg.json")
	useConfig(t, cfg)
	root := tempProject(t)
	runIn(t, root, "epic", "new", "Epic")
	runIn(t, root, "story", "new", "Slice", "--epic", "E-0001")
	// a log flai serve kept for another project's story is not this project's
	agents := filepath.Join(string(serve.DirFor(cfg)), "agents")
	if err := os.MkdirAll(agents, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(agents, "other-S-0001-20261224T000000Z.log"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := runIn(t, root, "serve", "agent", "usage", "--all", "--json"); code != 0 || out != "[]\n" {
		t.Errorf("--all --json: %d %q %s", code, out, errOut)
	}
	if out, errOut, code := runIn(t, root, "serve", "agent", "usage", "--all", "--write"); code != 0 || out != "flai serve kept no log of an agent for any story of the project: nothing to measure\n" {
		t.Errorf("--all --write: %d %q %s", code, out, errOut)
	}
	if _, errOut, code := runIn(t, root, "serve", "agent", "usage"); code == 0 || !strings.Contains(errOut, "rule: name a story, or give --all") {
		t.Errorf("no story and no --all: %d %s", code, errOut)
	}
}
