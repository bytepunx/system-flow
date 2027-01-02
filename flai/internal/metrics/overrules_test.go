package metrics

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// decidedThread is a thread an agent opened at 2026-09-01T08:00:00Z, with the
// entries given after its question.
func decidedThread(id string, entries ...string) *threads.Thread {
	th := openedThread(id, "answered", "2026-09-01T08:00:00Z", "agent")
	th.Body += strings.Join(entries, "")
	return th
}

// entryOf is an entry as a thread's file has it.
func entryOf(at, heading, text string) string {
	return "\n### " + at + " " + heading + "\n" + text + "\n"
}

// decisionAt is a decision of the delegate's of classes, as flai writes one.
func decisionAt(at, classes string) string {
	return entryOf(at, "delegate (decision)", "Verdict: This one.\n\nClass: "+classes+"\n\nChoice: This.\n\nPassed over: there was no other option.\n\nReason: It fits.\n\nNo source: this decision rests on none.")
}

// overruleAt is the operator's overrule of the decision of the time of, as
// flai writes one.
func overruleAt(at, of string) string {
	return entryOf(at, digestOwner+" (overrule)", "Overrules: the decision of "+of+" delegate: This one.\n\nAnswer: No, that.")
}

// madeAndOverruled is the counts of decisions of which some are overruled, with the
// rate they make.
func madeAndOverruled(decisions, overruled int) OverruleCounts {
	c := OverruleCounts{Decisions: decisions, Overruled: overruled}
	if decisions > 0 {
		c.Rate = ratio(float64(overruled) / float64(decisions))
	}
	return c
}

// wantOverrules checks the total and every class, those not in classes having
// no decision and no rate.
func wantOverrules(t *testing.T, name string, got Overrules, total OverruleCounts, classes map[string]OverruleCounts) {
	t.Helper()
	want := Overrules{Total: total}
	for _, class := range manifest.DelegateClassNames() {
		want.Classes = append(want.Classes, ClassOverrules{Class: class, OverruleCounts: classes[class]})
	}
	if !reflect.DeepEqual(got, want) {
		gotJSON, _ := json.Marshal(got)
		wantJSON, _ := json.Marshal(want)
		t.Errorf("%s: overrules =\n%s\nwant\n%s", name, gotJSON, wantJSON)
	}
}

// S-1143: each class has its decisions, those overruled, and the rate of the
// two, not rounded, in ADR-0433's order, and the total is over them all. A
// decision of two classes is in both and once in the total, and a class whose
// decisions all stand has a rate of 0, which its JSON keeps.
func TestOverrulesCountEachClassOfDecision(t *testing.T) {
	ths := []*threads.Thread{
		decidedThread("TH-0001", decisionAt("2026-09-02T10:00:00Z", "design"), overruleAt("2026-09-02T11:00:00Z", "2026-09-02T10:00:00Z")),
		decidedThread("TH-0002", decisionAt("2026-09-03T10:00:00Z", "design, spend")),
		decidedThread("TH-0003", decisionAt("2026-09-04T10:00:00Z", "design")),
		decidedThread("TH-0004", decisionAt("2026-09-05T10:00:00Z", "scope, routine"), overruleAt("2026-09-06T10:00:00Z", "2026-09-05T10:00:00Z")),
		decidedThread("TH-0005"),
	}
	got := overrules(ths, coordStart, coordNow)
	wantOverrules(t, "several classes", got, madeAndOverruled(4, 2), map[string]OverruleCounts{
		"design": madeAndOverruled(3, 1), "scope": madeAndOverruled(1, 1), "spend": madeAndOverruled(1, 0), "routine": madeAndOverruled(1, 1),
	})
	var order []string
	for _, c := range got.Classes {
		order = append(order, c.Class)
	}
	if want := "design scope waivers protected_paths figures spend host outside routine"; strings.Join(order, " ") != want {
		t.Errorf("the classes are %v, want %s", order, want)
	}
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`{"class":"spend","decisions":1,"overruled":0,"rate":0}`,
		`{"class":"host","decisions":0,"overruled":0}`,
		`"total":{"decisions":4,"overruled":2,"rate":0.5}`,
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("the JSON lacks %s: %s", want, b)
		}
	}
}

