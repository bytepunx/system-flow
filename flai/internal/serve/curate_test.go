//go:build !windows

package serve

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/actions"
	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/digest"
	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// curateLab is an agentLab whose command is a curator stub: it writes what it
// was given to curate.txt, prints stream-curate as its output when there is
// one, copies the entry files staged under digest-stage into design/digest,
// as flai digest new and edit would have written them, waits while held
// until released, and exits with the code in exit-curate when there is one.
// The curate action is on.
func curateLab(t *testing.T) *agentLab {
	t.Helper()
	lab := newAgentLab(t)
	stub := filepath.Join(lab.outDir, "curate-agent")
	d := lab.outDir
	script := "#!/bin/sh\n" +
		"{ echo \"args: $*\"; echo \"dir: $(pwd)\"; echo \"agent: $FLAI_AGENT\"; echo \"story: ${FLAI_STORY-unset}\"; echo \"role: $FLAI_ROLE\"; echo \"item: ${FLAI_ITEM-unset}\"; echo \"since: ${FLAI_SINCE-unset}\"; echo \"session: $FLAI_SESSION\"; echo \"by: $FLAI_STARTED_BY\"; } > \"" + d + "/curate.txt\"\n" +
		"[ -f \"" + d + "/stream-curate\" ] && cat \"" + d + "/stream-curate\"\n" +
		"if [ -d \"" + d + "/digest-stage\" ]; then mkdir -p design/digest; cp \"" + d + "\"/digest-stage/*.md design/digest/; fi\n" +
		"while [ -f \"" + d + "/hold\" ] && [ ! -f \"" + d + "/release-curate\" ]; do sleep 0.05; done\n" +
		"touch \"" + d + "/ended-$$\"\n" +
		"[ -f \"" + d + "/exit-curate\" ] && exit \"$(cat \"" + d + "/exit-curate\")\"\n" +
		"exit 0\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Command, lab.cfg.Curate = []string{stub, "story={story}"}, true
	return lab
}

func (lab *agentLab) curate(since string) (*AgentRun, error) {
	return Curate(context.Background(), lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, since, TriggerAsked)
}

// curateHere has the lab's launcher start the curator, as the operator
// asked, and wait for it, as a serving flai would.
func (lab *agentLab) curateHere(since string) bool {
	lab.l.mu.Lock()
	defer lab.l.mu.Unlock()
	started, _ := lab.l.curate(context.Background(), lab.cfg, nil, since, TriggerAsked, "")
	return started
}

// curatorGiven is what the curator stub was given, once it has written it.
func (lab *agentLab) curatorGiven() string {
	lab.t.Helper()
	out := filepath.Join(lab.outDir, "curate.txt")
	waitFor(lab.t, "the curator stub ran", func() bool {
		data, _ := os.ReadFile(out)
		return strings.Contains(string(data), "by: ")
	})
	data, _ := os.ReadFile(out)
	return string(data)
}

// curatorRuns has the stub print a stream of two calls from at, a minute
// apart, and final as its last word.
func (lab *agentLab) curatorRuns(final string, at time.Time) {
	lab.t.Helper()
	session := "s-" + at.Format("150405")
	end := strings.Replace(streamFinal(final, 2000, 0.5), `"session_id":"s"`, `"session_id":"`+session+`"`, 1)
	stream := strings.Join([]string{streamCall(session, session+"-m1", at, 999), streamCall(session, session+"-m2", at.Add(time.Minute), 999), end}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-curate"), []byte(stream), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// curatorLimited has the stub print I-0212's stream, a run the harness
// refused on its usage limit, and exit 1, as that run did.
func (lab *agentLab) curatorLimited() { lab.curatorLimitedOn(limitStream) }

// unresetStream is I-0212's stream without its rate_limit_event: a run that
// ends on the usage limit with no reset time named.
var unresetStream = slices.Delete(slices.Clone(limitStream), 2, 3)

// curatorLimitedOn has the stub print stream, a run that ends on the usage
// limit, and exit 1.
func (lab *agentLab) curatorLimitedOn(stream []string) {
	lab.t.Helper()
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-curate"), []byte(strings.Join(stream, "\n")+"\n"), 0o644); err != nil {
		lab.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.outDir, "exit-curate"), []byte("1"), 0o644); err != nil {
		lab.t.Fatal(err)
	}
}

// curatorEnded has the lab's launcher start the curator as the operator
// asked, or, with resetAt, again once the usage limit its last run ended on
// reset at resetAt, as the scheduler does, and returns the run as recorded
// once the launcher no longer waits for it.
func (lab *agentLab) curatorEnded(resetAt string) *AgentRun {
	lab.t.Helper()
	lab.l.mu.Lock()
	started, _ := lab.l.curate(context.Background(), lab.cfg, nil, "", TriggerAsked, resetAt)
	lab.l.mu.Unlock()
	if !started {
		lab.t.Fatalf("not started: %+v", lab.state().Curator)
	}
	waitFor(lab.t, "the curator run ended", func() bool { r := lab.state().Curator; return r != nil && r.Ended != "" })
	lab.settle()
	return lab.state().Curator
}

// allThreads are the project's threads.
func (lab *agentLab) allThreads() []*threads.Thread {
	lab.t.Helper()
	ths, err := threads.List(lab.repo)
	if err != nil {
		lab.t.Fatal(err)
	}
	return ths
}

