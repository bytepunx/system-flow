package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// addEntries writes a resolved thread anchored on item with entries below its
// opener's question.
func addEntries(t *testing.T, root, id, item string, entries ...string) {
	t.Helper()
	doc := "---\nid: " + id + "\ntitle: Which\nanchor:\n  path: wip/kanban/stories/x.md\n  item: " + item +
		"\nstatus: resolved\nparticipants: [a, delegate]\ncreated: 2026-08-30T09:00:00Z\nupdated: 2026-08-30T09:00:00Z\n---\n\n# " + id +
		" Which\n\n## Entries\n\n### 2026-08-30T09:00:00Z agent-S-004\nWhich?\n"
	for _, e := range entries {
		doc += "\n### " + e + "\n"
	}
	if err := os.WriteFile(filepath.Join(root, "wip/threads", id+"-which.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

// summaryFindings is res's threads.decision-summary findings.
func summaryFindings(res *Result) []Finding {
	return slices.DeleteFunc(slices.Clone(res.Findings), func(f Finding) bool { return f.Rule != threads.RuleSummary })
}

// decided is the heading and text of a decision at minute 10.
func decided(verdict, choice, passedOver, reason string) string {
	return "2026-08-30T09:10:00Z delegate (decision)\nVerdict: " + verdict + "\n\nClass: scope\n\nChoice: " + choice + "\n\nPassed over: " + passedOver + "\n\nReason: " + reason + "\n\nNo source: this decision rests on none."
}

// ADR-0433 § 11: each summary rule a decision breaks is a warning on the
// line of its entry's heading, which --strict passes over.
func TestADecisionsSummaryIsReported(t *testing.T) {
	const none = "there was no other option."
	long := strings.TrimSpace(strings.Repeat("word ", 130))
	for _, c := range []struct {
		name, entry string
		want        []string
	}{
		{"no verdict", decided("", "That.", none, "It fits."), []string{"it has no verdict"}},
		{"a long verdict", decided(long, "That.", none, "It fits."), []string{"the verdict has 130 words, 105 over the limit of 25"}},
		{"two lines", decided("That.\nFor now.", "That.", none, "It fits."), []string{"the verdict has more than one line"}},
		{"an ID", decided("Do S-003 first.", "That.", none, "It fits."), []string{"the verdict names S-003"}},
		{"a long reason", decided("That.", "That.", none, long), []string{"the reason has 130 words, 10 over the limit of 120"}},
		{"an ID alone in the choice", decided("That.", "As S-003.", none, "It fits."), []string{"the choice names S-003 with no words beside it"}},
		{"an ID alone passed over", decided("That.", "That.", "\n\n- This\n- S-003", "It fits."), []string{"an option passed over names S-003 with no words beside it"}},
		{"an ID alone in the reason", decided("That.", "That.", none, "It fits. Per ADR-0433."), []string{"the reason names ADR-0433 with no words beside it"}},
		{"two rules", decided("Do S-003 first.", "That.", none, long), []string{"the verdict names S-003", "the reason has 130 words"}},
		{"a field missing", "2026-08-30T09:10:00Z delegate (decision)\nVerdict: Do S-003 first.", []string{"the verdict names S-003"}},
		{"no text", "2026-08-30T09:10:00Z delegate (decision)", []string{"it has no verdict"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := scopeProject(t)
			const good = "2026-08-30T09:05:00Z delegate (decision)\nVerdict: That.\n\nClass: scope\n\nChoice: That, as S-003 does it.\n\nPassed over: " + none + "\n\nReason: It fits.\n\nNo source: this decision rests on none."
			addEntries(t, root, "TH-0400", "S-004", good, "2026-08-30T09:07:00Z agent-S-004\nAnd then?", c.entry)
			res := runIn(t, root)
			got := summaryFindings(res)
			if len(got) != len(c.want) {
				t.Fatalf("found %+v, want %q", got, c.want)
			}
			data, err := os.ReadFile(filepath.Join(root, "wip/threads/TH-0400-which.md"))
			if err != nil {
				t.Fatal(err)
			}
			for i, f := range got {
				if f.Level != Warning || !f.advisory || !strings.HasPrefix(f.Message, "TH-0400, the delegate's decision of 2026-08-30T09:10:00Z: "+c.want[i]) {
					t.Errorf("found %+v, want an advisory warning of %q", f, c.want[i])
				}
				if line := strings.Split(string(data), "\n")[f.Line-1]; line != "### 2026-08-30T09:10:00Z delegate (decision)" {
					t.Errorf("line %d is %q", f.Line, line)
				}
			}
		})
	}
}

// Every entry that is no decision of the delegate's passes, whatever it says.
func TestOnlyADecisionsSummaryIsReported(t *testing.T) {
	root := scopeProject(t)
	text := "\nVerdict: S-003 " + strings.Repeat("word ", 130) + "\n\nS-003"
	var entries []string
	for _, author := range []string{"alex", "agent-S-004", "orchestrator (recommendation)", "delegate", "delegate (recommendation)", "delegate (left)", "alex (decision)"} {
		entries = append(entries, "2026-08-30T09:10:00Z "+author+text)
	}
	entries = append(entries, "2026-08-30T09:11:00Z alex\nConfirmed: the recommendation of 2026-08-30T09:10:00Z orchestrator.\n\nS-003")
	addEntries(t, root, "TH-0400", "S-004", entries...)
	if got := summaryFindings(runIn(t, root)); len(got) != 0 {
		t.Errorf("found %+v", got)
	}
}

// A thread that does not parse is reported as it was, and no further.
func TestAThreadThatDoesNotParseHasNoSummaryFinding(t *testing.T) {
	root := scopeProject(t)
	addEntries(t, root, "TH-0400", "S-004", decided("Do S-003 first.", "That.", "This", "It fits."))
	path := filepath.Join(root, "wip/threads/TH-0400-which.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), "title: Which", "title: [", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	res := runIn(t, root)
	if got := summaryFindings(res); len(got) != 0 {
		t.Errorf("found %+v", got)
	}
	if !slices.ContainsFunc(res.Findings, func(f Finding) bool { return f.Rule == "threads.front-matter" }) {
		t.Errorf("the thread that does not parse is not reported: %+v", res.Findings)
	}
}

// Scoped to a story, the finding on its own thread is kept, and passes
// --strict, and one on another story's is left out with its counts.
func TestScopedCheckLeavesOutADecisionSummaryOutsideTheStory(t *testing.T) {
	root := scopeProject(t)
	entry := decided("Do S-003 first.", "That.", "This", "It fits.")
	addEntries(t, root, "TH-0400", "S-004", entry)
	addEntries(t, root, "TH-0401", "S-003", entry)
	whole, scoped := runScoped(t, root, nil)
	if got := summaryFindings(whole); len(got) != 2 {
		t.Fatalf("unscoped, both should be reported: %+v", got)
	}
	got := summaryFindings(scoped)
	if len(got) != 1 || got[0].Outside || filepath.Base(got[0].Path) != "TH-0400-which.md" {
		t.Errorf("scoped to S-004, its own thread's alone should be kept: %+v", got)
	}
	assertCountsMatch(t, scoped)
	if !scoped.OK(true) {
		t.Errorf("scoped to S-004, the run should pass --strict: %+v", scoped.Findings)
	}
}

// runIn checks the project at root.
func runIn(t *testing.T, root string) *Result {
	t.Helper()
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	res, err := Run(repo, now)
	if err != nil {
		t.Fatal(err)
	}
	return res
}