// ADR-0438: a decision is counted by its own time. Overruled after the window
// it was made in, it stands in a report made before the overrule, is overruled
// in a later one whose window still holds it, and is nowhere, its overrule
// neither, once the window is past it.
func TestAnOverruleCountsInTheWindowOfItsDecision(t *testing.T) {
	ths := []*threads.Thread{decidedThread("TH-0001",
		decisionAt("2026-09-02T10:00:00Z", "scope"), overruleAt("2026-09-10T10:00:00Z", "2026-09-02T10:00:00Z"))}
	for _, c := range []struct {
		name, now string
		total     OverruleCounts
	}{
		{"before the overrule", "2026-09-05T12:00:00Z", madeAndOverruled(1, 0)},
		{"a second before the overrule", "2026-09-10T09:59:59Z", madeAndOverruled(1, 0)},
		{"at the overrule", "2026-09-10T10:00:00Z", madeAndOverruled(1, 1)},
		{"after the overrule, the decision in the window", "2026-09-15T12:00:00Z", madeAndOverruled(1, 1)},
		{"the overrule in the window, the decision before it", "2026-09-20T12:00:00Z", madeAndOverruled(0, 0)},
	} {
		now := parseTime(c.now)
		got := overrules(ths, now.Add(-14*24*time.Hour), now)
		wantOverrules(t, c.name, got, c.total, map[string]OverruleCounts{"scope": c.total})
	}
}

// ADR-0438: a decision overruled twice, which only a hand edit makes, is one
// overruled decision, and two decisions on one thread are two, each with its
// own overrule.
func TestOverrulesOfOneThread(t *testing.T) {
	const first, second = "2026-09-02T10:00:00Z", "2026-09-04T10:00:00Z"
	for _, c := range []struct {
		name    string
		entries []string
		want    OverruleCounts
	}{
		{"one decision overruled twice", []string{
			decisionAt(first, "figures"), overruleAt("2026-09-03T10:00:00Z", first), overruleAt("2026-09-03T11:00:00Z", first),
		}, madeAndOverruled(1, 1)},
		{"two decisions, each overruled", []string{
			decisionAt(first, "figures"), overruleAt("2026-09-03T10:00:00Z", first),
			decisionAt(second, "figures"), overruleAt("2026-09-05T10:00:00Z", second),
		}, madeAndOverruled(2, 2)},
		{"two decisions, the first overruled twice", []string{
			decisionAt(first, "figures"), overruleAt("2026-09-03T10:00:00Z", first),
			decisionAt(second, "figures"), overruleAt("2026-09-05T10:00:00Z", first),
		}, madeAndOverruled(2, 1)},
	} {
		got := overrules([]*threads.Thread{decidedThread("TH-0001", c.entries...)}, coordStart, coordNow)
		wantOverrules(t, c.name, got, c.want, map[string]OverruleCounts{"figures": c.want})
	}
}

// ADR-0438: the window holds its first and its last second, and neither the
// second before nor the one after.
func TestOverrulesCountTheWindowsEdges(t *testing.T) {
	for _, c := range []struct {
		name string
		at   time.Time
		want OverruleCounts
	}{
		{"a second before the start", coordStart.Add(-time.Second), madeAndOverruled(0, 0)},
		{"at the start", coordStart, madeAndOverruled(1, 0)},
		{"at now", coordNow, madeAndOverruled(1, 0)},
		{"a second after now", coordNow.Add(time.Second), madeAndOverruled(0, 0)},
	} {
		ths := []*threads.Thread{decidedThread("TH-0001", decisionAt(c.at.Format(workitem.TimeFormat), "host"))}
		wantOverrules(t, c.name, overrules(ths, coordStart, coordNow), c.want, map[string]OverruleCounts{"host": c.want})
	}
}