// curateEntries are the journal's curate entries by flai serve.
func (lab *agentLab) curateEntries() []hostapi.Entry {
	return slices.DeleteFunc(lab.entries(), func(e hostapi.Entry) bool {
		return e.Action != "curate" || e.Method != "serve.curate" || e.By != "flai serve"
	})
}

// raisedOnce checks that run's limit is raised on one thread to the operator
// on system-flow.yaml, by flai serve, titled title, recorded on the run,
// journalled, its text naming each of want; and that a second end of the
// same run, and a look, open no other.
func (lab *agentLab) raisedOnce(run *AgentRun, title string, want ...string) {
	lab.t.Helper()
	ths := lab.allThreads()
	if len(ths) != 1 {
		lab.t.Fatalf("threads = %d, want one", len(ths))
	}
	th := ths[0]
	if run.LimitThread != th.ID || th.Title != title || th.Anchor.Path != "system-flow.yaml" || th.Anchor.Item != "" || !slices.Equal(th.Participants, []string{"flai serve"}) || th.Status != "open" {
		lab.t.Errorf("thread = %+v, run's limit_thread %q; want %q on system-flow.yaml by flai serve, recorded on the run", th, run.LimitThread, title)
	}
	started := "The run started at " + run.Started + ", started by asked."
	said := []string{"No digest entry is written until the curator runs.", started, run.Log, "flai serve schedules no retry for this limit.",
		"**Curate now** starts the curator at any time.", "The next acceptance, or `digest.schedule` coming round, starts it"}
	for _, w := range append(said, want...) {
		if !strings.Contains(th.Body, w) {
			lab.t.Errorf("the thread's text does not name %q:\n%s", w, th.Body)
		}
	}
	// S-1034: the thread carries the operator's Curate now, curate.run with
	// no params followed on the curator's page, and names no command for it
	es := th.Entries()
	if len(es) != 1 {
		lab.t.Fatalf("entries = %+v, want the opening one", es)
	}
	act := tierActOn(lab.t, es[0], "curate.run")
	if len(es[0].Actions) != 1 || len(act.Params) != 0 || act.Label != "Curate now" || act.Follow.Kind != actions.FollowAgent {
		lab.t.Errorf("actions = %+v, want Curate now alone, followed on the curator's page", es[0].Actions)
	}
	if strings.Contains(es[0].Text, "flai curate") {
		lab.t.Errorf("the thread's text still names flai curate:\n%s", es[0].Text)
	}
	if data, err := os.ReadFile(lab.o.Dir.agents()); err != nil || !strings.Contains(string(data), `"limit_thread": "`+th.ID+`"`) {
		lab.t.Errorf("serve/agents.json does not record the thread (%v):\n%s", err, data)
	}
	j := lab.curateEntries()
	if len(j) != 2 || j[1].Outcome != "done" || !strings.HasPrefix(j[1].Detail, "opened "+th.ID+": the curator's run started at "+run.Started+" ended on the harness's usage limit") {
		lab.t.Errorf("journal: %+v, want the start and the thread's opening", j)
	}
	again := *run
	again.Ended, again.Exit, again.Outcome, again.Why, again.ResetsAt, again.LimitThread = "", nil, "", "", "", ""
	lab.l.curateEnded(&again, nil)
	lab.l.look(context.Background(), false)
	if n := len(lab.allThreads()); n != 1 || lab.state().Curator.LimitThread != th.ID || len(lab.curateEntries()) != 2 {
		lab.t.Errorf("a second end: %d threads, limit_thread %q, journal %+v; want the one thread, still recorded", n, lab.state().Curator.LimitThread, lab.curateEntries())
	}
}

// I-0212, ADR-0214 §7: a retry that ends on the usage limit again is raised
// to the operator on one thread, naming the run, the harness's text, and the
// reset time, and what starts the curator again.
func TestACuratorRetryOnTheUsageLimitAgainIsRaisedOnce(t *testing.T) {
	lab := curateLab(t)
	lab.curatorLimited()
	run := lab.curatorEnded("2026-10-21T08:00:00Z")
	if !run.Retry || run.Outcome != OutcomeFailed || run.ResetsAt != limitResetsAt {
		t.Errorf("run = %+v, want a retry failed on the limit", run)
	}
	lab.raisedOnce(run, "The curator ended on the harness's usage limit twice; start it when the limit allows",
		"twice in a row: its retry, started once the limit reset, ended on it again.", "It "+limitWhyText+".", limitSaid, "once the limit resets at "+limitResetsAt+".")
}

// I-0212, ADR-0214 §7: a run on the usage limit whose harness named no reset
// time is raised to the operator on one thread, saying so.
func TestACuratorRunOnALimitWithNoResetTimeIsRaisedOnce(t *testing.T) {
	lab := curateLab(t)
	lab.curatorLimitedOn(unresetStream)
	run := lab.curatorEnded("")
	if run.Retry || run.Outcome != OutcomeFailed || run.ResetsAt != "" {
		t.Errorf("run = %+v, want a first run failed on the limit, with no reset time", run)
	}
	lab.raisedOnce(run, "The curator ended on the harness's usage limit with no reset time; start it when the limit allows",
		"and the harness named no reset time.", "It ended on the harness's usage limit (usage_limit_reached, 429); it named no reset time.", limitSaid, "starts it too.")
}

