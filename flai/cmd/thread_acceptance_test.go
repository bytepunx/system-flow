package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// theOrchestrator is the environment flai serve starts the orchestrator with.
var theOrchestrator = map[string]string{"FLAI_ROLE": guard.RoleOrchestrate, guard.StartedByEnv: guard.StartedByServe, "FLAI_AGENT": "orchestrator"}

// protectedStory is the project of orchestratedStoryInReview, where the
// story's branch changes .claude/settings.json too and the delegate host
// action is on, and the branch's head.
func protectedStory(t *testing.T) (repo *workitem.Repo, head string) {
	t.Helper()
	root, _ := orchestratedStoryInReview(t, true)
	protectedChange(t, root, "{}\n")
	delegateAction(t, root)
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return repo, gitIn(t, root, "rev-parse", "story/S-0001")
}

// protectedChange commits text as .claude/settings.json on the story's branch.
func protectedChange(t *testing.T, root, text string) {
	t.Helper()
	wt := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	writeIn(t, wt, ".claude/settings.json", text)
	gitIn(t, wt, "add", "-A")
	gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] a setting")
}

// delegateAction turns the delegate host action on for the projects at roots
// in t's configuration, and every other off.
func delegateAction(t *testing.T, roots ...string) {
	t.Helper()
	cfg, err := json.Marshal(map[string]any{"host_actions": map[string][]string{"delegate": roots}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(configOf(t), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
}

var (
	askArgs = []string{"thread", "new", "--on", "S-0001", "--ask-acceptance", "--by", "orchestrator", "May it land?", "It changes a setting."}
	askIn   = map[string]any{"on": "S-0001", "ask_acceptance": true, "title": "May it land?", "text": "It changes a setting."}
)

// request opens the orchestrator's request on TH-0001 by the command.
func request(t *testing.T, repo *workitem.Repo) {
	t.Helper()
	sessionOf(t, theOrchestrator)
	if _, errOut, code := runInAt(t, repo.Root, answerAt(1), askArgs...); code != 0 {
		t.Fatalf("flai thread new --ask-acceptance: %s", errOut)
	}
}

// S-1137 criteria 3 and 7, ADR-0433 §7: the orchestrator opens the request and
// the delegate agrees to it, by the command and by the tool, which answer
// alike. The thread's acceptance_ask says what became of it at each step, and
// flai gives the decision its class itself.
func TestTheOrchestratorAsksAndTheDelegateAgrees(t *testing.T) {
	type answered struct{ asked, agreed map[string]any }
	byWay := map[string]answered{}
	for _, way := range []string{"command", "tool"} {
		t.Run(way, func(t *testing.T) {
			repo, head := protectedStory(t)
			call := func(m int, name string, args []string, in map[string]any) map[string]any {
				t.Helper()
				if way == "command" {
					_, view := answer(t, repo.Root, m, args...)
					view["entry_list"] = view["entries"]
					return view
				}
				out, failed := threadTool(t, repo, m, name, in)
				if failed != "" {
					t.Fatalf("%s: %s", name, failed)
				}
				return out
			}
			sessionOf(t, theOrchestrator)
			asked := call(1, "thread_open", askArgs, askIn)
			if ask := asked["acceptance_ask"]; !reflect.DeepEqual(ask, map[string]any{"state": "undecided", "story": "S-0001", "thread": "TH-0001", "why": "the delegate has not decided it yet"}) {
				t.Errorf("before the decision: %v", ask)
			}
			sessionOf(t, theDelegate)
			agreed := call(2, "thread_decide", []string{"thread", "decide", "TH-0001", "--accept", "--commit", head[:12], "--verdict", "It may land.", "--reason", "I read it."},
				map[string]any{"id": "TH-0001", "accept": true, "commit": head[:12], "verdict": "It may land.", "reason": "I read it."})
			blob := gitIn(t, repo.Root, "rev-parse", head+":.claude/settings.json")
			files := []any{map[string]any{"path": ".claude/settings.json", "mode": "100644", "blob": blob}}
			if ask := agreed["acceptance_ask"]; agreed["status"] != "answered" || !reflect.DeepEqual(ask, map[string]any{"state": "stands", "story": "S-0001", "thread": "TH-0001", "by": "delegate", "at": "2026-09-15T21:02:00Z", "commit": head, "files": files}) {
				t.Errorf("after it: %v", agreed)
			}
			entries := agreed["entry_list"].([]any)
			last := entries[len(entries)-1].(map[string]any)["decision"].(map[string]any)
			if !reflect.DeepEqual(last["classes"], []any{"protected_paths"}) || !reflect.DeepEqual(last["accepts"], map[string]any{"commit": head, "files": files}) {
				t.Errorf("the decision: %v", last)
			}
			if out, _, _ := runIn(t, repo.Root, "thread", "show", "TH-0001"); !strings.Contains(out, "  asks the delegate to agree to the acceptance of S-0001\n    delegate agreed at 2026-09-15T21:02:00Z, and that stands for:\n      .claude/settings.json\n    as they are at commit "+head+"\n") {
				t.Errorf("flai thread show:\n%s", out)
			}
			// heads differ between the two projects, since git dates a commit
			text, err := json.Marshal([]any{asked, agreed})
			if err != nil {
				t.Fatal(err)
			}
			var same [2]map[string]any
			if err := json.Unmarshal([]byte(strings.ReplaceAll(string(text), head, "HEAD")), &same); err != nil {
				t.Fatal(err)
			}
			byWay[way] = answered{same[0], same[1]}

			// a later change ends it, and both say over which file
			protectedChange(t, repo.Root, "{\"a\": 1}\n")
			out, errOut, code := runIn(t, repo.Root, "--json", "thread", "show", "TH-0001")
			var view struct {
				Ask struct {
					State string   `json:"state"`
					Why   string   `json:"why"`
					Over  []string `json:"over"`
				} `json:"acceptance_ask"`
			}
			if err := json.Unmarshal([]byte(out), &view); err != nil || code != 0 {
				t.Fatalf("%d %v %s", code, err, errOut)
			}
			if a := view.Ask; a.State != "fell" || !strings.Contains(a.Why, ".claude/settings.json has other content") || !reflect.DeepEqual(a.Over, []string{".claude/settings.json"}) {
				t.Errorf("once the file changed: %+v", a)
			}
			if got, failed := threadTool(t, repo, 3, "thread_get", map[string]any{"id": "TH-0001"}); failed != "" || got["acceptance_ask"].(map[string]any)["state"] != "fell" {
				t.Errorf("thread_get: %s %v", failed, got)
			}
		})
	}
	a, b := byWay["command"], byWay["tool"]
	for _, pair := range [][2]map[string]any{{a.asked, b.asked}, {a.agreed, b.agreed}} {
		for _, key := range []string{"id", "title", "status", "entry_list", "acceptance_ask"} {
			if pair[0][key] == nil || !reflect.DeepEqual(pair[0][key], pair[1][key]) {
				t.Errorf("the command and the tool answer %s otherwise:\n%v\n%v", key, pair[0][key], pair[1][key])
			}
		}
	}
}

// S-1137 criterion 3: nobody but the orchestrator in its own session opens a
// request, whatever name it gives, and none is opened while the host action,
// the class, or accept_reviews is off, which the refusal names.
func TestARequestForAnAcceptanceIsRefused(t *testing.T) {
	const class, reviews = "roles.delegate.permissions.protected_paths in system-flow.yaml", "orchestration.permissions.accept_reviews in system-flow.yaml"
	repo, _ := protectedStory(t)
	manifest := read(t, filepath.Join(repo.Root, "system-flow.yaml"))
	served := func(more map[string]string) map[string]string {
		env := map[string]string{guard.StartedByEnv: guard.StartedByServe, "FLAI_AGENT": "orchestrator"}
		for k, v := range more {
			env[k] = v
		}
		return env
	}
	for _, c := range []struct {
		name     string
		env      map[string]string
		action   bool
		manifest string
		want     []string
	}{
		{"the operator's own session", map[string]string{"FLAI_AGENT": "orchestrator"}, true, manifest, []string{"only the orchestrator, in its own session", "you accept such a story yourself"}},
		{"a story's agent", served(map[string]string{"FLAI_STORY": "S-0001"}), true, manifest, []string{"only the orchestrator, in its own session", "ask the operator on a thread"}},
		{"a session flai serve started", served(nil), true, manifest, []string{"only the orchestrator, in its own session"}},
		{"the delegate", served(map[string]string{"FLAI_ROLE": guard.RoleDecide}), true, manifest, []string{"the delegate decides such a request and opens none"}},
		{"the host action off", theOrchestrator, false, manifest, []string{"since the host action delegate is off", "ask them on a thread that is no such request"}},
		{"the class off", theOrchestrator, true, manifest + "roles:\n  delegate:\n    permissions:\n      protected_paths: false\n", []string{"since " + class + " is off"}},
		{"accept_reviews off", theOrchestrator, true, strings.Replace(manifest, "accept_reviews: true", "accept_reviews: false", 1), []string{"since " + reviews + " is off"}},
		{"all three off", theOrchestrator, false, strings.Replace(manifest, "accept_reviews: true", "accept_reviews: false", 1) + "roles:\n  delegate:\n    permissions:\n      protected_paths: false\n", []string{"since the host action delegate and " + class + " and " + reviews + " are off"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			sessionOf(t, c.env)
			useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
			if c.action {
				delegateAction(t, repo.Root)
			}
			writeIn(t, repo.Root, "system-flow.yaml", c.manifest)
			before := wipOf(t, repo)
			_, errOut, code := runIn(t, repo.Root, askArgs...)
			_, failed := threadTool(t, repo, 1, "thread_open", askIn)
			for _, want := range c.want {
				if code == 0 || !strings.Contains(errOut, want) {
					t.Errorf("the command: %d %s, want it refused with %q", code, errOut, want)
				}
				if !strings.Contains(failed, want) {
					t.Errorf("the tool: %q, want it refused with %q", failed, want)
				}
			}
			if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
				t.Errorf("a refused request wrote:\n%v\n%v", before, after)
			}
		})
	}
}

// ADR-0278: in the orchestrator's container no host action can be read, so the
// command names the MCP tool in place of taking the delegate for off. What
// became of a request cannot be told there either, and the thread is still
// shown, with why.
func TestARequestInARolesContainerNamesTheTool(t *testing.T) {
	repo, _ := protectedStory(t)
	request(t, repo)
	before := wipOf(t, repo)
	roleCacheConfig(t, repo.Root, "orchestrate")
	_, errOut, code := runIn(t, repo.Root, askArgs...)
	for _, want := range []string{"the host's actions cannot be read in a role's container", "the MCP tool thread_open and ask_acceptance true", "ADR-0278"} {
		if code == 0 || !strings.Contains(errOut, want) {
			t.Errorf("%d %s, want it refused with %q", code, errOut, want)
		}
	}
	if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused request wrote:\n%v\n%v", before, after)
	}
	out, errOut, code := runIn(t, repo.Root, "thread", "show", "TH-0001")
	if code != 0 || !strings.Contains(out, "what became of it could not be read: the host's actions cannot be read in an agent's container") || !strings.Contains(out, "It changes a setting.") {
		t.Errorf("flai thread show: %d %s %s", code, out, errOut)
	}
}

// A configuration that cannot be read refuses a request, and leaves the thread
// of one readable.
func TestARequestWithAConfigurationThatCannotBeRead(t *testing.T) {
	repo, _ := protectedStory(t)
	request(t, repo)
	before := wipOf(t, repo)
	if err := os.WriteFile(configOf(t), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, failed := threadTool(t, repo, 2, "thread_open", askIn); !strings.Contains(failed, "cannot tell whether the host action delegate is on") {
		t.Errorf("thread_open: %q", failed)
	}
	got, failed := threadTool(t, repo, 2, "thread_get", map[string]any{"id": "TH-0001"})
	ask, _ := got["acceptance_ask"].(map[string]any)
	if failed != "" || ask["state"] != "unknown" || !strings.Contains(ask["error"].(string), "parse the configuration") || len(got["entry_list"].([]any)) != 1 {
		t.Errorf("thread_get: %s %v", failed, got)
	}
	if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused request wrote:\n%v\n%v", before, after)
	}
}
