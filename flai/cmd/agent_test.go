package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// S-0103: flai agent sets the project's default agent in system-flow.yaml,
// and every story created while it is set gets a copy.
func TestFlaiAgentSetsTheDefaultNewStoriesGet(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if out, _, _ := runIn(t, root, "agent"); !strings.Contains(out, "no default agent") {
		t.Errorf("none yet: %s", out)
	}
	if _, errOut, code := runIn(t, root, "agent", "set"); code == 0 || !strings.Contains(errOut, "nothing to set") {
		t.Errorf("empty set: %d %s", code, errOut)
	}
	out, errOut, code := runIn(t, root, "agent", "set", "--harness", "claude-code", "--model", "claude-opus-5-5", "--config", "effort=high", "--config", "max_turns=50")
	if code != 0 || !strings.Contains(out, "default agent: claude-code, claude-opus-5-5, effort=high, max_turns=50") {
		t.Fatalf("set: %d %s %s", code, out, errOut)
	}
	out, _, _ = runIn(t, root, "agent", "set", "--model", "claude-sonnet-5", "--unset", "max_turns")
	if !strings.Contains(out, "default agent: claude-code, claude-sonnet-5, effort=high") || strings.Contains(out, "max_turns") {
		t.Errorf("changed one part: %s", out)
	}
	if _, errOut, code := runIn(t, root, "agent", "set", "--harness", " Not Valid"); code == 0 || !strings.Contains(errOut, "starts or ends with a space") {
		t.Errorf("an invalid harness: %d %s", code, errOut)
	}

	runIn(t, root, "epic", "new", "E")
	if _, errOut, code := runIn(t, root, "story", "new", "S", "--epic", "E-0001"); code != 0 {
		t.Fatalf("story new: %s", errOut)
	}
	matches, _ := filepath.Glob(filepath.Join(root, "wip/kanban/stories/S-0001-*.md"))
	data, _ := os.ReadFile(matches[0])
	if !strings.Contains(string(data), "agent:\n  harness: claude-code\n  model: claude-sonnet-5\n  config:\n    effort: high\n") {
		t.Errorf("the story's front matter:\n%s", data)
	}

	if out, _, _ := runIn(t, root, "agent", "clear"); !strings.Contains(out, "no default agent") {
		t.Errorf("clear: %s", out)
	}
	manifestData, _ := os.ReadFile(filepath.Join(root, "system-flow.yaml"))
	if strings.Contains(string(manifestData), "agent:") {
		t.Errorf("cleared manifest:\n%s", manifestData)
	}
	// a story's agent and a cleared default raise nothing in check
	if out, _, _ := runIn(t, root, "check"); strings.Contains(out, "agent") {
		t.Errorf("check: %s", out)
	}
}

// I-0468: flai agent set and clear keep an agent block in the middle of the
// manifest where it is, with its comments and those of the key after it.
func TestFlaiAgentSetKeepsAMidFileBlockInPlace(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	mf := filepath.Join(root, "system-flow.yaml")
	head := "version: 1\nname: t\nkey: t\n# who works the stories\n"
	block := "agent: # the default\n  harness: claude-code\n  model: claude-opus-5-5 # the strongest\n"
	tail := "# where things live\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if err := os.WriteFile(mf, []byte(head+block+tail), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func() string {
		data, _ := os.ReadFile(mf)
		return string(data)
	}
	// the model it already has: the file is as it was
	if _, errOut, code := runIn(t, root, "agent", "set", "--model", "claude-opus-5-5"); code != 0 {
		t.Fatalf("set the same model: %d %s", code, errOut)
	}
	if got := read(); got != head+block+tail {
		t.Errorf("the same model rewrote the manifest:\n%s", got)
	}
	// another model: its line changes in place, keeping its comment
	if _, errOut, code := runIn(t, root, "agent", "set", "--model", "claude-sonnet-5"); code != 0 {
		t.Fatalf("set another model: %d %s", code, errOut)
	}
	want := head + "agent: # the default\n  harness: claude-code\n  model: claude-sonnet-5 # the strongest\n" + tail
	if got := read(); got != want {
		t.Errorf("another model:\n%s\nwant:\n%s", got, want)
	}
	// cleared: the block goes, the comments around it stay
	if _, errOut, code := runIn(t, root, "agent", "clear"); code != 0 {
		t.Fatalf("clear: %d %s", code, errOut)
	}
	if got := read(); got != head+tail {
		t.Errorf("cleared:\n%s\nwant:\n%s", got, head+tail)
	}
}