// ADR-0332 §4: a curator run that ends on the harness's failed login, which
// names no reset time, opens no thread of ADR-0214 §7 saying it ended on the
// usage limit: it is failed on the login, and the thread on a failed login,
// which the budget state it sets opens at a look, covers it.
func TestACuratorRunOnTheFailedLoginOpensNoUsageLimitThread(t *testing.T) {
	lab := curateLab(t)
	data, err := os.ReadFile(authExpiredResult)
	if err != nil {
		t.Fatal(err)
	}
	lab.curatorLimitedOn(strings.Split(strings.TrimSpace(string(data)), "\n"))
	run := lab.curatorEnded("")
	if run.Retry || run.Outcome != OutcomeFailed || run.ResetsAt != "" || run.Why != loginWhyText || run.LimitThread != "" {
		t.Errorf("run = %+v, want a first run failed on the login, with no reset time and no thread", run)
	}
	if j := lab.curateEntries(); len(j) != 1 {
		t.Errorf("journal: %+v, want the start alone", j)
	}
	lab.l.look(context.Background(), false)
	ths := lab.allThreads()
	if len(ths) != 1 || !strings.HasPrefix(ths[0].Title, loginThreadPrefix) {
		t.Fatalf("threads = %+v, want the one thread on the failed login", ths)
	}
}

// ADR-0214 §7: a thread on the curator's usage limit that cannot be opened is
// warned of and journalled failed, and no thread is recorded on the run.
func TestACuratorLimitThreadThatCannotBeOpenedIsWarnedOf(t *testing.T) {
	lab := curateLab(t)
	dir := threads.Dir(lab.repo)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	lab.curatorLimited()
	run := lab.curatorEnded("2026-10-21T08:00:00Z")
	if run.LimitThread != "" || run.Outcome != OutcomeFailed || run.ResetsAt != limitResetsAt {
		t.Errorf("run = %+v, want failed on the limit, with no thread", run)
	}
	j := lab.curateEntries()
	if len(j) != 2 || j[1].Outcome != "failed" || !strings.HasPrefix(j[1].Detail, "could not open a thread on system-flow.yaml for the curator's run started at "+run.Started+", which ended on the harness's usage limit again, as flai serve's retry: ") {
		t.Errorf("journal: %+v, want the start and the failed opening", j)
	}
	if logged := lab.logText(); !strings.Contains(logged, `level=WARN msg="thread on the curator's usage limit not opened"`) {
		t.Errorf("not warned:\n%s", logged)
	}
}

// curatorActivity is the curator's activity document once it holds n entries.
func (lab *agentLab) curatorActivity(n int) *workitem.Activity {
	lab.t.Helper()
	waitFor(lab.t, "the curator's activity logged", func() bool {
		doc, err := lab.repo.Activity(workitem.ActivityCurator)
		return err == nil && len(doc.Entries) == n
	})
	doc, _ := lab.repo.Activity(workitem.ActivityCurator)
	return doc
}

// S-0431: the curator is started for the project in its main checkout, as
// the curator with FLAI_ROLE=curate and no story or item, logged as the
// curator's run, and recorded as the project's curator, marked with its role,
// apart from the orchestrator's, the analyzer's, and the stories' runs, with
// its since and what started it; a second run is refused while the first
// runs, naming it; once its process is gone, the next look settles it.
func TestTheCuratorIsStartedForTheProject(t *testing.T) {
	t.Setenv("FLAI_ITEM", "E-0999") // the session that ran flai curate
	lab := curateLab(t)
	lab.hold()
	run, err := lab.curate("2026-10-01")
	if err != nil {
		t.Fatal(err)
	}
	if run.Agent != "curator" || run.Role != "curate" || run.Since != "2026-10-01" || run.Trigger != "asked" || run.Story != "" || run.Item != "" || run.Focus != "" || run.PID == 0 || run.Session == "" || run.Harness != "command" || run.Command != "curate-agent" {
		t.Errorf("run = %+v", run)
	}
	if data, err := os.ReadFile(lab.o.Dir.agents()); err != nil || !strings.Contains(string(data), `"curator": {`) || !strings.Contains(string(data), `"role": "curate"`) || !strings.Contains(string(data), `"since": "2026-10-01"`) {
		t.Errorf("serve/agents.json does not record the curator's run (%v):\n%s", err, data)
	}
	logs, err := lab.o.Dir.ActivityLogs("t", workitem.ActivityCurator)
	if err != nil || len(logs) != 1 || logs[0] != run.Log || !strings.HasPrefix(filepath.Base(run.Log), "t-curator-") {
		t.Errorf("curator logs = %v (%v), want the run's %s", logs, err, run.Log)
	}
	got := lab.curatorGiven()
	real, _ := filepath.EvalSymlinks(lab.root)
	for _, want := range []string{"args: story=\n", "dir: " + real + "\n", "agent: curator\n", "story: unset\n", "role: curate\n", "item: unset\n", "since: 2026-10-01\n", "session: 2", "by: flai-serve\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the curator was given\n%s\nwithout %q", got, want)
		}
	}
	if st := lab.state(); !st.Curator.same(run) || st.Orchestrator != nil || st.Analyzer != nil || st.Running != nil || len(st.Stories) != 0 {
		t.Errorf("state = %+v, want the run as the project's curator alone", st)
	}
	j := lab.entries()
	if len(j) != 1 || j[0].Action != "curate" || j[0].Method != "serve.curate" || j[0].Outcome != "done" || !strings.Contains(j[0].Detail, "started curate-agent (command) to curate, since 2026-10-01, as curator (pid ") {
		t.Errorf("journal: %+v", j)
	}
	_, err = lab.curate("")
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, "the curator is already running for this project (since 2026-10-01, started by asked, pid ") || !strings.Contains(no.Why, "started "+run.Started) || !strings.Contains(no.Why, run.Log) {
		t.Errorf("a second run: %v", err)
	}
	if st := lab.state(); !st.Curator.same(run) || len(lab.entries()) != 1 {
		t.Errorf("the refused run was recorded: %+v %+v", st.Curator, lab.entries())
	}
	// a story's agent is not held back by it
	story := lab.ready("Beside")
	lab.l.look(context.Background(), false)
	waitFor(t, "the story's agent started beside the curator", func() bool { return lab.run(story) != nil })
	lab.release("curate")
	lab.release(story)
}

