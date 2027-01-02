package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/serve"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// ledgerProject is a decidedProject with a line of every kind: threads that
// await the operator, one of them for a credential, two decisions that stand,
// one overruled, and a preference the delegate inferred from it.
func ledgerProject(t *testing.T) *workitem.Repo {
	t.Helper()
	repo := decidedProject(t)
	decideAs(t, repo, 3, "TH-0002", "--answer", "Daily.", "--verdict", "Once a day.", "--class", "protected_paths", "--class", "routine", "--reason", "It costs nothing, and no preference covers this.", "--source", "design/system/plan.md#Shape", "--passed-over", "Hourly")
	decideAs(t, repo, 3, "TH-0003", "--needs-credential", "A token for the registry.")
	overrulesJSON(t, repo.Root, "TH-0001", "The CLI, after all.")
	sessionOf(t, theDelegate)
	mustPreference(t, repo.Root, "add", "Build the tool first", "--applies", "Both would do", "--thread", "TH-0001")
	sessionOf(t, nil)
	return repo
}

// ledgerIn runs flai ledger in dir at minute 5, and fails the test unless it
// exits 0.
func ledgerIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, errOut, code := runInAt(t, dir, answerAt(5), append([]string{"ledger"}, args...)...)
	if code != 0 {
		t.Fatalf("flai ledger %v: %d %s", args, code, errOut)
	}
	return out
}

func ledgerJSON(t *testing.T, dir string, args ...string) map[string]any {
	t.Helper()
	var got map[string]any
	if out := ledgerIn(t, dir, append(args, "--json")...); json.Unmarshal([]byte(out), &got) != nil {
		t.Fatalf("flai ledger --json is no object:\n%s", out)
	}
	return got
}

// S-1140 criteria 1, 2, and 9: each list as text, newest first, with the time,
// the class, the verdict with its mark, what the line is about, and the thread.
func TestLedgerPrintsTheThreeLists(t *testing.T) {
	repo := ledgerProject(t)
	writeServeState(t, configOf(t), serve.Status{Connections: map[string]channel.State{repo.Root: {}}})
	want := `Needs you (1)
  2026-09-15T21:01:00Z · It needs a credential: A token for the registry. · Allow Write .claude/settings.json?, on Slice · TH-0003

Decided for you (3)
  2026-09-15T21:03:00Z · protected paths, routine · Once a day. (no preference covers this) · How often, on Slice · TH-0002
  2026-09-15T21:02:00Z · scope · The dashboard first. (rests on no source) · Is the plan right?, on design/system/plan.md · TH-0005
  <day> · Preference P-01, inferred: Build the tool first · from: Which first, on Slice · TH-0001
    to strike it: flai preference strike P-01

Done (1)
  2026-09-15T21:04:00Z · scope · The dashboard first. (rests on no source) Overruled by alex: The CLI, after all. · Which first, on Slice · TH-0001

The delegate is on, and is still to take 1 thread.
To read one in full, with the command that answers it or overrules it: flai ledger <thread>
`
	got := strings.ReplaceAll(ledgerIn(t, repo.Root), "  2026-09-15 · ", "  <day> · ")
	if got != want {
		t.Errorf("flai ledger prints\n%s\nwant\n%s", got, want)
	}
}

