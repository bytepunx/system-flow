package serve

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// confirmLab is remindLab's project, owned by alex, with flai serve's
// confirmer over it in place of the reminder: a clock, and the orchestrate
// and delegate host actions as fields.
type confirmLab struct {
	*remindLab
	orchestrate bool
	delegate    bool
	c           *confirmer
}

// newConfirmLab is the project with orchestration.permissions.confirm_after
// set to after, "" for unset, and the orchestrate host action on.
func newConfirmLab(t *testing.T, after string) *confirmLab {
	t.Helper()
	lab := &confirmLab{remindLab: newRemindLab(t, ""), orchestrate: true}
	lab.confirmAfter(after)
	lab.c = &confirmer{e: Entry{Key: "harbour", Name: "Harbour", Root: lab.root}, now: func() time.Time { return lab.at },
		log: slog.New(slog.NewTextHandler(&lab.logs, nil)), orchestrating: func() bool { return lab.orchestrate }, delegating: func() bool { return lab.delegate }}
	return lab
}

// confirmAfter writes the manifest with confirm_after set to after, "" for
// unset.
func (lab *confirmLab) confirmAfter(after string) {
	lab.t.Helper()
	m := "version: 1\nname: Harbour\nkey: harbour\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"
	if after != "" {
		m += "orchestration:\n  permissions:\n    answer_threads: recommend\n    confirm_after: " + after + "\n"
	}
	if err := os.WriteFile(filepath.Join(lab.root, "system-flow.yaml"), []byte(m), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

func (lab *confirmLab) look() { lab.c.look(context.Background()) }

// recommendAs has author recommend an answer on id, now, marked for the
// operator alone when operatorOnly.
func (lab *confirmLab) recommendAs(id, author string, operatorOnly bool) {
	lab.t.Helper()
	if _, err := threads.ReplyWith(lab.repo, id, author, "Nine, as the design says.", lab.at,
		threads.Marks{Recommendation: true, OperatorOnly: operatorOnly, Source: threads.Source{Path: "design"}}); err != nil {
		lab.t.Fatal(err)
	}
}

func (lab *confirmLab) thread(id string) *threads.Thread {
	lab.t.Helper()
	th, err := threads.Get(lab.repo, id)
	if err != nil {
		lab.t.Fatal(err)
	}
	return th
}

func (lab *confirmLab) file(id string) string {
	lab.t.Helper()
	data, err := os.ReadFile(lab.thread(id).Path)
	if err != nil {
		lab.t.Fatal(err)
	}
	return string(data)
}

func (lab *confirmLab) activity() *workitem.Activity {
	lab.t.Helper()
	a, err := lab.repo.Activity(workitem.ActivityOrchestrator)
	if err != nil {
		lab.t.Fatal(err)
	}
	return a
}

// I-0195: a planner's question the orchestrator recommended on within
// minutes waited on the operator for a day or more. With confirm_after set,
// flai serve confirms it once it has waited that long, and not before; the
// entry is its own, the thread answered, and the confirmation logged in the
// orchestrator's activity at no cost, once.
func TestARecommendationLeftUnansweredPastConfirmAfterIsConfirmedByFlaiServe(t *testing.T) {
	lab := newConfirmLab(t, "48h")
	id := lab.ask(lab.story, "planner-"+lab.story, "Which port?")
	lab.after(3 * time.Minute)
	lab.recommendAs(id, "orchestrator", false)
	recAt := lab.at.Format(workitem.TimeFormat)
	lab.after(48*time.Hour - time.Second)
	lab.look()
	if th := lab.thread(id); th.PendingRecommendation() == nil || len(lab.activity().Entries) != 0 {
		t.Fatalf("confirmed a second before confirm_after:\n%s", lab.file(id))
	}
	lab.after(time.Second)
	lab.look()
	th := lab.thread(id)
	es := th.Entries()
	last := es[len(es)-1]
	if last.Author != threads.TimeoutAuthor || !last.ConfirmsByTimeout() || th.Status != "answered" || th.PendingRecommendation() != nil {
		t.Fatalf("not confirmed by flai serve at confirm_after (status %s):\n%s", th.Status, lab.file(id))
	}
	if want := "Confirmed the recommendation of " + recAt + " orchestrator after 48h with no answer from the operator"; !strings.Contains(last.Text, want) {
		t.Errorf("the confirmation says %q, want it to say %q", last.Text, want)
	}
	a := lab.activity()
	if len(a.Entries) != 1 {
		t.Fatalf("the orchestrator's activity has %d entries, want the confirmation's alone", len(a.Entries))
	}
	e := a.Entries[0]
	if e.Seconds != 0 || e.Cost != 0 || a.AccruedSeconds != 0 || a.AccruedCost != 0 {
		t.Errorf("the confirmation was charged %ds and $%v (totals %ds, $%v), want nothing", e.Seconds, e.Cost, a.AccruedSeconds, a.AccruedCost)
	}
	if e.Trigger != ConfirmTrigger {
		t.Errorf("the activity's trigger is %q, want %q", e.Trigger, ConfirmTrigger)
	}
	// the orchestrator's next activity is measured from its own last entry,
	// not from flai serve's confirmation
	m, err := readActivity(Dir(t.TempDir()), lab.root, "harbour", workitem.ActivityOrchestrator)
	if err != nil {
		t.Fatalf("readActivity: %v", err)
	}
	if !m.last.IsZero() {
		t.Errorf("readActivity measures from %v, want the confirmation passed over", m.last)
	}
	if strings.Join(e.Items, ",") != id+","+lab.story || !e.At.Equal(lab.at) {
		t.Errorf("the activity names %v at %s, want %s and %s at %s", e.Items, e.At, id, lab.story, lab.at)
	}
	if want := "flai serve confirmed the orchestrator's recommendation of " + recAt + " on " + id + " after 48h with no answer from the operator (orchestration.permissions.confirm_after)"; e.Summary != want {
		t.Errorf("the activity says %q, want %q", e.Summary, want)
	}
	logs := lab.logs.String()
	for _, f := range []string{"thread=" + id, "item=" + lab.story, "waited_hours=48", "project=harbour", "component=serve"} {
		if !strings.Contains(logs, f) {
			t.Errorf("the log lacks %s:\n%s", f, logs)
		}
	}

	// a second look writes nothing
	before := lab.file(id)
	lab.after(time.Hour)
	lab.look()
	if after := lab.file(id); after != before || len(lab.activity().Entries) != 1 {
		t.Errorf("a second look wrote again:\n%s", after)
	}
	if strings.Contains(lab.logs.String(), "level=WARN") {
		t.Errorf("a look warned:\n%s", lab.logs.String())
	}
}

// ADR-0206 items 2 and 3: nothing is confirmed while the setting is unset,
// the orchestrate host action is off, or the thread does not qualify.
func TestNoRecommendationIsConfirmedThatDoesNotQualify(t *testing.T) {
	agent := func(lab *confirmLab) string { return "agent-" + lab.story }
	cases := []struct {
		name  string
		after string
		setup func(lab *confirmLab) string // makes the thread and answers its ID
	}{
		{"confirm_after unset", "", func(lab *confirmLab) string {
			id := lab.ask(lab.story, agent(lab), "Which port?")
			lab.recommendAs(id, "orchestrator", false)
			return id
		}},
		{"confirm_after 0", "0", func(lab *confirmLab) string {
			id := lab.ask(lab.story, agent(lab), "Which port?")
			lab.recommendAs(id, "orchestrator", false)
			return id
		}},
		{"orchestrate off", "1h", func(lab *confirmLab) string {
			lab.orchestrate = false
			id := lab.ask(lab.story, agent(lab), "Which port?")
			lab.recommendAs(id, "orchestrator", false)
			return id
		}},
		{"for the operator alone", "1h", func(lab *confirmLab) string {
			id := lab.ask(lab.story, agent(lab), "Buy the domain?")
			lab.recommendAs(id, "orchestrator", true)
			return id
		}},
		{"opened by the operator", "1h", func(lab *confirmLab) string {
			id := lab.ask(lab.story, "alex", "Which port?")
			lab.recommendAs(id, "orchestrator", false)
			return id
		}},
		{"opened by flai serve", "1h", func(lab *confirmLab) string {
			id := lab.ask(lab.story, threads.TimeoutAuthor, "Upgrade flai?")
			lab.recommendAs(id, "orchestrator", false)
			return id
		}},
		{"a permission prompt", "1h", func(lab *confirmLab) string {
			id := lab.ask(lab.story, agent(lab), "Allow Write .claude/settings.json?")
			lab.recommendAs(id, "orchestrator", false)
			return id
		}},
		{"recommended by another", "1h", func(lab *confirmLab) string {
			id := lab.ask(lab.story, agent(lab), "Which port?")
			lab.recommendAs(id, "planner-"+lab.story, false)
			return id
		}},
		{"the operator wrote since", "1h", func(lab *confirmLab) string {
			id := lab.ask(lab.story, agent(lab), "Which port?")
			lab.recommendAs(id, "orchestrator", false)
			lab.after(time.Minute)
			lab.reply(id, "alex", "Let me think about it.")
			lab.after(time.Minute)
			lab.reply(id, agent(lab), "Waiting on you.")
			return id
		}},
		{"on a story done", "1h", func(lab *confirmLab) string {
			id := lab.ask(lab.story, agent(lab), "Which port?")
			lab.recommendAs(id, "orchestrator", false)
			lab.finish(lab.story, workitem.Done)
			return id
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			lab := newConfirmLab(t, tc.after)
			id := tc.setup(lab)
			before := lab.file(id)
			lab.after(72 * time.Hour)
			lab.look()
			if after := lab.file(id); after != before {
				t.Errorf("the thread was written:\n%s", after)
			}
			if n := len(lab.activity().Entries); n != 0 {
				t.Errorf("the orchestrator's activity has %d entries, want none", n)
			}
			if strings.Contains(lab.logs.String(), "level=WARN") {
				t.Errorf("a thread that does not qualify was warned of:\n%s", lab.logs.String())
			}
		})
	}
}

// I-0441, TH-1349, ADR-0345: agent-S-0864 asked the operator to set
// analysis.agent in system-flow.yaml, an act only the operator can carry
// out; the orchestrator recommended it without marking its recommendation,
// and after confirm_after flai serve confirmed it and started the agent
// again with nothing changed. A thread its opener marked for the operator
// alone is passed over: no flai serve entry, the thread open, nothing in the
// orchestrator's activity, no warning, and the run that ended asking on it is
// not answered, so the launcher does not start the agent again. The same
// thread unmarked is still confirmed, and its run answered.
func TestAThreadItsOpenerMarkedForTheOperatorAloneIsNotConfirmed(t *testing.T) {
	for _, tc := range []struct {
		name   string
		marked bool
	}{{"marked", true}, {"unmarked", false}} {
		marked := tc.marked
		t.Run(tc.name, func(t *testing.T) {
			lab := newConfirmLab(t, "48h")
			agent := "agent-" + lab.story
			asked := lab.at
			th, err := threads.New(lab.repo, threads.NewOptions{Title: "Set analysis.agent back to claude-code?", On: lab.story, Author: agent,
				Text: "Set analysis.agent to claude-code in system-flow.yaml: I may not write it.", Now: asked, OperatorOnly: marked})
			if err != nil {
				t.Fatal(err)
			}
			id := th.ID
			lab.after(3 * time.Minute)
			if _, err := threads.ReplyWith(lab.repo, id, "orchestrator", "Set it to claude-code. I change no files.", lab.at,
				threads.Marks{Recommendation: true, Source: threads.Source{Path: "design"}}); err != nil {
				t.Fatal(err)
			}
			// the run of the story's agent that ended asking on the thread
			run := AgentRun{Story: lab.story, Agent: agent, Thread: id, Outcome: OutcomeAsked,
				Started: asked.Add(-time.Hour).Format(time.RFC3339), Ended: asked.Format(time.RFC3339)}
			before := lab.file(id)
			lab.after(48 * time.Hour)
			lab.look()
			th = lab.thread(id)
			es := th.Entries()
			confirmed := es[len(es)-1].ConfirmsByTimeout()
			if !marked {
				if !confirmed || th.Status != "answered" || answered(lab.repo, &run) != id {
					t.Fatalf("the unmarked thread was not confirmed and answered (status %s):\n%s", th.Status, lab.file(id))
				}
				return
			}
			if after := lab.file(id); after != before || confirmed || th.Status != "open" || th.PendingRecommendation() == nil {
				t.Errorf("flai serve confirmed a thread its opener marked for the operator alone (status %s):\n%s", th.Status, after)
			}
			if got := answered(lab.repo, &run); got != "" {
				t.Errorf("the asking agent's run is answered by %q: the launcher would start it again with nothing changed", got)
			}
			if n := len(lab.activity().Entries); n != 0 {
				t.Errorf("the orchestrator's activity has %d entries, want none", n)
			}
			if strings.Contains(lab.logs.String(), "level=WARN") {
				t.Errorf("a marked thread was warned of, not passed over:\n%s", lab.logs.String())
			}
		})
	}
}

// ADR-0433 § 8: while the delegate host action is on nothing is confirmed by
// timeout, whatever confirm_after says, and the first look after it is turned
// off confirms what waited long enough meanwhile.
func TestNothingIsConfirmedByTimeoutWhileTheDelegateIsOn(t *testing.T) {
	for after, confirmed := range map[string]bool{"48h": true, "0": false} {
		lab := newConfirmLab(t, after)
		lab.delegate = true
		id := lab.ask(lab.story, "agent-"+lab.story, "Which port?")
		lab.recommendAs(id, "orchestrator", false)
		before := lab.file(id)
		for range 3 {
			lab.after(48 * time.Hour)
			lab.look()
		}
		if got := lab.file(id); got != before || lab.logs.String() != "" {
			t.Errorf("confirm_after %s, with the delegate on:\n%s\n%s", after, got, lab.logs.String())
		}
		lab.delegate = false
		lab.look()
		if got := lab.thread(id).PendingRecommendation() == nil; got != confirmed {
			t.Errorf("confirm_after %s, with the delegate off again: confirmed %v, want %v", after, got, confirmed)
		}
	}
}

// ADR-0433 § 6: a recommendation on a thread whose opener marked it as
// needing a credential is passed over, with no warning at any look, whether
// the delegate is on or off.
func TestAThreadThatNeedsACredentialIsNotConfirmedByTimeout(t *testing.T) {
	for _, on := range []bool{true, false} {
		lab := newConfirmLab(t, "48h")
		lab.delegate = on
		th, err := threads.New(lab.repo, threads.NewOptions{Title: "A token", On: lab.story, Author: "agent-" + lab.story, Text: "Create one.", Now: lab.at, NeedsCredential: true})
		if err != nil {
			t.Fatal(err)
		}
		lab.recommendAs(th.ID, "orchestrator", false)
		before := lab.file(th.ID)
		for range 2 {
			lab.after(48 * time.Hour)
			lab.look()
		}
		if got := lab.file(th.ID); got != before || lab.logs.String() != "" || len(lab.activity().Entries) != 0 {
			t.Errorf("the delegate on %v:\n%s\n%s", on, got, lab.logs.String())
		}
	}
}

// The confirmer reads both host actions from the host's agent settings at
// each look.
func TestTheConfirmerReadsTheTwoHostActions(t *testing.T) {
	var cfg AgentConfig
	c := newConfirmer(Options{Agent: func(string) AgentConfig { return cfg }}, Entry{})
	cfg.Orchestrate = true
	if !c.orchestrating() || c.delegating() {
		t.Error("with orchestrate on alone")
	}
	cfg = AgentConfig{Delegate: true}
	if c.orchestrating() || !c.delegating() {
		t.Error("with delegate on alone")
	}
	if none := newConfirmer(Options{}, Entry{}); none.orchestrating() || none.delegating() {
		t.Error("with no agent settings")
	}
}

// A setting that is not a duration confirms nothing and is warned of once,
// not every minute.
func TestAConfirmAfterNotADurationIsWarnedOfOnce(t *testing.T) {
	lab := newConfirmLab(t, "two days")
	id := lab.ask(lab.story, "agent-"+lab.story, "Which port?")
	lab.recommendAs(id, "orchestrator", false)
	before := lab.file(id)
	for range 3 {
		lab.after(24 * time.Hour)
		lab.look()
	}
	if after := lab.file(id); after != before {
		t.Errorf("the thread was written:\n%s", after)
	}
	if n := strings.Count(lab.logs.String(), "level=WARN"); n != 1 {
		t.Errorf("warned %d times, want once:\n%s", n, lab.logs.String())
	}
}

// A confirmation that cannot be written is warned of once per thread and
// error, not at every look, and logs no activity.
func TestAConfirmationThatFailsIsWarnedOfOncePerThread(t *testing.T) {
	lab := newConfirmLab(t, "1h")
	id := lab.ask(lab.story, "agent-"+lab.story, "Which port?")
	lab.recommendAs(id, "orchestrator", false)
	dir := threads.Dir(lab.repo)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	for range 3 {
		lab.after(time.Hour)
		lab.look()
	}
	logs := lab.logs.String()
	if n := strings.Count(logs, "level=WARN"); n != 1 || !strings.Contains(logs, "thread="+id) {
		t.Errorf("warned %d times, want once naming %s:\n%s", n, id, logs)
	}
	if n := len(lab.activity().Entries); n != 0 {
		t.Errorf("the orchestrator's activity has %d entries, want none", n)
	}
}