// curatorSettled records the project's curator run as ended, as the serving
// flai does once a handed-over run's process is gone.
func (lab *agentLab) curatorSettled() {
	lab.t.Helper()
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		ended := *s.Curator
		ended.Ended, ended.Outcome = time.Now().UTC().Format(time.RFC3339), OutcomeWorked
		s.put(&ended)
	})
}

// S-0431: a curator run whose process is gone while no launcher waits for
// it, as one flai curate started is, is settled at the next look, worked,
// apart from the orchestrator's run.
func TestACuratorRunGoneIsSettledAtALook(t *testing.T) {
	lab := curateLab(t)
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	orchestrator := &AgentRun{Agent: "orchestrator", Started: "2026-10-03T09:00:00Z", Ended: "2026-10-03T09:30:00Z", Outcome: OutcomeWorked}
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(orchestrator)
		s.put(&AgentRun{Agent: "curator", Role: "curate", Since: "2026-10-01", PID: gone.Process.Pid, Started: "2026-10-03T10:00:00Z", Session: "s", Trigger: "asked"})
	})
	lab.l.look(context.Background(), false)
	if r := lab.state().Curator; r.Ended == "" || r.Outcome != OutcomeWorked || r.Exit != nil || r.Why != "" || r.Since != "2026-10-01" {
		t.Errorf("settled = %+v, want worked, with no exit seen", r)
	}
	if o := lab.state().Orchestrator; o == nil || o.Ended != orchestrator.Ended || o.Role != "" || o.Agent != "orchestrator" {
		t.Errorf("the orchestrator's run = %+v, want it untouched", o)
	}
	lab.logs.mu.Lock()
	logged := lab.logs.buf.String()
	lab.logs.mu.Unlock()
	if !strings.Contains(logged, `msg="curator ended" component=serve project=t pid=`) {
		t.Errorf("the end is not logged:\n%s", logged)
	}
}

// S-0431: a run given no since takes in from the time of the curator's last
// activity, and from the beginning on its first run, when it is given none.
func TestTheCuratorsSinceIsItsLastActivity(t *testing.T) {
	lab := curateLab(t)
	run, err := lab.curate("")
	if err != nil {
		t.Fatal(err)
	}
	if run.Since != "" {
		t.Errorf("a first run's since = %q, want none", run.Since)
	}
	if got := lab.curatorGiven(); !strings.Contains(got, "since: unset\n") || !strings.Contains(lab.entries()[0].Detail, "to curate, everything, its first run, as curator") {
		t.Errorf("a first run was given a since:\n%s\n%+v", got, lab.entries())
	}
	lab.curatorSettled()
	_ = os.Remove(filepath.Join(lab.outDir, "curate.txt"))
	for _, at := range []time.Time{runStart.Add(-time.Hour), runStart.Add(2 * time.Hour)} {
		if _, err := lab.repo.AppendActivity(workitem.ActivityCurator, workitem.ActivityEntry{At: at, Summary: "Took in two entries."}); err != nil {
			t.Fatal(err)
		}
	}
	run, err = lab.curate("")
	if err != nil {
		t.Fatal(err)
	}
	want := runStart.Add(2 * time.Hour).Format(time.RFC3339)
	if run.Since != want {
		t.Errorf("since = %q, want the last activity's %s", run.Since, want)
	}
	if got := lab.curatorGiven(); !strings.Contains(got, "since: "+want+"\n") {
		t.Errorf("the curator was given\n%s\nwithout since %s", got, want)
	}
	lab.curatorSettled()
	// a since given wins over the last activity, an RFC 3339 time as well as a day
	run, err = lab.curate("2026-09-30T08:00:00+02:00")
	if err != nil || run.Since != "2026-09-30T08:00:00+02:00" {
		t.Errorf("run = %+v (%v), want the since given", run, err)
	}
}