// S-1140 criterion 1: --json has every field ADR-0433 § 10 gives a line and its
// card, in the same lists.
func TestLedgerAsJSONHasEachLineWithItsCard(t *testing.T) {
	repo := ledgerProject(t)
	got := ledgerJSON(t, repo.Root)
	if got["delegate"] != "on" || got["needs_you_count"] != 1.0 || got["to_take"] != 1.0 || len(got["problems"].([]any)) != 0 {
		t.Errorf("the ledger is %v", got)
	}
	threads := map[string][]string{}
	for _, list := range []string{"needs_you", "decided", "done"} {
		for _, ln := range got[list].([]any) {
			line := ln.(map[string]any)
			threads[list] = append(threads[list], line["thread"].(string))
			if line["card"] == nil {
				t.Errorf("a line of %s has no card: %v", list, line)
			}
		}
	}
	if !slices.Equal(threads["needs_you"], []string{"TH-0003"}) || !slices.Equal(threads["decided"], []string{"TH-0002", "TH-0005", "TH-0001"}) || !slices.Equal(threads["done"], []string{"TH-0001"}) {
		t.Errorf("the lists are %v", threads)
	}
	line := got["decided"].([]any)[0].(map[string]any)
	card := line["card"].(map[string]any)
	for _, c := range []struct {
		name string
		in   map[string]any
		keys []string
	}{
		{"the line", line, []string{"verdict", "classes", "about", "when", "marks", "thread", "decision", "overrulable"}},
		{"the card", card, []string{"question", "options", "reason", "source", "built", "effects"}},
		{"the effects", card["effects"].(map[string]any), []string{"does", "cannot_undo"}},
	} {
		for _, key := range c.keys {
			if c.in[key] == nil {
				t.Errorf("%s has no %s: %v", c.name, key, c.in)
			}
		}
	}
	if one := ledgerJSON(t, repo.Root, "th-2"); one["thread"] != "TH-0002" || one["card"] == nil {
		t.Errorf("flai ledger th-2 --json: %v", one)
	}
}

// S-1140 criteria 1 and 2: the card of a decision, of one overruled, and of a
// thread that needs the operator.
func TestLedgerPrintsTheCardOfAThread(t *testing.T) {
	repo := ledgerProject(t)
	contains(t, "the card of a decision", ledgerIn(t, repo.Root, "TH-0002"),
		"TH-0002 How often\n  on S-0001 Slice, in the state in-progress\n",
		"Decided at 2026-09-15T21:03:00Z by the delegate (protected paths, routine):\n  Once a day.\n",
		"The question, by agent-S-0001 at 2026-09-15T21:00:00Z:\n  How often?\n",
		"The options:\n  chosen: Daily.\n  passed over: Hourly\n",
		"Why:\n  It costs nothing, and no preference covers this.\n  Source: design/system/plan.md § Shape\n",
		"Built since, in S-0001 Slice:\n  nothing that could be read: see below\n",
		"To overrule it:\n  flai thread overrule TH-0002 --decision 2026-09-15T21:03:00Z \"<answer>\"\n",
		"That would do this:\n  - The overrule is written on TH-0002",
		"The whole thread: flai thread show TH-0002")
	overruled := ledgerIn(t, repo.Root, "TH-0001")
	contains(t, "the card of an overruled decision", overruled, "Recommended by orchestrator at 2026-09-15T21:01:00Z:\n  The CLI.", "It rests on no source.", "Overruled by alex at 2026-09-15T21:04:00Z:\n  The CLI, after all.\n")
	if strings.Contains(overruled, "To overrule it") {
		t.Errorf("an overruled decision is offered to be overruled:\n%s", overruled)
	}
	contains(t, "the card of a thread", ledgerIn(t, repo.Root, "TH-0003"), "Needs you: it needs a credential: A token for the registry.", "Answer it with:\n  flai thread reply TH-0003 \"<answer>\"\n")
	for id, want := range map[string]string{"TH-0099": "TH-0099 not found", "TH-0004": "TH-0004 has no decision of the delegate's, and does not need you"} {
		if _, errOut, code := runIn(t, repo.Root, "ledger", id); code != 1 || !strings.Contains(errOut, want) {
			t.Errorf("flai ledger %s: %d %s", id, code, errOut)
		}
	}
}