// ADR-0372 § 1: flai agent set takes a harness by its name, spaces and
// capitals included, since which names a project has is the host's; it
// refuses a name that breaks ADR-0367 § 1's rule, saying the rule, and
// leaves the default as it was.
func TestFlaiAgentSetTakesAHarnessByItsName(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	file := filepath.Join(root, "system-flow.yaml")
	if out, errOut, code := runIn(t, root, "agent", "set", "--harness", "Claude Code (fast)", "--model", "claude-opus-5-5"); code != 0 || !strings.Contains(out, "default agent: Claude Code (fast), claude-opus-5-5") {
		t.Fatalf("set by name: %d %s %s", code, out, errOut)
	}
	before, _ := os.ReadFile(file)
	if !strings.Contains(string(before), `harness: "Claude Code (fast)"`) {
		t.Errorf("the manifest:\n%s", before)
	}
	// the error is a JSON log line on standard error, its quotes escaped
	says := `harness \"Claude Code \" starts or ends with a space`
	if _, errOut, code := runIn(t, root, "agent", "set", "--harness", "Claude Code "); code == 0 || !strings.Contains(errOut, says) {
		t.Errorf("a trailing space: %d %s, want refused saying %q", code, errOut, says)
	}
	if after, _ := os.ReadFile(file); string(after) != string(before) {
		t.Errorf("the refusal changed the manifest:\n%s", after)
	}
}

// S-0103: the story's own agent, given when it is created and changed with
// flai edit: merged into what it has, a key given with no value removed,
// --clear-agent alone removing it and with other flags replacing it.
func TestAStorysAgentIsSetAndEdited(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	runIn(t, root, "agent", "set", "--harness", "claude-code", "--model", "claude-opus-5-5", "--config", "effort=high")
	runIn(t, root, "epic", "new", "E")
	if _, errOut, code := runIn(t, root, "story", "new", "S", "--epic", "E-0001", "--model", "claude-sonnet-5", "--agent-config", "max_turns=30"); code != 0 {
		t.Fatal(errOut)
	}
	agentLine := func() string {
		out, _, _ := runIn(t, root, "show", "S-0001")
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "agent:") {
				return strings.TrimSpace(l)
			}
		}
		return ""
	}
	if got := agentLine(); got != "agent: claude-code, claude-sonnet-5, effort=high, max_turns=30" {
		t.Errorf("created: %q", got)
	}
	edit := func(args ...string) {
		t.Helper()
		if _, errOut, code := runIn(t, root, append([]string{"edit", "S-0001"}, args...)...); code != 0 {
			t.Fatalf("edit %v: %s", args, errOut)
		}
	}
	edit("--model", "claude-opus-5-5", "--agent-config", "effort=")
	if got := agentLine(); got != "agent: claude-code, claude-opus-5-5, max_turns=30" {
		t.Errorf("merged, effort removed: %q", got)
	}
	edit("--clear-agent", "--harness", "opencode", "--model", "gpt-5.1")
	if got := agentLine(); got != "agent: opencode, gpt-5.1" {
		t.Errorf("replaced: %q", got)
	}
	if out, _, _ := runIn(t, root, "edit", "S-0001", "--show"); !strings.Contains(out, "agent: opencode, gpt-5.1 (project default: claude-code, claude-opus-5-5, effort=high)") {
		t.Errorf("--show: %s", out)
	}
	edit("--clear-agent")
	if got := agentLine(); got != "" {
		t.Errorf("cleared: %q", got)
	}
	if _, errOut, code := runIn(t, root, "edit", "E-0001", "--model", "x"); code == 0 || !strings.Contains(errOut, "only a story carries an agent") {
		t.Errorf("an epic's agent: %d %s", code, errOut)
	}
	if _, errOut, code := runIn(t, root, "story", "new", "Bad", "--harness", "Bad Harness "); code == 0 || !strings.Contains(errOut, "starts or ends with a space") {
		t.Errorf("an invalid harness: %d %s", code, errOut)
	}
}