// S-0431: a curator run on a project with archived stories and threads that
// ends cleanly worked, and records and logs as its items the digest entries
// whose files it wrote or changed since it started, those it left aside
// unnamed; the entries it wrote pass flai check's digest rules. Its activity
// names the run's last word, what started it, its seconds and cost, and
// charges no item. A run that wrote no entry worked all the same.
func TestACuratorRunThatEndsLogsTheEntriesItWrote(t *testing.T) {
	lab := curateLab(t)
	// a story done and archived, and a thread the operator answered
	done := lab.backlog("Settled", nil)
	it, err := lab.repo.Get(done)
	if err != nil {
		t.Fatal(err)
	}
	it.Status = workitem.Done
	if err := lab.repo.Save(it); err != nil {
		t.Fatal(err)
	}
	items, _ := lab.repo.List(false)
	plan, err := lab.repo.PlanArchive(items, []string{done})
	if err != nil {
		t.Fatal(err)
	}
	if err := lab.repo.Archive(plan); err != nil {
		t.Fatal(err)
	}
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which port?", On: lab.epic.ID, Author: "builder-" + done, Text: "Eight or nine?", Now: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	env := digest.EnvFor(lab.repo)
	write := func(title string, sources ...string) digest.Result {
		t.Helper()
		res, err := digest.New(lab.repo, execx.System{}, digest.NewOptions{Title: title, Kind: "decision", Sources: sources, Topics: []string{"cli"}, Body: "Decided so.", Now: runStart, Env: env})
		if err != nil {
			t.Fatal(err)
		}
		return res
	}
	folder := filepath.Join(lab.root, "design", "digest")
	stage := filepath.Join(lab.outDir, "digest-stage")
	if err := os.MkdirAll(stage, 0o755); err != nil {
		t.Fatal(err)
	}
	hourAgo := time.Now().Add(-time.Hour)
	// two entries from before the run: the first the run merges an answer
	// into, the second it leaves alone
	merged, untouched := write("The port is eight.", done), write("Logs go to serve/agents.", done)
	before, err := os.ReadFile(filepath.Join(lab.root, merged.Path))
	if err != nil {
		t.Fatal(err)
	}
	asked := []string{th.ID}
	if _, err := digest.Edit(lab.repo, merged.ID, digest.EditOptions{AskedAgain: &asked, Env: env}); err != nil {
		t.Fatal(err)
	}
	stageFile := func(rel string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(lab.root, rel))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(stage, filepath.Base(rel)), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stageFile(merged.Path)
	if err := os.WriteFile(filepath.Join(lab.root, merged.Path), before, 0o644); err != nil {
		t.Fatal(err)
	}
	// two the run writes, moved out of the folder until the stub copies them in
	written := []digest.Result{write("The curator writes through flai digest.", done, th.ID), write("Threads answered once are not asked again.", done, th.ID)}
	for _, res := range written {
		stageFile(res.Path)
		if err := os.Remove(filepath.Join(lab.root, res.Path)); err != nil {
			t.Fatal(err)
		}
	}
	for _, rel := range []string{merged.Path, untouched.Path} {
		if err := os.Chtimes(filepath.Join(lab.root, rel), hourAgo, hourAgo); err != nil {
			t.Fatal(err)
		}
	}
	final := "Wrote D-0003 and D-0004, and merged TH into D-0001."
	lab.curatorRuns(final, runStart)
	if !lab.curateHere("2026-10-01") {
		t.Fatalf("not started: %+v", lab.state().Curator)
	}
	waitFor(t, "the curator run ended", func() bool { r := lab.state().Curator; return r != nil && r.Ended != "" })
	run := lab.state().Curator
	if run.Outcome != OutcomeWorked || run.Exit == nil || *run.Exit != 0 || run.Why != "" || strings.Join(run.Entries, " ") != "D-0001 D-0003 D-0004" || run.Since != "2026-10-01" {
		t.Errorf("run = %+v, want worked with exit 0 and the entries D-0001, D-0003, and D-0004", run)
	}
	doc := lab.curatorActivity(1)
	if e := doc.Entries[0]; e.Summary != final || e.Trigger != "asked" || strings.Join(e.Items, " ") != "D-0001 D-0003 D-0004" || e.Cost != 0.5 || e.Seconds != 61 {
		t.Errorf("activity = %+v, want the run's last word, asked, the three entries, its 0.5 USD, and its 61 s", e)
	}
	if data, _ := os.ReadFile(doc.Path); !strings.Contains(string(data), "\n- Summary: "+final+"\n- Trigger: asked\n- Items: D-0001, D-0003, D-0004\n- Seconds: 61\n- Cost: 0.5000 USD") {
		t.Errorf("the entry does not name the entries, the seconds, and the cost:\n%s", data)
	}
	// the entries pass the check flai check makes of the digest
	files, err := os.ReadDir(folder)
	if err != nil || len(files) != 4 {
		t.Fatalf("the digest folder holds %d files (%v), want four", len(files), err)
	}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(folder, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if _, problems := digest.Validate(f.Name(), string(data), digest.EnvFor(lab.repo)); len(problems) != 0 {
			t.Errorf("%s: %v", f.Name(), problems)
		}
	}
	if e, err := digest.Get(lab.repo, "D-0001"); err != nil || strings.Join(e.AskedAgain, " ") != th.ID {
		t.Errorf("the merged entry = %+v (%v), want %s asked again", e, err, th.ID)
	}
	// no item is charged: the archived story's usage is as it was
	if got, err := lab.repo.Get(done); err != nil || got.Usage != nil {
		t.Errorf("%s = %+v (%v), want no usage charged", done, got, err)
	}
	// a run that found nothing to take in worked, naming no entry
	if err := os.RemoveAll(stage); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if err := os.Chtimes(filepath.Join(folder, f.Name()), hourAgo, hourAgo); err != nil {
			t.Fatal(err)
		}
	}
	lab.curatorRuns("Nothing new to take in.", runStart.Add(time.Hour))
	if !lab.curateHere("") {
		t.Fatalf("not started: %+v", lab.state().Curator)
	}
	waitFor(t, "the second run ended", func() bool { r := lab.state().Curator; return r != nil && r.Since != "2026-10-01" && r.Ended != "" })
	if r := lab.state().Curator; r.Outcome != OutcomeWorked || len(r.Entries) != 0 || r.Why != "" {
		t.Errorf("run = %+v, want worked with no entry", r)
	}
	doc = lab.curatorActivity(2)
	if e := doc.Entries[1]; e.Summary != "Nothing new to take in." || len(e.Items) != 0 || e.Cost != 0.5 {
		t.Errorf("activity = %+v, want its last word, no item, and its cost", e)
	}
}