// ADR-0438: what is no decision, or no overrule, counts as none, and an entry
// flai cannot read stops nothing: a decision beside it still counts.
func TestOverrulesPassOverWhatIsNoDecisionAndWhatCannotBeRead(t *testing.T) {
	const at = "2026-09-02T10:00:00Z"
	design := map[string]OverruleCounts{"design": madeAndOverruled(1, 0)}
	for _, c := range []struct {
		name    string
		entries []string
		total   OverruleCounts
		classes map[string]OverruleCounts
	}{
		{"a leave", []string{entryOf(at, "delegate (left)", "Left to the operator: this thread is of a class of decision that is off, so the operator keeps it.\n\nClass: design")}, madeAndOverruled(0, 0), nil},
		{"an entry by delegate without the mark", []string{strings.Replace(decisionAt(at, "design"), " (decision)", "", 1)}, madeAndOverruled(0, 0), nil},
		{"a plain reply that disagrees", []string{decisionAt(at, "design"), entryOf("2026-09-02T11:00:00Z", digestOwner, "No, that.")}, madeAndOverruled(1, 0), design},
		{"an overrule of no decision there is", []string{decisionAt(at, "design"), overruleAt("2026-09-02T11:00:00Z", "2026-09-02T09:00:00Z")}, madeAndOverruled(1, 0), design},
		{"an overrule at no time there is", []string{decisionAt(at, "design"), overruleAt("2026-09-31T10:00:00Z", at)}, madeAndOverruled(1, 0), design},
		{"no class", []string{decisionAt(at, "")}, madeAndOverruled(0, 0), nil},
		{"a class flai does not know", []string{decisionAt(at, "taste"), overruleAt("2026-09-02T11:00:00Z", at)}, madeAndOverruled(1, 1), nil},
		{"a class flai does not know beside one it does", []string{decisionAt(at, "taste, design")}, madeAndOverruled(1, 0), design},
		{"a class named twice", []string{decisionAt(at, "design, design")}, madeAndOverruled(1, 0), design},
		{"a decision at no time there is", []string{decisionAt("2026-09-31T10:00:00Z", "design"), decisionAt(at, "design")}, madeAndOverruled(1, 0), design},
	} {
		got := overrules([]*threads.Thread{decidedThread("TH-0001", c.entries...)}, coordStart, coordNow)
		wantOverrules(t, c.name, got, c.total, c.classes)
	}
}

// S-1143: a project with no delegate, and one with no threads, has the nine
// classes and the total at 0, with no rate in the report's JSON.
func TestComputeReportsNoRateWithoutADelegate(t *testing.T) {
	var classes []string
	for _, name := range manifest.DelegateClassNames() {
		classes = append(classes, `{"class":"`+name+`","decisions":0,"overruled":0}`)
	}
	want := `"overrules":{"classes":[` + strings.Join(classes, ",") + `],"total":{"decisions":0,"overruled":0}}`
	for name, ths := range map[string][]*threads.Thread{"no delegate": digestThreads(), "no threads": nil} {
		b, err := json.Marshal(Compute(digestItems(), Options{Now: coordNow, Threads: ths}))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(b), want) {
			t.Errorf("%s: the report's JSON lacks %s", name, want)
		}
	}
}

// ADR-0438: Compute counts the decisions in its window on every thread,
// whatever the thread's status, the report's type and grouping, and its item,
// an archived one among them.
func TestComputeCountsOverrulesOnEveryThread(t *testing.T) {
	archived := claimItem("S-0001", workitem.Story, "2026-08-20T09:00:00Z", nil, workitem.Done, "2026-09-03T09:00:00Z")
	archived.Archived = true
	onArchived := decidedThread("TH-0001", decisionAt("2026-09-02T10:00:00Z", "design"), overruleAt("2026-09-04T10:00:00Z", "2026-09-02T10:00:00Z"))
	onArchived.Story, onArchived.Status = "S-0001", "resolved"
	ths := []*threads.Thread{
		onArchived,
		decidedThread("TH-0002", decisionAt("2026-09-02T10:00:00Z", "design")),
		decidedThread("TH-0003", decisionAt("2026-08-20T10:00:00Z", "design")), // before the window
	}
	for _, typ := range []string{workitem.Epic, workitem.Story, workitem.Task} {
		rep := Compute([]*workitem.Item{archived}, Options{Now: coordNow, Since: coordNow.Sub(coordStart), Type: typ, By: "nature", Threads: ths})
		wantOverrules(t, "a report of each "+typ, rep.Overrules, madeAndOverruled(2, 1), map[string]OverruleCounts{"design": madeAndOverruled(2, 1)})
	}
}