// S-0189: roles are set on the default with flai agent set, given and
// merged role by role by flai story new, and edited, a role key given with
// no value and a role --unset-role names removed.
func TestAgentRolesAreSetAndEdited(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	if out, errOut, code := runIn(t, root, "agent", "set", "--harness", "claude-code", "--model", "claude-opus-5-5", "--role-model", "explore=haiku", "--role-model", "verify=sonnet"); code != 0 || !strings.Contains(out, "default agent: claude-code, claude-opus-5-5; explore: haiku; verify: sonnet") {
		t.Fatalf("set: %d %s %s", code, out, errOut)
	}
	runIn(t, root, "epic", "new", "E")
	if _, errOut, code := runIn(t, root, "story", "new", "S", "--epic", "E-0001", "--role-config", "verify.effort=medium"); code != 0 {
		t.Fatal(errOut)
	}
	agentLine := func() string {
		out, _, _ := runIn(t, root, "show", "S-0001")
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(strings.TrimSpace(l), "agent:") {
				return strings.TrimSpace(l)
			}
		}
		return ""
	}
	if got := agentLine(); got != "agent: claude-code, claude-opus-5-5; explore: haiku; verify: sonnet, effort=medium" {
		t.Errorf("created: %q", got)
	}
	edit := func(args ...string) {
		t.Helper()
		if _, errOut, code := runIn(t, root, append([]string{"edit", "S-0001"}, args...)...); code != 0 {
			t.Fatalf("edit %v: %s", args, errOut)
		}
	}
	edit("--role-config", "verify.effort=", "--role-model", "verify=claude-sonnet-5-5", "--unset-role", "explore")
	if got := agentLine(); got != "agent: claude-code, claude-opus-5-5; verify: claude-sonnet-5-5" {
		t.Errorf("edited: %q", got)
	}
	if _, errOut, code := runIn(t, root, "agent", "set", "--role-model", "verify"); code == 0 || !strings.Contains(errOut, "is not role=value") {
		t.Errorf("a role flag with no value: %d %s", code, errOut)
	}
	if out, errOut, code := runIn(t, root, "agent", "set", "--unset-role", "explore", "--unset-role", "verify"); code != 0 || !strings.Contains(out, "default agent: claude-code, claude-opus-5-5\n") {
		t.Errorf("roles unset: %d %s %s", code, out, errOut)
	}
}