// S-0431: a curator run that exits with a failure failed, with why, and
// still names the entries it changed.
func TestACuratorRunThatFailsIsRecordedAsFailed(t *testing.T) {
	lab := curateLab(t)
	res, err := digest.New(lab.repo, execx.System{}, digest.NewOptions{Title: "Half done.", Kind: "decision", Sources: []string{lab.epic.ID}, Body: "Begun.", Now: runStart})
	if err != nil {
		t.Fatal(err)
	}
	stage := filepath.Join(lab.outDir, "digest-stage")
	if err := os.MkdirAll(stage, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(lab.root, res.Path), filepath.Join(stage, filepath.Base(res.Path))); err != nil {
		t.Fatal(err)
	}
	lab.curatorRuns("Gave up.", runStart)
	if err := os.WriteFile(filepath.Join(lab.outDir, "exit-curate"), []byte("3"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !lab.curateHere("") {
		t.Fatalf("not started: %+v", lab.state().Curator)
	}
	waitFor(t, "the curator run ended", func() bool { r := lab.state().Curator; return r != nil && r.Ended != "" })
	if r := lab.state().Curator; r.Outcome != OutcomeFailed || r.Exit == nil || *r.Exit != 3 || r.Why != "ended (exit 3)" || strings.Join(r.Entries, " ") != res.ID {
		t.Errorf("run = %+v, want failed with exit 3, naming %s", r, res.ID)
	}
	if e := lab.curatorActivity(1).Entries[0]; e.Summary != "Gave up." || strings.Join(e.Items, " ") != res.ID {
		t.Errorf("activity = %+v, want the run's last word and %s", e, res.ID)
	}
}

// I-0212, ADR-0214: a curator run that exits 1 on the harness's usage limit
// is recorded failed on the limit, with its reset time, and logs no
// activity, so the next run's since is still the last activity. A first run
// on a limit with a reset time is not raised to the operator (§7).
func TestACuratorRunOnTheUsageLimitIsRecordedFailedOnIt(t *testing.T) {
	lab := curateLab(t)
	last := runStart.Add(time.Hour)
	if _, err := lab.repo.AppendActivity(workitem.ActivityCurator, workitem.ActivityEntry{At: last, Summary: "Took in two entries."}); err != nil {
		t.Fatal(err)
	}
	lab.curatorLimited()
	if !lab.curateHere("") {
		t.Fatalf("not started: %+v", lab.state().Curator)
	}
	waitFor(t, "the curator run ended", func() bool { r := lab.state().Curator; return r != nil && r.Ended != "" })
	lab.settle() // its activity is logged, or not, once the launcher no longer waits for it
	r := lab.state().Curator
	if r.Outcome != OutcomeFailed || r.Exit == nil || *r.Exit != 1 || r.Why != limitWhyText || r.ResetsAt != limitResetsAt || r.Retry {
		t.Errorf("run = %+v, want failed on the limit, exit 1, resetting at %s", r, limitResetsAt)
	}
	if data, err := os.ReadFile(lab.o.Dir.agents()); err != nil || !strings.Contains(string(data), `"resets_at": "`+limitResetsAt+`"`) {
		t.Errorf("serve/agents.json does not record the reset time (%v):\n%s", err, data)
	}
	if doc, err := lab.repo.Activity(workitem.ActivityCurator); err != nil || len(doc.Entries) != 1 {
		t.Errorf("activity = %+v (%v), want the one entry before the run alone", doc, err)
	}
	if since, err := lastCurated(lab.repo); err != nil || since != last.Format(time.RFC3339) {
		t.Errorf("the next run's since = %q (%v), want the last activity's %s", since, err, last.Format(time.RFC3339))
	}
	logged := lab.logText()
	if !strings.Contains(logged, `msg="curator ended"`) || !strings.Contains(logged, "outcome=failed") || !strings.Contains(logged, "limit=usage_limit_reached status=429 resets_at="+limitResetsAt) {
		t.Errorf("the end does not name the limit and its reset time:\n%s", logged)
	}
	if strings.Contains(logged, "curator activity not logged") || strings.Contains(logged, "run's log not read") {
		t.Errorf("warned:\n%s", logged)
	}
	if ths := lab.allThreads(); len(ths) != 0 || r.LimitThread != "" || len(lab.curateEntries()) != 1 {
		t.Errorf("threads = %+v, limit_thread %q, journal %+v; want none raised", ths, r.LimitThread, lab.entries())
	}
	// S-0534: the end sets the budget state, journalled beside the start
	if got := lab.budgetChanges(); !slices.Equal(got, []string{"set the budget state"}) {
		t.Errorf("budget changes journalled: %q", got)
	}
}

// I-0212, ADR-0214: a curator run whose process is gone while no launcher
// waits for it, and whose log ends on the usage limit, is settled at a look
// failed on the limit, with its reset time, not worked.
func TestACuratorRunGoneOnTheUsageLimitIsSettledFailedOnIt(t *testing.T) {
	lab := curateLab(t)
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	logs := filepath.Join(string(lab.o.Dir), "agents")
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(logs, "t-curator-20261026T160352Z.log")
	if err := os.WriteFile(log, []byte(strings.Join(limitStream, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Agent: "curator", Role: "curate", PID: gone.Process.Pid, Started: "2026-10-26T16:03:52Z", Log: log, Session: "s", Trigger: "accepted S-0498, S-0501"})
	})
	lab.l.look(context.Background(), false)
	if r := lab.state().Curator; r.Ended == "" || r.Outcome != OutcomeFailed || r.Exit != nil || r.Why != limitWhyText || r.ResetsAt != limitResetsAt {
		t.Errorf("settled = %+v, want failed on the limit, resetting at %s, with no exit seen", r, limitResetsAt)
	}
	if doc, err := lab.repo.Activity(workitem.ActivityCurator); err != nil || len(doc.Entries) != 0 {
		t.Errorf("activity = %+v (%v), want none", doc, err)
	}
	if logged := lab.logText(); !strings.Contains(logged, "resets_at="+limitResetsAt) {
		t.Errorf("the end does not name the reset time:\n%s", logged)
	}
}

// S-0431: the curator is refused while the curate action is off, for a since
// in neither form, and when nothing can start it, and a refusal is not
// recorded.
func TestTheCuratorIsRefusedWithWhy(t *testing.T) {
	lab := curateLab(t)
	refusedFor := func(since, want string) {
		t.Helper()
		_, err := lab.curate(since)
		var no *Refused
		if !errors.As(err, &no) || !strings.Contains(no.Why, want) {
			t.Errorf("curate %q: %v, want refused for %q", since, err, want)
		}
	}
	for _, since := range []string{"yesterday", "2026-10-1", "2026-10-01 09:00", "2026-13-01"} {
		refusedFor(since, `the curator takes a since as a YYYY-MM-DD day in UTC or an RFC 3339 time, such as 2026-10-01 or 2026-10-01T09:00:00Z, and "`+since+`" is neither`)
	}
	lab.cfg.Command = nil
	lab.onTheHostsCommand()
	refusedFor("", "the curator's harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses")
	lab.cfg.Curate = false
	_, err := lab.curate("2026-10-01")
	refusalCarries(t, err, "the curate host action is off for this project: turning it on is the operator's, with **Turn on curate** or the curate toggle on the Features page", "settings.action", turnOnParams("curate"), "flai serve enable")
	if st := lab.state(); st.Curator != nil || len(lab.entries()) != 0 {
		t.Errorf("a refusal was recorded: %+v %+v", st.Curator, lab.entries())
	}
}

// S-0431, ADR-0196: a curator run, which names no story, item, or focus, is
// told from the orchestrator's by its role: its start and its end leave the
// orchestrator's record, and the analyzer's, as they were.
func TestACuratorRunLeavesTheOrchestratorsRecordAlone(t *testing.T) {
	lab := curateLab(t)
	orchestrator := &AgentRun{Agent: "orchestrator", Started: "2026-10-03T09:00:00Z", Ended: "2026-10-03T09:30:00Z", Outcome: OutcomeWorked, Session: "o"}
	analyzer := &AgentRun{Agent: "analyzer", Focus: "risk", Started: "2026-10-03T09:10:00Z", Ended: "2026-10-03T09:20:00Z", Outcome: OutcomeWorked}
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(orchestrator)
		s.put(analyzer)
	})
	lab.curatorRuns("Done.", runStart)
	if !lab.curateHere("") {
		t.Fatalf("not started: %+v", lab.state().Curator)
	}
	waitFor(t, "the curator run ended", func() bool { r := lab.state().Curator; return r != nil && r.Ended != "" })
	st := lab.state()
	if o := st.Orchestrator; o == nil || o.Agent != "orchestrator" || o.Started != orchestrator.Started || o.Ended != orchestrator.Ended || o.Role != "" || len(st.PastOrchestrators) != 0 {
		t.Errorf("the orchestrator's run = %+v, past %v, want it untouched", o, st.PastOrchestrators)
	}
	if a := st.Analyzer; a == nil || a.Started != analyzer.Started || len(st.PastAnalyzers) != 0 {
		t.Errorf("the analyzer's run = %+v, want it untouched", a)
	}
	if c := st.Curator; c.Agent != "curator" || c.Role != "curate" || !c.curates() || c.orchestrates() || c.analyzes() {
		t.Errorf("the curator's run = %+v, want it marked as the curator's alone", c)
	}
	if st.Running != nil || len(st.Stories) != 0 || len(st.Plans) != 0 {
		t.Errorf("state = %+v, want the curator's run held apart from the stories' and the plans'", st)
	}
}

