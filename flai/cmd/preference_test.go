package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

const preferencesRecord = "design/system/operator-preferences.md"

// preferenceProject is decideProject, whose operator is alex, with two
// threads the delegate decided, TH-0001, which the operator answered since,
// and TH-0002, which nobody did, and TH-0003, which the operator answered and
// the delegate never decided.
func preferenceProject(t *testing.T) *workitem.Repo {
	t.Helper()
	repo := decideProject(t)
	if _, err := threads.New(repo, threads.NewOptions{Title: "Which last", On: "S-0001", Author: "agent-S-0001", Text: "Which last?", Now: answerAt(0)}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"TH-0001", "TH-0002"} {
		if _, err := threads.Decide(repo, id, threads.DecideOptions{Answer: "The CLI.", Verdict: "The CLI first.", Classes: []string{"scope"}, Reason: "The plan says so."}, answerAt(2)); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"TH-0001", "TH-0003"} {
		if _, err := threads.Reply(repo, id, "alex", "No, the dashboard.", answerAt(3)); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

// inGit makes the project a git repository with everything committed.
func inGit(t *testing.T, root string) {
	t.Helper()
	gitIn(t, root, "init", "-q", "-b", "main")
	gitIn(t, root, "config", "user.email", "t@t")
	gitIn(t, root, "config", "user.name", "t")
	gitIn(t, root, "add", "-A")
	gitIn(t, root, "commit", "-q", "-m", "init")
}

// recordOf is the project's record, empty without one.
func recordOf(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(preferencesRecord)))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

func addPreference(t *testing.T, root string, args ...string) (string, string, int) {
	t.Helper()
	return runInAt(t, root, answerAt(4), append([]string{"preference", "add"}, args...)...)
}

func mustPreference(t *testing.T, root string, args ...string) string {
	t.Helper()
	out, errOut, code := runInAt(t, root, answerAt(4), append([]string{"preference"}, args...)...)
	if code != 0 {
		t.Fatalf("flai preference %v: %d %s", args, code, errOut)
	}
	return out
}

// S-1139 criterion 3: the operator's entry is stated and the delegate's
// inferred, list prints those that apply, with --all the struck ones, as text
// and as JSON, and only the operator's strike carries their name: the author
// the configuration gives, set here because flai otherwise writes the account
// that runs the test there (I-0642).
func TestPreferenceListsAddsAndStrikes(t *testing.T) {
	repo := preferenceProject(t)
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	sessionOf(t, nil)
	mustRun(t, repo.Root, "config", "set", "author", "sam")
	if out := mustPreference(t, repo.Root, "list", "--all"); !strings.Contains(out, "no preference applies") {
		t.Errorf("list with no record: %s", out)
	}
	if out := mustPreference(t, repo.Root, "list", "--json"); !strings.Contains(out, `"exists": false`) || !strings.Contains(out, `"entries": []`) || strings.Contains(out, `"struck"`) {
		t.Errorf("list --json with no record: %s", out)
	}
	if out := mustPreference(t, repo.Root, "add", "Keep it exact", "--applies", "a check would loosen", "--thread", "th-3", "--thread", "TH-0002"); !strings.Contains(out, "added P-01") || !strings.Contains(out, "stated") || !strings.Contains(out, "TH-0003, TH-0002") {
		t.Errorf("the operator's add: %s", out)
	}
	sessionOf(t, theDelegate)
	if out := mustPreference(t, repo.Root, "add", "Build the dashboard first", "--applies", "both would do", "--thread", "TH-0001", "--json"); !strings.Contains(out, `"kind": "inferred"`) || !strings.Contains(out, `"id": "P-02"`) {
		t.Errorf("the delegate's add: %s", out)
	}
	sessionOf(t, nil)
	if out := mustPreference(t, repo.Root, "strike", "p-1", "--reason", "too strict"); !strings.Contains(out, "struck P-01") || !strings.Contains(out, "by sam: too strict") {
		t.Errorf("strike: %s", out)
	}
	if out := mustPreference(t, repo.Root, "list"); strings.Contains(out, "P-01") || !strings.Contains(out, "P-02 (inferred, 2") || !strings.Contains(out, "applies: both would do") {
		t.Errorf("list: %s", out)
	}
	if out := mustPreference(t, repo.Root, "list", "--all"); strings.Index(out, "P-02") > strings.Index(out, "P-01") || !strings.Contains(out, "struck 2") {
		t.Errorf("list --all: %s", out)
	}
	var got struct {
		Path            string
		Exists          bool
		Entries, Struck []preferences.Entry
	}
	if err := json.Unmarshal([]byte(mustPreference(t, repo.Root, "list", "--all", "--json")), &got); err != nil {
		t.Fatal(err)
	}
	if got.Path != preferencesRecord || !got.Exists || len(got.Entries) != 1 || got.Entries[0].Kind != preferences.Inferred || len(got.Struck) != 1 || got.Struck[0].By != "sam" || got.Struck[0].Reason != "too strict" {
		t.Errorf("list --all --json: %+v", got)
	}
}

// S-1139 criteria 3 and 6: an entry added in a project without the record
// makes it, and flai check --strict finds nothing wrong with it.
func TestTheFirstPreferencePassesTheCheck(t *testing.T) {
	repo := preferenceProject(t)
	sessionOf(t, nil)
	mustPreference(t, repo.Root, "add", "Keep it exact", "--applies", "always", "--thread", "TH-0001")
	out, _, _ := runIn(t, repo.Root, "check", "--strict", "--json")
	var res struct {
		Findings []struct{ Path, Rule, Message string }
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, f := range res.Findings {
		if strings.Contains(f.Path, "operator-preferences") {
			t.Errorf("flai check on the record: %+v", f)
		}
	}
}

// S-1139 criterion 3: no session but the operator's and the delegate's adds an
// entry, and none but the operator's strikes one. Nothing is written.
func TestPreferenceRefusesEveryOtherSession(t *testing.T) {
	repo := preferenceProject(t)
	sessionOf(t, nil)
	mustPreference(t, repo.Root, "add", "Keep it exact", "--applies", "always", "--thread", "TH-0002")
	before := recordOf(t, repo.Root)
	served := func(role, story string) map[string]string {
		return map[string]string{guard.StartedByEnv: guard.StartedByServe, "FLAI_ROLE": role, "FLAI_STORY": story, "FLAI_AGENT": "delegate"}
	}
	cases := map[string]map[string]string{
		"a story's agent": served("", "S-0001"), "its sub-agent": served("verifier", "S-0001"), "the mark alone": served("", ""),
		"the delegate's role and no mark":      {"FLAI_ROLE": guard.RoleDecide},
		"the delegate's role and another mark": {"FLAI_ROLE": guard.RoleDecide, guard.StartedByEnv: "me"},
		"a story by hand":                      {"FLAI_STORY": "S-0001"},
	}
	for _, role := range []string{guard.RolePlan, guard.RoleOrchestrate, guard.RoleAnalyze, guard.RoleCurate, guard.RoleMerge, guard.RoleAssist, "triage"} {
		cases["the role "+role] = served(role, "")
	}
	for name, env := range cases {
		sessionOf(t, env)
		if _, errOut, code := addPreference(t, repo.Root, "Build the dashboard first", "--applies", "always", "--thread", "TH-0001"); code != 1 || !strings.Contains(errOut, "ask the operator on a thread") || !strings.Contains(errOut, "flai preference add ") {
			t.Errorf("%s adds: %d %s", name, code, errOut)
		}
		if _, errOut, code := runIn(t, repo.Root, "preference", "strike", "P-01"); code != 1 || !strings.Contains(errOut, "the operator's alone") {
			t.Errorf("%s strikes: %d %s", name, code, errOut)
		}
		if out, errOut, code := runIn(t, repo.Root, "preference", "list"); code != 0 || !strings.Contains(out, "P-01") {
			t.Errorf("%s lists: %d %s", name, code, errOut)
		}
	}
	sessionOf(t, theDelegate)
	if _, errOut, code := runIn(t, repo.Root, "preference", "strike", "P-01"); code != 1 || !strings.Contains(errOut, "the operator's alone") {
		t.Errorf("the delegate strikes: %d %s", code, errOut)
	}
	if recordOf(t, repo.Root) != before {
		t.Error("a refused session wrote the record")
	}
}

// S-1139, ADR-0433 §9: the delegate infers a rule only from a thread where
// the operator answered after its decision, and only once from each, a struck
// rule's included.
func TestTheDelegateInfersOnlyFromAnOverrule(t *testing.T) {
	repo := preferenceProject(t)
	sessionOf(t, theDelegate)
	refuse := func(name, want string, ids ...string) {
		t.Helper()
		before := recordOf(t, repo.Root)
		args := []string{"Build the dashboard first, case " + name, "--applies", "always"}
		for _, id := range ids {
			args = append(args, "--thread", id)
		}
		if _, errOut, code := addPreference(t, repo.Root, args...); code != 1 || !strings.Contains(errOut, want) {
			t.Errorf("%s: %d %s, want %q", name, code, errOut, want)
		}
		if recordOf(t, repo.Root) != before {
			t.Errorf("%s: the record changed", name)
		}
	}
	refuse("not decided", "TH-0003 holds no decision of the delegate's that the operator answered", "TH-0003")
	refuse("not answered since", "TH-0002 holds no decision", "TH-0002")
	refuse("one of two", "TH-0002 holds no decision", "TH-0001", "TH-0002")
	refuse("unknown", "TH-0099", "TH-0099")
	refuse("none", "at least one thread")
	if _, errOut, code := addPreference(t, repo.Root, "Build the dashboard first", "--applies", "always", "--thread", "TH-0001"); code != 0 {
		t.Fatalf("add: %s", errOut)
	}
	refuse("named already", "P-01 holds the rule from TH-0001 already", "TH-0001")
	sessionOf(t, nil)
	mustPreference(t, repo.Root, "strike", "P-01")
	sessionOf(t, theDelegate)
	refuse("struck already", "P-01 was struck", "TH-0001")
}

// S-1139: what the record cannot hold is refused, and nothing is written.
func TestPreferenceRefusesWhatTheRecordCannotHold(t *testing.T) {
	repo := preferenceProject(t)
	sessionOf(t, nil)
	mustPreference(t, repo.Root, "add", "Keep it exact", "--applies", "always", "--thread", "TH-0001")
	mustPreference(t, repo.Root, "add", "Gone", "--applies", "always", "--thread", "TH-0001")
	mustPreference(t, repo.Root, "strike", "P-02")
	token := "ghp_" + strings.Repeat("a1B2", 9)
	refused := func(name, want string, args ...string) {
		t.Helper()
		before := recordOf(t, repo.Root)
		_, errOut, code := runIn(t, repo.Root, append([]string{"preference"}, args...)...)
		if code != 1 || !strings.Contains(errOut, want) || strings.Contains(errOut, token) {
			t.Errorf("%s: %d %s, want %q", name, code, errOut, want)
		}
		if recordOf(t, repo.Root) != before {
			t.Errorf("%s: the record changed", name)
		}
	}
	refused("no rule", "needs its rule", "add", "", "--applies", "always", "--thread", "TH-0001")
	refused("no --applies", "needs its applies", "add", "A rule", "--thread", "TH-0001")
	refused("no thread", "at least one thread", "add", "A rule", "--applies", "always")
	refused("a thread that is not there", "no thread TH-0099", "add", "A rule", "--applies", "always", "--thread", "TH-0099")
	refused("a secret in the rule", "shape of", "add", "Use "+token, "--applies", "always", "--thread", "TH-0001")
	refused("a secret in when", "shape of", "add", "A rule", "--applies", token, "--thread", "TH-0001")
	refused("a secret in the reason", "shape of", "strike", "P-01", "--reason", token)
	refused("an unknown number", "have no P-09", "strike", "P-09")
	refused("one struck already", "struck already", "strike", "P-02")
	writeIn(t, repo.Root, preferencesRecord, strings.Replace(recordOf(t, repo.Root), "- **Kind:** stated\n", "", 1))
	refused("a broken record", "P-01 has no Kind", "add", "A rule", "--applies", "always", "--thread", "TH-0001")
	if out, errOut, code := runIn(t, repo.Root, "preference", "list"); code != 0 || !strings.Contains(out, "P-01") || !strings.Contains(errOut, "P-01 has no Kind") {
		t.Errorf("list of a broken record: %d %s %s", code, out, errOut)
	}
}

// S-1139: the record is the main checkout's wherever the command runs, and it
// is committed alone; a commit that fails, or no git repository, leaves the
// entry and says so.
func TestPreferenceCommitsTheRecordAlone(t *testing.T) {
	repo := preferenceProject(t)
	sessionOf(t, nil)
	if out := mustPreference(t, repo.Root, "add", "Outside git", "--applies", "always", "--thread", "TH-0001"); !strings.Contains(out, "not committed: ") || !strings.Contains(out, "no git repository") {
		t.Errorf("outside git: %s", out)
	}
	writeIn(t, repo.Root, ".gitignore", ".flai-cache/\n")
	inGit(t, repo.Root)
	wt := filepath.Join(repo.Root, ".flai-cache", "worktrees", "S-0001")
	gitIn(t, repo.Root, "worktree", "add", "-q", "-b", "story/S-0001", wt)
	writeIn(t, repo.Root, "design/system/plan.md", "changed\n")
	writeIn(t, repo.Root, "staged.txt", "staged\n")
	gitIn(t, repo.Root, "add", "staged.txt")
	for _, args := range [][]string{{"add", "From a worktree", "--applies", "always", "--thread", "TH-0001"}, {"strike", "P-02"}} {
		out := mustPreference(t, wt, args...)
		if !strings.Contains(out, "committed "+gitIn(t, repo.Root, "rev-parse", "--short", "HEAD")) {
			t.Errorf("%v: %s", args, out)
		}
		if files := gitIn(t, repo.Root, "show", "--name-only", "--format=", "HEAD"); files != preferencesRecord {
			t.Errorf("%v committed %q, want the record alone", args, files)
		}
	}
	if gitIn(t, wt, "status", "--porcelain") != "" || !strings.Contains(recordOf(t, repo.Root), "From a worktree") {
		t.Error("the worktree changed, or the main checkout did not")
	}
	head := gitIn(t, repo.Root, "rev-parse", "HEAD")
	if out := mustPreference(t, repo.Root, "add", "Not now", "--applies", "always", "--thread", "TH-0001", "--no-commit"); strings.Contains(out, "committed") {
		t.Errorf("--no-commit: %s", out)
	}
	hook := filepath.Join(repo.Root, ".git", "hooks", "pre-commit")
	if err := os.MkdirAll(filepath.Dir(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil { //nolint:gosec // a hook is run
		t.Fatal(err)
	}
	if out := mustPreference(t, repo.Root, "add", "Refused by a hook", "--applies", "always", "--thread", "TH-0001", "--json"); !strings.Contains(out, `"committed": false`) || !strings.Contains(out, `"commit_error"`) || !strings.Contains(recordOf(t, repo.Root), "Refused by a hook") {
		t.Errorf("a commit that fails: %s", out)
	}
	writeIn(t, repo.Root, "system-flow.yaml", decideManifest+"dashboard:\n  autocommit: false\n")
	if out := mustPreference(t, repo.Root, "add", "Autocommit off", "--applies", "always", "--thread", "TH-0001"); strings.Contains(out, "committed") {
		t.Errorf("autocommit off: %s", out)
	}
	if gitIn(t, repo.Root, "rev-parse", "HEAD") != head {
		t.Error("a commit was made that should not have been")
	}
	if !slices.Contains(strings.Split(gitIn(t, repo.Root, "diff", "--name-only", "HEAD"), "\n"), preferencesRecord) {
		t.Error("the record holds nothing uncommitted")
	}
}