// ADR-0369 §4: --provider on flai agent set, flai story new, and flai edit
// takes only an empty value, which removes an agent's retired provider and
// keeps the rest of it, and refuses any other, naming the harness setting
// that replaces it; nothing is written on a refusal.
func TestProviderTakesOnlyAnEmptyValue(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	mf := filepath.Join(root, manifest.File)
	// a manifest written before ADR-0369, whose default agent names a provider
	if err := manifest.WriteAgent(mf, &manifest.Agent{Harness: "claude-code", Model: "claude-opus-5-5", Provider: "litellm"}); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(mf)
	refused := func(args ...string) {
		t.Helper()
		_, errOut, code := runIn(t, root, args...)
		if code == 0 || !strings.Contains(errOut, "--provider openrouter: an agent's provider is retired (ADR-0369)") || !strings.Contains(errOut, "flai serve agent harness claude-code --api <api> --base-url <url> --key-env <variable>") {
			t.Errorf("%v: %d %s", args, code, errOut)
		}
	}
	refused("agent", "set", "--provider", "openrouter")
	if after, _ := os.ReadFile(mf); string(after) != string(before) {
		t.Errorf("a refused set wrote the manifest:\n%s", after)
	}
	runIn(t, root, "epic", "new", "E")
	refused("story", "new", "Given", "--epic", "E-0001", "--provider", "openrouter")
	if _, errOut, code := runIn(t, root, "story", "new", "Copied", "--epic", "E-0001"); code != 0 {
		t.Fatal(errOut)
	}
	if _, errOut, code := runIn(t, root, "story", "new", "Without", "--epic", "E-0001", "--provider", ""); code != 0 {
		t.Fatal(errOut)
	}
	front := func(id string) string {
		t.Helper()
		matches, _ := filepath.Glob(filepath.Join(root, "wip/kanban/stories/"+id+"-*.md"))
		if len(matches) != 1 {
			t.Fatalf("%s: %v", id, matches)
		}
		data, _ := os.ReadFile(matches[0])
		return string(data)
	}
	if got := front("S-0001"); !strings.Contains(got, "agent:\n  harness: claude-code\n  model: claude-opus-5-5\n  provider: litellm\n") {
		t.Errorf("the default's provider, retired, is copied as it stands for flai check to report:\n%s", got)
	}
	if got := front("S-0002"); !strings.Contains(got, "agent:\n  harness: claude-code\n  model: claude-opus-5-5\n") || strings.Contains(got, "provider") {
		t.Errorf("--provider \"\" leaves the default's provider out of the story's copy:\n%s", got)
	}
	if got, _ := os.ReadFile(mf); !strings.Contains(string(got), "provider: litellm") {
		t.Errorf("story new changed the manifest's default agent:\n%s", got)
	}
	refused("edit", "S-0001", "--provider", "openrouter")
	if _, errOut, code := runIn(t, root, "edit", "S-0001", "--provider", ""); code != 0 {
		t.Fatalf("edit --provider \"\": %s", errOut)
	}
	if got := front("S-0001"); !strings.Contains(got, "agent:\n  harness: claude-code\n  model: claude-opus-5-5\n") || strings.Contains(got, "provider") {
		t.Errorf("edit --provider \"\" removes the story's provider alone:\n%s", got)
	}
	if out, errOut, code := runIn(t, root, "agent", "set", "--provider", ""); code != 0 || !strings.Contains(out, "default agent: claude-code, claude-opus-5-5\n") {
		t.Fatalf("agent set --provider \"\": %d %s %s", code, out, errOut)
	}
	if got, _ := os.ReadFile(mf); strings.Contains(string(got), "provider") {
		t.Errorf("the default's provider is removed:\n%s", got)
	}
}

// S-0105: the dashboard replaces the default whole and commits it, as its
// other writes are committed.
func TestTheDefaultAgentIsReplacedAndCommitted(t *testing.T) {
	t.Parallel()
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	root := tempProject(t)
	for _, c := range [][]string{{"init", "-q", "-b", "main"}, {"config", "user.email", "t@example.invalid"}, {"config", "user.name", "T"}, {"add", "-A"}, {"commit", "-qm", "setup"}} {
		if out, err := exec.Command("git", append([]string{"-C", root}, c...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s", c, out)
		}
	}
	runIn(t, root, "agent", "set", "--harness", "claude-code", "--model", "claude-opus-5-5", "--config", "effort=high")
	out, errOut, code := runIn(t, root, "agent", "set", "--replace", "--model", "claude-sonnet-5", "--autocommit", "--trailer", "Co-Authored-By: flaiover <flaiover@localhost>", "--json")
	if code != 0 || !strings.Contains(out, `"model": "claude-sonnet-5"`) || strings.Contains(out, "claude-code") || strings.Contains(out, "effort") || !strings.Contains(out, `"commit"`) {
		t.Fatalf("replace: %d %s %s", code, out, errOut)
	}
	log, _ := exec.Command("git", "-C", root, "log", "-1", "--format=%s%n%b", "--name-only").CombinedOutput()
	if !strings.Contains(string(log), "chore: set the project's default agent") || !strings.Contains(string(log), "Co-Authored-By: flaiover") || !strings.Contains(string(log), "system-flow.yaml") {
		t.Errorf("commit: %s", log)
	}
	if _, _, code := runIn(t, root, "agent", "clear", "--autocommit"); code != 0 {
		t.Fatal("clear")
	}
	log, _ = exec.Command("git", "-C", root, "log", "-1", "--format=%s").CombinedOutput()
	if !strings.Contains(string(log), "clear the project's default agent") {
		t.Errorf("clear commit: %s", log)
	}
}