// ADR-0196: an agent flai serve starts never inherits the since of a curator
// run that started flai serve, nor any other mark of what a run is for.
func TestAnAgentsEnvironmentCarriesNoRunsMarks(t *testing.T) {
	env := agentEnv([]string{"PATH=/bin", "FLAI_SINCE=2026-10-01", "FLAI_FOCUS=risk", "FLAI_ROLE=curate", "FLAI_ITEM=S-0001", "FLAI_STORY=S-0002"})
	if !slices.Equal(env, []string{"PATH=/bin"}) {
		t.Errorf("agentEnv kept a run's marks: %q", env)
	}
}

// S-0532: a curator run appends one agent event on the curator's role at its
// start, saying what started it, what it takes in, and, for a retry, the
// reset it waited for, and one at its end, ended for a run that worked and
// failed for one on the usage limit, for the limit's words and its exit; a
// start that could not be made is failed, for its error.
func TestACuratorRunAppendsAnAgentEventAtItsStartAndItsEnd(t *testing.T) {
	role := func(lab *agentLab, want ...[2]string) {
		t.Helper()
		lab.agentEventsAre(workitem.ActivityCurator, inbox.RoleType, workitem.ActivityCurator, workitem.ActivityCurator, conventions.RoleCurate, want...)
	}
	asked := [2]string{inbox.AgentStarted, "the operator asked for it, to curate everything, its first run"}
	t.Run("worked is ended", func(t *testing.T) {
		lab := curateLab(t)
		lab.curatorRuns("Took in nothing new.", runStart)
		if !lab.curateHere("") {
			t.Fatalf("not started: %+v", lab.state().Curator)
		}
		role(lab, asked, [2]string{inbox.AgentEnded, "ended with its work done"})
	})
	t.Run("the usage limit is failed, and so is its retry", func(t *testing.T) {
		lab := curateLab(t)
		lab.curatorLimited()
		lab.curatorEnded("")
		// the retry starts once the budget state the run set has passed, as
		// its probe (S-0534)
		at := time.Now().Add(budgetBackoffFirst + time.Minute)
		lab.budgetClock(&at)
		lab.curatorEnded(limitResetsAt)
		limited := [2]string{inbox.AgentFailed, limitWhyText + " (exit 1)"}
		role(lab, asked, limited, [2]string{inbox.AgentStarted, asked[1] + "; started again after the usage limit reset at " + limitResetsAt}, limited)
	})
	t.Run("a start that could not be made is failed", func(t *testing.T) {
		lab := curateLab(t)
		lab.cfg.Command = []string{filepath.Join(lab.outDir, "no-such-program")}
		if lab.curateHere("") {
			t.Fatalf("started: %+v", lab.state().Curator)
		}
		r := lab.state().Curator
		if r == nil || !strings.HasPrefix(r.Why, "could not be started: ") {
			t.Fatalf("not recorded as failed to start: %+v", r)
		}
		role(lab, [2]string{inbox.AgentFailed, r.Why})
	})
}