// A thread asked on again after a decision prints what it asks now and how to
// answer that, and then the decision made there before.
func TestLedgerPrintsTheCardOfAThreadAskedOnAgain(t *testing.T) {
	repo := ledgerProject(t)
	if _, err := threads.Reply(repo, "TH-0002", "agent-S-0001", "At which hour?", answerAt(4)); err != nil {
		t.Fatal(err)
	}
	decideAs(t, repo, 5, "TH-0002", "--needs-credential", "A login for the scheduler.")
	contains(t, "the card of a thread asked on again", ledgerIn(t, repo.Root, "TH-0002"),
		"\nNeeds you: it needs a credential: A login for the scheduler.\n",
		"The question, by agent-S-0001 at 2026-09-15T21:04:00Z:\n  At which hour?\n",
		"Answer it with:\n  flai thread reply TH-0002 \"<answer>\"\n",
		"Decided here before, at 2026-09-15T21:03:00Z by the delegate (protected paths, routine):\n  Once a day.\n",
		"To overrule that one:\n  flai thread overrule TH-0002 --decision 2026-09-15T21:03:00Z \"<answer>\"\n")

	if _, err := threads.Reply(repo, "TH-0001", "agent-S-0001", "Both, then?", answerAt(5)); err != nil {
		t.Fatal(err)
	}
	decideAs(t, repo, 6, "TH-0001", "--needs-credential", "A login for both.")
	again := ledgerIn(t, repo.Root, "TH-0001")
	contains(t, "the card after an overruled decision", again, "Both, then?", "Decided here before, at ", "\nOverruled by alex at 2026-09-15T21:04:00Z:\n  The CLI, after all.\n")
	if strings.Contains(again, "To overrule that one") {
		t.Errorf("an overruled decision is offered to be overruled:\n%s", again)
	}
}

func TestLedgerOfAProjectWithNoThreads(t *testing.T) {
	t.Parallel()
	got := ledgerIn(t, tempProject(t))
	want := "Needs you (0)\n  nothing needs you\n\nDecided for you (0)\n  no decision is open\n\nDone (0)\n  nothing in the last 30 days\n\nThe delegate is off, so it decides nothing, and all that awaits you is listed above. To turn it on: flai serve enable delegate\n"
	if got != want {
		t.Errorf("flai ledger prints\n%s\nwant\n%s", got, want)
	}
}

// S-1140 criterion 1: the ledger says whether the delegate is on, and lists
// what awaits the operator as it stands where it is off or nobody can tell.
func TestLedgerSaysWhatItKnowsOfTheDelegate(t *testing.T) {
	const waiting = "  2026-09-15T21:01:00Z · Waive them?, on Slice · TH-0004\n"
	repo := decidedProject(t)
	inAgentCache := filepath.Join(repo.Root, ".flai-cache", "agents", "delegate", "config.json")
	broken := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(broken, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	actionsOn(t, config.AllProjects, "delegate")
	for name, c := range map[string]struct {
		config  string
		waiting bool
		want    []string
	}{
		"flai serve is down":      {configOf(t), false, []string{"The delegate is on, and is still to take 3 threads. flai serve, which starts it, does not run for this project: start it with flai host start."}},
		"no configuration":        {filepath.Join(t.TempDir(), "none.json"), true, []string{"The delegate is off"}},
		"in an agent's container": {inAgentCache, true, []string{"It is not known here whether the delegate is on", "this shell is in an agent's container"}},
		"a broken configuration":  {broken, true, []string{"It is not known here whether the delegate is on", "parse the configuration " + broken}},
	} {
		t.Run(name, func(t *testing.T) {
			out := ledgerIn(t, repo.Root, "--config", c.config)
			contains(t, "flai ledger", out, c.want...)
			if strings.Contains(out, waiting) != c.waiting {
				t.Errorf("the thread that waits is listed wrongly:\n%s", out)
			}
		})
	}
	t.Run("in a role's session", func(t *testing.T) {
		sessionOf(t, map[string]string{"FLAI_ROLE": guard.RoleOrchestrate, guard.StartedByEnv: guard.StartedByServe})
		contains(t, "flai ledger", ledgerIn(t, repo.Root), "Decided for you (2)")
	})
}