// S-0534: a curator run whose log ends on the recorded usage-limit refusal
// sets the budget state until the reset the API reported, and is recorded
// with that reset, as the scheduler's retry at the reset reads it (ADR-0214),
// raising nothing; one on a refusal with no reset time sets the state for
// the first backoff, and is raised as before.
func TestACuratorRunOnTheUsageLimitSetsTheBudgetState(t *testing.T) {
	for _, c := range []struct {
		name    string
		reset   bool
		until   time.Duration
		threads int
	}{
		{"reset reported", true, time.Hour, 0},
		{"no reset time", false, budgetBackoffFirst, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			lab := newAgentLab(t)
			at := limitReset.Add(-time.Hour)
			lab.budgetClock(&at)
			one := 1
			run := &AgentRun{Agent: workitem.ActivityCurator, Role: conventions.RoleCurate, Harness: "claude-code", Trigger: TriggerAsked, Started: at.Format(time.RFC3339), Log: limitResult(t, c.reset)}
			lab.l.curateEnded(run, &one)
			lab.heldUntil(at.Add(c.until), c.reset, "5m0s")
			r := lab.state().Curator
			if r.Outcome != OutcomeFailed || !r.UsageLimited || (r.ResetsAt == limitResetsAt) != c.reset {
				t.Errorf("curator run = %+v; want failed on the limit", r)
			}
			if got := limitResetAt(r); c.reset != got.Equal(limitReset) {
				t.Errorf("the scheduler reads the reset as %s", got)
			}
			if ths := lab.allThreads(); len(ths) != c.threads {
				t.Errorf("%d threads raised, want %d", len(ths), c.threads)
			}
		})
	}
}

// S-0534: flai curate is refused while the budget state of the curator's
// provider holds, naming the provider and until, with no run recorded and
// nothing journalled; cleared, it starts.
func TestACurateIsRefusedWhileTheBudgetStateHoldsItsProvider(t *testing.T) {
	lab := curateLab(t)
	until := anHour()
	lab.budgetHeldOn(harness.Command, until)
	if _, err := lab.curate(""); refusal(err) != heldFor(until) {
		t.Errorf("curate: %v; want refused with %q", err, heldFor(until))
	}
	if r := lab.state().Curator; r != nil || len(lab.entries()) != 0 {
		t.Fatalf("a held start recorded %+v, journalled %+v", r, lab.entries())
	}
	lab.budgetCleared()
	if _, err := lab.curate(""); err != nil {
		t.Errorf("once the state cleared: %v", err)
	}
}

// S-0509, ADR-0247: a curator whose agent names the container harness is
// started in a container of its role, mounting the main checkout, and pilot's
// start request names when it takes in from.
func TestACuratorOnTheContainerHarnessIsStartedInAContainerOfItsRole(t *testing.T) {
	lab, _ := roleContainerLab(t)
	const since = "2026-10-01T00:00:00Z"
	lab.l.mu.Lock()
	started, _ := lab.l.curate(context.Background(), lab.cfg, &manifest.Agent{Harness: harness.Container}, since, TriggerAsked, "")
	lab.l.mu.Unlock()
	if !started {
		t.Fatalf("not started: %+v", lab.state().Curator)
	}
	if req := lab.roleContainerStarted(conventions.RoleCurate, lab.state().Curator); req.Since != since {
		t.Errorf("the start request's since is %q, not %s", req.Since, since)
	}
}
