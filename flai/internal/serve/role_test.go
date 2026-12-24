//go:build !windows

package serve

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/conventions"
	"github.com/bytepunx/system-flow/flai/internal/harness"
	"github.com/bytepunx/system-flow/flai/internal/inbox"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// reviewerRole is a role a project defines (ADR-0207): reviewer, in role
// review, behind the review host action, on a story, with a baseline and the
// project's additions.
const reviewerRole = `---
title: Reviewer
updated: 2026-10-28
status: active
name: reviewer
role: review
definition:
  description: Reviews a story against the conventions, for flai serve.
  tools: [Read, Grep, mcp__flai__item_get]
  model: inherit
action: review
trigger:
  - asked
item: [story]
topics: [planning]
works_story: false
charge: none
tools: []
commands: []
files: []
permissions: []
---

You are the reviewer: read the story and say what it lacks.

<!-- system-flow:end-of-baseline -->

## Project additions

Review its touches too.
`

// auditorRole is a role a project defines that runs on no item: auditor, in
// role audit, behind the audit host action.
const auditorRole = `---
title: Auditor
updated: 2026-10-28
status: active
name: auditor
role: audit
definition:
  description: Audits the project, for flai serve.
  tools: [Read, Grep]
  model: inherit
action: audit
trigger:
  - asked
item: none
topics: [planning]
works_story: false
charge: none
tools: []
commands: []
files: []
permissions: []
---

You are the auditor: read the project and say what it lacks.

<!-- system-flow:end-of-baseline -->
`

// roleLab is an agentLab whose project defines reviewer and auditor in
// their role files, with their host actions on, and whose command is a role
// stub: it writes what it was given, its arguments last, to
// role-<FLAI_AGENT>.txt, prints stream-<FLAI_AGENT> as its output when there
// is one, waits while held until released, and exits with the code in
// exit-<FLAI_AGENT> when there is one.
func roleLab(t *testing.T) *agentLab {
	t.Helper()
	lab := newAgentLab(t)
	dir := filepath.Join(lab.root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"reviewer.md": reviewerRole, "auditor.md": auditorRole} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stub := filepath.Join(lab.outDir, "role-agent")
	d := lab.outDir
	script := "#!/bin/sh\n" +
		"{ echo \"dir: $(pwd)\"; echo \"agent: $FLAI_AGENT\"; echo \"role: $FLAI_ROLE\"; echo \"item: ${FLAI_ITEM-unset}\"; echo \"inputs: ${FLAI_INPUTS-unset}\"; echo \"story: ${FLAI_STORY-unset}\"; echo \"merge: ${FLAI_MERGE_STORY-unset}\"; echo \"session: $FLAI_SESSION\"; echo \"by: $FLAI_STARTED_BY\"; echo \"args:\"; printf '%s\\n' \"$@\"; echo \"end of args\"; } > \"" + d + "/role-$FLAI_AGENT.txt\"\n" +
		"[ -f \"" + d + "/stream-$FLAI_AGENT\" ] && cat \"" + d + "/stream-$FLAI_AGENT\"\n" +
		"while [ -f \"" + d + "/hold\" ] && [ ! -f \"" + d + "/release-$FLAI_AGENT\" ]; do sleep 0.05; done\n" +
		"touch \"" + d + "/ended-$$\"\n" +
		"[ -f \"" + d + "/exit-$FLAI_AGENT\" ] && exit \"$(cat \"" + d + "/exit-$FLAI_AGENT\")\"\n" +
		"exit 0\n"
	if err := os.WriteFile(stub, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Command = []string{stub}
	lab.cfg.RoleActions = map[string]bool{"review": true, "audit": true}
	return lab
}

// refusalCarries checks that err is a *Refused whose words name want and
// none of gone, the commands its action took the place of (ADR-0402 § 3),
// and that it carries through Actions one action, of method with params, or
// none when method is empty.
func refusalCarries(t *testing.T, err error, want, method string, params map[string]any, gone ...string) {
	t.Helper()
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, want) {
		t.Errorf("%v, want refused for %q", err, want)
	}
	var c imageActCarrier
	if !errors.As(err, &c) {
		t.Fatalf("%v carries no actions, want %q", err, method)
	}
	acts := c.Actions()
	switch {
	case method == "" && len(acts) != 0:
		t.Errorf("%v carries %+v, want none", err, acts)
	case method != "" && (len(acts) != 1 || acts[0].Method != method || !reflect.DeepEqual(acts[0].Params, params)):
		t.Errorf("%v carries %+v, want one %s with %v", err, acts, method, params)
	}
	for _, g := range gone {
		if strings.Contains(err.Error(), g) {
			t.Errorf("the refusal still names %q: %v", g, err)
		}
	}
}

// turnOnParams are settings.action's params that turn action on.
func turnOnParams(action string) map[string]any {
	return map[string]any{"action": action, "on": true}
}

func (lab *agentLab) runRole(name, item string, inputs ...harness.Input) (*AgentRun, error) {
	return lab.runRoleBy(name, item, TriggerAsked, inputs...)
}

// runRoleBy runs the role name on item through RunRole with trigger.
func (lab *agentLab) runRoleBy(name, item, trigger string, inputs ...harness.Input) (*AgentRun, error) {
	return RunRole(context.Background(), lab.o, Entry{Key: "t", Name: "t", Root: lab.root}, name, item, inputs, trigger)
}

// roleHere has the lab's launcher start the role name on item, as the
// operator asked, and wait for it, as a serving flai would.
func (lab *agentLab) roleHere(name, item string) bool {
	lab.t.Helper()
	return lab.roleHereBy(name, item, TriggerAsked)
}

// roleHereBy has the lab's launcher start the role name on item with
// trigger, and wait for it, as a serving flai would.
func (lab *agentLab) roleHereBy(name, item, trigger string) bool {
	lab.t.Helper()
	repo, err := workitem.Open(lab.root)
	if err != nil {
		lab.t.Fatal(err)
	}
	f, err := definedRole(repo, name)
	if err != nil {
		lab.t.Fatal(err)
	}
	lab.l.mu.Lock()
	defer lab.l.mu.Unlock()
	started, _ := lab.l.role(context.Background(), lab.cfg, f, item, repo.Manifest.RoleAgent(name), nil, trigger)
	return started
}

func (lab *agentLab) roleRun(name, item string) *AgentRun { return lab.state().Roles[name][item] }

// roleGiven is what the role stub was given as agent, once it has written
// it.
func (lab *agentLab) roleGiven(agent string) string {
	lab.t.Helper()
	out := filepath.Join(lab.outDir, "role-"+agent+".txt")
	waitFor(lab.t, "the role stub ran as "+agent, func() bool {
		data, _ := os.ReadFile(out)
		return strings.Contains(string(data), "end of args\n")
	})
	data, _ := os.ReadFile(out)
	return string(data)
}

// roleLog is the name of a defined role's run's log: the project's key, the
// role's name, and the second it started.
var roleLog = regexp.MustCompile(`^t-reviewer-\d{8}T\d{6}Z\.log$`)

// S-0417: a role the project defines is started from its role file, on its
// item, in the project's main checkout, as its verb, under its name and its
// item, with its inputs; it is recorded in serve/agents.json under roles, by
// its name and item, with a log of its own under its name, and journalled
// under its action; a second run on the item is refused while the first
// runs.
func TestADefinedRoleIsStartedFromItsFile(t *testing.T) {
	t.Setenv("FLAI_STORY", "S-0999") // the session that ran flai role run
	lab := roleLab(t)
	lab.hold()
	story := lab.backlog("Reviewed", nil)
	run, err := lab.runRole("reviewer", story, harness.Input{Name: "depth", Value: "thorough"})
	if err != nil {
		t.Fatal(err)
	}
	agent := "reviewer-" + story
	if run.Item != story || run.Story != "" || run.RoleName != "reviewer" || run.Role != "review" || run.Action != "review" || run.Agent != agent ||
		run.PID == 0 || run.Session == "" || run.Harness != "command" || run.Command != "role-agent" || run.Trigger != TriggerAsked {
		t.Errorf("run = %+v", run)
	}
	if !roleLog.MatchString(filepath.Base(run.Log)) {
		t.Errorf("log = %s, want <key>-<name>-<start>.log", run.Log)
	}
	got := lab.roleGiven(agent)
	real, _ := filepath.EvalSymlinks(lab.root)
	for _, want := range []string{"dir: " + real + "\n", "agent: " + agent + "\n", "role: review\n", "item: " + story + "\n",
		`inputs: [{"name":"depth","value":"thorough"}]` + "\n", "story: unset\n", "session: 2", "by: flai-serve\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the role was given\n%s\nwithout %q", got, want)
		}
	}
	data, err := os.ReadFile(lab.o.Dir.agents())
	if err != nil {
		t.Fatal(err)
	}
	var recorded map[string]struct {
		Roles map[string]map[string]struct {
			RoleName string `json:"role_name"`
			Agent    string `json:"agent"`
			Log      string `json:"log"`
		} `json:"roles"`
	}
	if err := json.Unmarshal(data, &recorded); err != nil {
		t.Fatal(err)
	}
	if r := recorded[lab.root].Roles["reviewer"][story]; r.RoleName != "reviewer" || r.Agent != agent || r.Log != run.Log {
		t.Errorf("serve/agents.json does not record the run under roles, by name and item:\n%s", data)
	}
	if st := lab.state(); st.Stories[story] != nil || st.Running != nil || len(st.Plans) != 0 || st.Orchestrator != nil || st.Curator != nil {
		t.Errorf("state = %+v, want the run under roles alone", st)
	}
	j := lab.entries()
	if len(j) != 1 || j[0].Action != "review" || j[0].Method != MethodRole || j[0].Outcome != "done" ||
		!strings.Contains(j[0].Detail, "started role-agent (command) to run the role reviewer on "+story+" as "+agent+" (pid ") {
		t.Errorf("journal: %+v", j)
	}
	_, err = lab.runRole("reviewer", story)
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, "the role reviewer is already running on "+story) || !strings.Contains(no.Why, "started "+run.Started) {
		t.Errorf("a second run: %v", err)
	}
	// another item's run starts beside it, with a log of its own
	other := lab.backlog("Also reviewed", nil)
	second, err := lab.runRole("reviewer", other)
	if err != nil {
		t.Fatalf("another item: %v", err)
	}
	if second.Log == run.Log || !strings.Contains(lab.roleGiven("reviewer-"+other), "item: "+other+"\n") {
		t.Errorf("second run = %+v, want a log of its own", second)
	}
	lab.release(agent)
	lab.release("reviewer-" + other)
}

// S-0417: a role that runs on no item is started under its name alone, with
// no FLAI_ITEM, and recorded under its name and the empty item; a second run
// is refused while it runs.
func TestADefinedRoleOnNoItemRunsUnderItsName(t *testing.T) {
	lab := roleLab(t)
	lab.hold()
	run, err := lab.runRole("auditor", "")
	if err != nil {
		t.Fatal(err)
	}
	if run.Item != "" || run.Agent != "auditor" || run.RoleName != "auditor" || run.Role != "audit" {
		t.Errorf("run = %+v", run)
	}
	got := lab.roleGiven("auditor")
	for _, want := range []string{"agent: auditor\n", "role: audit\n", "item: unset\n", "inputs: unset\n"} {
		if !strings.Contains(got, want) {
			t.Errorf("the role was given\n%s\nwithout %q", got, want)
		}
	}
	if r := lab.roleRun("auditor", ""); !r.same(run) {
		t.Errorf("recorded = %+v, want the run under auditor and no item", r)
	}
	if j := lab.entries(); len(j) != 1 || j[0].Action != "audit" || !strings.Contains(j[0].Detail, "to run the role auditor on no item as auditor (pid ") {
		t.Errorf("journal: %+v", j)
	}
	_, err = lab.runRole("auditor", "")
	var no *Refused
	if !errors.As(err, &no) || !strings.Contains(no.Why, "the role auditor is already running on no item") {
		t.Errorf("a second run: %v", err)
	}
	lab.release("auditor")
}

// S-0417, ADR-0207 §4: on claude-code, the run's prompt is its role file's
// body with its item and inputs, and its session runs as the definition flai
// generates from the file; its agent is roles.<name>.agent over the
// project's.
func TestADefinedRolesPromptIsItsFilesBody(t *testing.T) {
	lab := roleLab(t)
	m, _ := os.ReadFile(filepath.Join(lab.root, manifest.File))
	if err := os.WriteFile(filepath.Join(lab.root, manifest.File), append(m, "agent:\n  model: opus\nroles:\n  reviewer:\n    agent:\n      harness: claude-code\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	lab.cfg.Command = nil
	lab.cfg.Flai = "/usr/local/bin/flai"
	lab.cfg.Harnesses = map[string]harness.Host{harness.ClaudeCode: {Program: filepath.Join(lab.outDir, "role-agent")}}
	story := lab.backlog("Reviewed", nil)
	run, err := lab.runRole("reviewer", story, harness.Input{Name: "depth", Value: "thorough"})
	if err != nil {
		t.Fatal(err)
	}
	if run.Harness != harness.ClaudeCode || run.Model != "opus" {
		t.Errorf("run = %+v, want claude-code with the project's model", run)
	}
	got := lab.roleGiven("reviewer-" + story)
	for _, want := range []string{
		"You are reviewer-" + story + ", the reviewer role this project defines in design/workflows/roles/reviewer.md",
		"You are the reviewer: read the story and say what it lacks.",
		"Review its touches too.",
		"This run is on " + story,
		"- depth: thorough",
		"--agent\nreviewer\n",
		"role: review\n", "item: " + story + "\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the role was given\n%s\nwithout %q", got, want)
		}
	}
	if strings.Contains(got, "end-of-baseline") {
		t.Errorf("the prompt holds the marker:\n%s", got)
	}
}

// S-0418: a role started by an event or a schedule records that trigger,
// as given, on its run in serve/agents.json and on its activity entry's
// Trigger line, and startRole refuses what RunRole's checks refuse.
func TestADefinedRoleRunRecordsTheTriggerThatStartedIt(t *testing.T) {
	lab := roleLab(t)
	story := lab.backlog("Reviewed", nil)
	agent := "reviewer-" + story
	stream := strings.Join([]string{streamCall("s", "m1", runStart, 999), streamFinal("Reviewed "+story+".", 2000, 0.5)}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-"+agent), []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	trigger := "moved " + story + "; thread TH-0001"
	e := Entry{Key: "t", Name: "t", Root: lab.root}
	lab.l.mu.Lock()
	started, held, err := startRole(context.Background(), lab.o, e, lab.l, "reviewer", story, trigger)
	lab.l.mu.Unlock()
	if err != nil || held != nil || !started {
		t.Fatalf("startRole = %t, %v, %v; want started", started, held, err)
	}
	waitFor(t, "the role's run ended", func() bool { r := lab.roleRun("reviewer", story); return r != nil && r.Ended != "" })
	if run := lab.roleRun("reviewer", story); run.Trigger != trigger {
		t.Errorf("run's trigger = %q, want %q", run.Trigger, trigger)
	}
	waitFor(t, "its activity logged", func() bool {
		doc, err := lab.repo.Activity("reviewer")
		return err == nil && len(doc.Entries) == 1
	})
	if doc, _ := lab.repo.Activity("reviewer"); doc.Entries[0].Trigger != trigger {
		t.Errorf("activity's trigger = %q, want %q", doc.Entries[0].Trigger, trigger)
	}
	lab.cfg.RoleActions = map[string]bool{"audit": true}
	lab.l.mu.Lock()
	started, _, err = startRole(context.Background(), lab.o, e, lab.l, "reviewer", story, "schedule daily")
	lab.l.mu.Unlock()
	var no *Refused
	if started || !errors.As(err, &no) || !strings.Contains(no.Why, "review host action") {
		t.Errorf("startRole with review off = %t, %v; want refused naming the action", started, err)
	}
}

// S-0417: a defined role's run that ends is recorded with its exit and how
// it went, journalled under its action, and its activity logged in its own
// activity document, naming its item and what started it, charging nothing.
func TestADefinedRoleRunThatEndsIsRecordedAndItsActivityLogged(t *testing.T) {
	lab := roleLab(t)
	story := lab.backlog("Reviewed", nil)
	agent := "reviewer-" + story
	stream := strings.Join([]string{streamCall("s", "m1", runStart, 999), streamCall("s", "m2", runStart.Add(time.Minute), 999), streamFinal("Reviewed "+story+": two criteria lack a test.", 2000, 0.5)}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-"+agent), []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	if !lab.roleHere("reviewer", story) {
		t.Fatalf("not started: %+v", lab.roleRun("reviewer", story))
	}
	waitFor(t, "the role's run ended", func() bool { r := lab.roleRun("reviewer", story); return r != nil && r.Ended != "" })
	run := lab.roleRun("reviewer", story)
	if run.Outcome != OutcomeWorked || run.Exit == nil || *run.Exit != 0 || run.RoleName != "reviewer" || run.Action != "review" {
		t.Errorf("run = %+v, want worked with exit 0", run)
	}
	waitFor(t, "its activity logged", func() bool {
		doc, err := lab.repo.Activity("reviewer")
		return err == nil && len(doc.Entries) == 1
	})
	doc, _ := lab.repo.Activity("reviewer")
	if e := doc.Entries[0]; e.Summary != "Reviewed "+story+": two criteria lack a test." || e.Trigger != "asked" || strings.Join(e.Items, ",") != story || e.Cost != 0.5 || e.Seconds != 61 {
		t.Errorf("activity = %+v, want the run's summary, asked, its story, its 0.5 USD, and its 61 s", e)
	}
	if rel, _ := filepath.Rel(lab.root, doc.Path); rel != filepath.Join("wip", "agents", "reviewer.md") {
		t.Errorf("activity document = %s, want wip/agents/reviewer.md", doc.Path)
	}
	if it, err := lab.repo.Get(story); err != nil || it.Usage != nil {
		t.Errorf("story's usage = %+v (%v), want nothing charged", it.Usage, err)
	}
	waitFor(t, "its end journalled", func() bool { return len(lab.entries()) == 2 })
	if e := lab.entries()[1]; e.Action != "review" || e.Method != MethodRole || e.Outcome != "done" || !strings.Contains(e.Detail, "the role reviewer on "+story+", as "+agent+" (pid ") || !strings.HasSuffix(e.Detail, "ended, worked") {
		t.Errorf("end entry = %+v", e)
	}
	// its start and its end are agent events on its story, in its verb, as a
	// planner run's are (S-0532)
	var tos []string
	for _, e := range agentEvents(lab.repo) {
		if e.ID != story || e.By != agent || e.Fields[inbox.FieldRole] != "review" {
			t.Errorf("agent event = %+v, want on %s by %s in role review", e, story, agent)
		}
		tos = append(tos, e.To)
	}
	if strings.Join(tos, ",") != inbox.AgentStarted+","+inbox.AgentEnded {
		t.Errorf("agent events = %v, want started, ended", tos)
	}
}

// S-0422: RunRole records the trigger it is given, the one a formula
// instance's agent's run takes, on the run in serve/agents.json and in its
// start's journal entry.
func TestRunRoleRecordsTheTriggerItIsGiven(t *testing.T) {
	lab := roleLab(t)
	lab.hold()
	story := lab.backlog("Instance", nil)
	trigger := FormulaTrigger("release-check", story)
	if trigger != "formula release-check "+story {
		t.Fatalf("FormulaTrigger = %q", trigger)
	}
	run, err := lab.runRoleBy("reviewer", story, trigger, harness.Input{Name: "prompt", Value: "Report the risk."})
	if err != nil {
		t.Fatal(err)
	}
	if run.Trigger != trigger || lab.roleRun("reviewer", story).Trigger != trigger {
		t.Errorf("run = %+v, recorded %+v; want the trigger %q", run, lab.roleRun("reviewer", story), trigger)
	}
	if !strings.Contains(lab.roleGiven("reviewer-"+story), `inputs: [{"name":"prompt","value":"Report the risk."}]`) {
		t.Errorf("the step's prompt is not the run's input: %s", lab.roleGiven("reviewer-"+story))
	}
	if j := lab.entries(); len(j) != 1 || !strings.Contains(j[0].Detail, "started by "+trigger) {
		t.Errorf("journal: %+v", j)
	}
	lab.release("reviewer-" + story)
}

// S-0422: the end of a role's run that a formula instance's agent started
// on its instance is an agent event on the instance, by the role's run, which
// the instance's agent is told of when its inbox catches up, as its
// wait_for_events does: failed when the run failed, and ended otherwise, its
// why saying whether it worked or asked; the activity the run logs names its
// trigger.
func TestAFormulaRoleStepsEndIsToldToTheInstancesAgent(t *testing.T) {
	lab := roleLab(t)
	worked, asks, fails := lab.backlog("Worked", nil), lab.backlog("Asks", nil), lab.backlog("Fails", nil)
	stream := strings.Join([]string{streamCall("s", "m1", runStart, 999), streamFinal("Reviewed "+worked+".", 2000, 0.5)}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(lab.outDir, "stream-reviewer-"+worked), []byte(stream), 0o644); err != nil {
		t.Fatal(err)
	}
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which risk counts?", On: asks, Author: "reviewer-" + asks, Text: "The scope is unclear.", Now: lab.now})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.outDir, "exit-reviewer-"+fails), []byte("3"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{worked, asks, fails} {
		if !lab.roleHereBy("reviewer", id, FormulaTrigger("release-check", id)) {
			t.Fatalf("%s not started: %+v", id, lab.roleRun("reviewer", id))
		}
		waitFor(t, id+"'s run ended", func() bool { r := lab.roleRun("reviewer", id); return r != nil && r.Ended != "" })
	}
	items, err := lab.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ story, to, why string }{
		{worked, inbox.AgentEnded, "ended with its work done"},
		{asks, inbox.AgentEnded, "waiting for an answer to " + th.ID + ": Which risk counts?"},
		{fails, inbox.AgentFailed, "ended (exit 3) running the role reviewer on " + fails},
	} {
		// the run is recorded as ended before its agent event is appended
		// (roleEnded), so the end is waited for, I-0314; each look advances
		// the reader's cursor, so what every look reports is kept
		var ends []inbox.Event
		waitFor(t, "agent-"+c.story+" told of its run's end", func() bool {
			events, _, err := inbox.CatchUp(lab.repo, inbox.Reader{Agent: "agent-" + c.story}, c.story, false, time.Now(), items)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range events {
				if e.Kind == inbox.Agent && e.ID == c.story && e.To != inbox.AgentStarted {
					ends = append(ends, e)
				}
			}
			return len(ends) > 0
		})
		if len(ends) != 1 || ends[0].By != "reviewer-"+c.story || ends[0].To != c.to || !strings.HasPrefix(ends[0].Fields[inbox.FieldWhy], c.why) {
			t.Errorf("agent-%s is told of %+v, want one end of reviewer-%s, %s: %s", c.story, ends, c.story, c.to, c.why)
		}
	}
	waitFor(t, "the worked run's activity logged", func() bool {
		doc, err := lab.repo.Activity("reviewer")
		return err == nil && len(doc.Entries) == 1
	})
	if doc, _ := lab.repo.Activity("reviewer"); doc.Entries[0].Trigger != FormulaTrigger("release-check", worked) || strings.Join(doc.Entries[0].Items, ",") != worked {
		t.Errorf("activity = %+v, want the trigger formula release-check %s and its item", doc.Entries[0], worked)
	}
}

// S-0417: a defined role's run that ended with its question on its item open
// is asked; one that exited with a failure, failed, and journalled so.
func TestADefinedRoleRunIsJudgedByItsQuestionAndItsExit(t *testing.T) {
	lab := roleLab(t)
	asks, fails := lab.backlog("Asks", nil), lab.backlog("Fails", nil)
	th, err := threads.New(lab.repo, threads.NewOptions{Title: "Which criteria count?", On: asks, Author: "reviewer-" + asks, Text: "The scope is unclear.", Now: lab.now})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lab.outDir, "exit-reviewer-"+fails), []byte("3"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{asks, fails} {
		if !lab.roleHere("reviewer", id) {
			t.Fatalf("%s not started: %+v", id, lab.roleRun("reviewer", id))
		}
		waitFor(t, id+"'s run ended", func() bool { r := lab.roleRun("reviewer", id); return r != nil && r.Ended != "" })
	}
	if r := lab.roleRun("reviewer", asks); r.Outcome != OutcomeAsked || r.Thread != th.ID || !strings.Contains(r.Why, "waiting for an answer to "+th.ID) {
		t.Errorf("asked = %+v", r)
	}
	if r := lab.roleRun("reviewer", fails); r.Outcome != OutcomeFailed || r.Exit == nil || *r.Exit != 3 || r.Why != "ended (exit 3) running the role reviewer on "+fails {
		t.Errorf("failed = %+v", r)
	}
	waitFor(t, "both ends journalled", func() bool { return len(lab.entries()) == 4 })
	var failed bool
	for _, e := range lab.entries() {
		if e.Outcome == "failed" && e.Action == "review" && strings.HasSuffix(e.Detail, "ended, failed: ended (exit 3) running the role reviewer on "+fails) {
			failed = true
		}
	}
	if !failed {
		t.Errorf("no failed end journalled: %+v", lab.entries())
	}
}

// S-0417: a defined role's run whose process is gone while no launcher waits
// for it, as one flai role run started is, is settled at the next look.
func TestADefinedRoleRunGoneIsSettledAtALook(t *testing.T) {
	lab := roleLab(t)
	gone := exec.Command("true")
	if err := gone.Run(); err != nil {
		t.Fatal(err)
	}
	lab.o.Dir.updateAgent(lab.root, func(s *AgentState) {
		s.put(&AgentRun{Agent: "auditor", Role: "audit", RoleName: "auditor", Action: "audit", PID: gone.Process.Pid, Started: "2026-10-03T10:00:00Z", Session: "s", Trigger: TriggerAsked})
	})
	lab.l.look(context.Background(), false)
	if r := lab.roleRun("auditor", ""); r == nil || r.Ended == "" || r.Outcome != OutcomeWorked || r.Exit != nil {
		t.Errorf("settled = %+v, want worked with no exit seen", r)
	}
	if st := lab.state(); st.Orchestrator != nil || st.Curator != nil {
		t.Errorf("state = %+v, want the run under roles alone", st)
	}
	if !strings.Contains(lab.logText(), `msg="role ended" component=serve project=t role=auditor item="" pid=`) {
		t.Errorf("the end is not logged:\n%s", lab.logText())
	}
	if j := lab.entries(); len(j) != 1 || j[0].Action != "audit" || !strings.HasSuffix(j[0].Detail, "ended, worked") {
		t.Errorf("journal: %+v", j)
	}
}

// S-0417: a defined role is refused for a built-in role's name, a name no
// file gives, and a file that does not load; while its host action is off;
// for an item when its file takes none, for none when it takes some, and for
// an item of a kind it does not take, archived, done, or cancelled; and when
// nothing can start it. A refusal records and journals nothing.
func TestADefinedRoleIsRefusedWithWhy(t *testing.T) {
	lab := roleLab(t)
	if err := os.WriteFile(filepath.Join(lab.root, "design", "workflows", "roles", "broken.md"), []byte("---\nname: [broken\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	status := func(id, to string) {
		t.Helper()
		it, err := lab.repo.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		data, _ := os.ReadFile(it.Path)
		if err := os.WriteFile(it.Path, []byte(strings.Replace(string(data), "status: backlog", "status: "+to, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	done, cancelled, archived := lab.backlog("Done", nil), lab.backlog("Dropped", nil), lab.backlog("Archived", nil)
	status(done, workitem.Done)
	status(cancelled, workitem.Cancelled)
	it, err := lab.repo.Get(archived)
	if err != nil {
		t.Fatal(err)
	}
	into := lab.repo.ItemDir(workitem.Story, true)
	if err := os.MkdirAll(into, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(it.Path, filepath.Join(into, filepath.Base(it.Path))); err != nil {
		t.Fatal(err)
	}
	open := lab.backlog("Open", nil)
	refusedFor := func(name, item, want string) {
		t.Helper()
		_, err := lab.runRole(name, item)
		var no *Refused
		if !errors.As(err, &no) || !strings.Contains(no.Why, want) {
			t.Errorf("run %s %s: %v, want refused for %q", name, item, err, want)
		}
	}
	refusal := func(name, item string) error {
		_, err := lab.runRole(name, item)
		return err
	}
	// S-1034: a built-in role's refusal names the operator's step and no
	// command, and carries the step where it has a button; the planner's
	// item is not known where the refusal is made, so it carries none
	refusalCarries(t, refusal("planner", open), "planner is a built-in role, which the operator starts with **Plan** on the epic's or the story's page, not as a role the project defines", "", nil, "flai plan")
	refusalCarries(t, refusal("curator", ""), "curator is a built-in role, which the operator starts with **Curate now**", "curate.run", map[string]any{}, "flai curate")
	refusalCarries(t, refusal("orchestrator", ""), "orchestrator is a built-in role, which the operator starts with the orchestrate host action on, and **Start the orchestrator** while it is held", "orchestrate.start", map[string]any{}, "flai serve enable")
	refusalCarries(t, refusal("analyzer", ""), "analyzer is a built-in role, which the operator starts with **Analyze now**", "analyze.run", map[string]any{}, "flai analyze")
	refusalCarries(t, refusal("merger", ""), "merger is a built-in role, which the operator starts with **Start the template upgrade**", "upgrade.start", map[string]any{}, "flai upgrade start")
	refusedFor("nobody", open, "the project defines no role nobody; the roles it defines are auditor, reviewer")
	refusedFor("broken", "", "the role file design/workflows/roles/broken.md does not load")
	refusedFor("reviewer", "", "the role reviewer runs on an item, a story, as its file design/workflows/roles/reviewer.md says; give it one")
	refusedFor("reviewer", lab.epic.ID, `the role reviewer runs on a story, as its file design/workflows/roles/reviewer.md says, and "`+lab.epic.ID+`" is none`)
	refusedFor("auditor", open, "the role auditor takes no item, as its file design/workflows/roles/auditor.md says, and was given "+open+"; run it on none")
	refusedFor("reviewer", done, done+" is done; the role reviewer runs on an item still open")
	refusedFor("reviewer", cancelled, cancelled+" is cancelled")
	refusedFor("reviewer", archived, archived+" is archived; the role reviewer runs on an item still on the board")
	if _, err := lab.runRole("reviewer", "S-0999"); err == nil || !strings.Contains(err.Error(), "S-0999 not found") {
		t.Errorf("an item that does not exist: %v", err)
	}
	lab.cfg.Command = nil
	lab.onTheHostsCommand()
	refusedFor("reviewer", open, "the role reviewer's harness is the host's command, and none is set for this project: set it on the dashboard's Harnesses page, /settings/harnesses")
	lab.cfg.RoleActions = map[string]bool{"audit": true}
	refusalCarries(t, refusal("reviewer", open), "the review host action, which the role reviewer's file design/workflows/roles/reviewer.md names, is off for this project: turning it on is the operator's, with **Turn on review** or the review toggle on the Features page", "settings.action", turnOnParams("review"), "flai serve enable")
	if st := lab.state(); len(st.Roles) != 0 || len(lab.entries()) != 0 {
		t.Errorf("a refusal was recorded: %+v %+v", st.Roles, lab.entries())
	}
}

// S-0417: the agent notification of a defined role's run names its verb, its
// name, and its item when it ran on one; the others' say what they did.
func TestTheAgentNotificationNamesADefinedRole(t *testing.T) {
	for _, c := range []struct {
		run  AgentRun
		want map[string]string
	}{
		{AgentRun{Item: "S-0001", Role: "review", RoleName: "reviewer"}, map[string]string{"project": "t", "role": "review", "name": "reviewer", "item": "S-0001"}},
		{AgentRun{Role: "audit", RoleName: "auditor"}, map[string]string{"project": "t", "role": "audit", "name": "auditor"}},
		{AgentRun{Role: "curate", RoleName: "keeper"}, map[string]string{"project": "t", "role": "curate", "name": "keeper"}},
		{AgentRun{Item: "E-0001"}, map[string]string{"project": "t", "item": "E-0001"}},
		{AgentRun{}, map[string]string{"project": "t", "role": "orchestrate"}},
		{AgentRun{Focus: "risk"}, map[string]string{"project": "t", "role": "analyze"}},
		{AgentRun{Role: "curate"}, map[string]string{"project": "t", "role": "curate"}},
		// I-0472: an assistant turn names its role, or the dashboard drops it
		{AgentRun{Agent: "assistant-c1", Role: "assist", Conversation: "c1"}, map[string]string{"project": "t", "role": "assist"}},
		{AgentRun{Story: "S-0002"}, map[string]string{"project": "t", "story": "S-0002"}},
	} {
		got := agentAbout("t", &c.run)
		if len(got) != len(c.want) {
			t.Errorf("about %+v = %v, want %v", c.run, got, c.want)
			continue
		}
		for k, v := range c.want {
			if got[k] != v {
				t.Errorf("about %+v = %v, want %v", c.run, got, c.want)
				break
			}
		}
	}
}

// S-0417: agents.json without roles still reads, and a defined role's run is
// kept under roles, apart from the planner's, the curator's, and the
// orchestrator's, whatever its verb and item.
func TestAgentStatesKeepDefinedRolesApart(t *testing.T) {
	d := Dir(t.TempDir())
	d.updateAgent("/p", func(s *AgentState) {
		s.put(&AgentRun{Item: "S-0001", Agent: "reviewer-S-0001", Role: "review", RoleName: "reviewer", Started: "2026-10-03T00:00:00Z"})
		s.put(&AgentRun{Agent: "keeper", Role: "curate", RoleName: "keeper", Started: "2026-10-03T00:00:00Z"})
	})
	st := d.AgentStates()["/p"]
	if st.Roles["reviewer"]["S-0001"] == nil || st.Roles["keeper"][""] == nil || st.Plans != nil || st.Curator != nil || st.Orchestrator != nil {
		t.Errorf("state = %+v, want both runs under roles alone", st)
	}
	run := st.Roles["reviewer"]["S-0001"]
	if !st.of(run).same(run) {
		t.Errorf("of = %+v, want the run", st.of(run))
	}
}

// S-0534: a defined role's run is refused while the budget state of its
// agent's provider holds, naming the provider and until, with no run
// recorded and nothing journalled; cleared, it starts.
func TestADefinedRoleIsRefusedWhileTheBudgetStateHoldsItsProvider(t *testing.T) {
	lab := roleLab(t)
	until := anHour()
	lab.budgetHeldOn(harness.Command, until)
	if _, err := lab.runRole("auditor", ""); refusal(err) != heldFor(until) {
		t.Errorf("role run: %v; want refused with %q", err, heldFor(until))
	}
	if r := lab.roleRun("auditor", ""); r != nil || len(lab.entries()) != 0 {
		t.Fatalf("a held start recorded %+v, journalled %+v", r, lab.entries())
	}
	lab.budgetCleared()
	if _, err := lab.runRole("auditor", ""); err != nil {
		t.Errorf("once the state cleared: %v", err)
	}
}

// S-0534: a defined role's run whose log ends on the recorded usage-limit
// refusal is failed on the limit, marked so, and sets the budget state until
// the reset the API reported, once however often its end is settled; the
// probe's clean end clears it.
func TestADefinedRoleRunOnTheUsageLimitSetsTheBudgetState(t *testing.T) {
	lab := roleLab(t)
	at := limitReset.Add(-time.Hour)
	lab.budgetClock(&at)
	one := 1
	run := &AgentRun{Agent: harness.RoleAgent("auditor", ""), Role: "audit", RoleName: "auditor", Action: "audit", Harness: harness.ClaudeCode, Trigger: TriggerAsked,
		Started: at.Format(time.RFC3339), Log: limitResult(t, true)}
	again := *run
	lab.l.roleEnded(run, &one)
	lab.l.roleEnded(&again, &one) // seen again, as at a look
	lab.heldUntil(limitReset, true, "5m0s")
	if r := lab.roleRun("auditor", ""); r.Outcome != OutcomeFailed || !r.UsageLimited || r.ResetsAt != limitResetsAt || r.Why != limitWhyText {
		t.Errorf("role run = %+v; want failed on the limit", r)
	}

	at = limitReset
	probe := &AgentRun{Agent: run.Agent, Role: "audit", RoleName: "auditor", Action: "audit", Harness: harness.ClaudeCode, Trigger: TriggerAsked,
		Started: at.Format(time.RFC3339), Log: cleanResult(t)}
	lab.probing(probe)
	lab.l.roleEnded(probe, nil)
	if b, held := lab.budget(); held || b.Provider != "" {
		t.Errorf("budget state %+v, held %v; want cleared by the probe's clean end", b, held)
	}
	if got := lab.budgetChanges(); !slices.Equal(got, []string{"set the budget state", "started a probe of the budget state", "cleared the budget state"}) {
		t.Errorf("budget changes journalled: %q", got)
	}
}

// S-0419: every start of a built-in role is given the role file it runs
// from: the project's, whose text below the marker then reaches the
// planner's definition prompt, else the baseline flai carries; a story's
// agent and a role the project defines are given none.
func TestABuiltinRolesStartIsGivenItsRoleFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, manifest.File), []byte("version: 1\nname: t\nkey: t\nlayout:\n  design: plans\n  docs: docs\n  wip: wip\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	l := &launcher{entry: Entry{Key: "t", Name: "t", Root: root}}
	given := func(req harness.Request) *roles.Role {
		t.Helper()
		if err := l.builtinFile(&req); err != nil {
			t.Fatal(err)
		}
		return req.Builtin
	}

	// no role files: each built-in role runs from the baseline
	for _, role := range []string{conventions.RolePlan, conventions.RoleOrchestrate, conventions.RoleAnalyze, conventions.RoleCurate} {
		b, _ := roles.BaselineFor("plans", role)
		if f := given(harness.Request{Role: role}); f == nil || f.Path != b.Path || f.Body != b.Body {
			t.Errorf("%s: given %+v, want the baseline at %s", role, f, b.Path)
		}
	}

	// the project's planner.md, with an addition below the marker
	b, _ := roles.BaselineFor("plans", conventions.RolePlan)
	data, err := os.ReadFile(filepath.Join("../roles/baseline", b.Name+".md"))
	if err != nil {
		t.Fatal(err)
	}
	const addition = "- Name a reviewer for each task you draft."
	dir := filepath.Join(root, "plans", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "planner.md"), []byte(strings.TrimRight(string(data), "\n")+"\n\n"+addition+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := given(harness.Request{Role: conventions.RolePlan, Item: "E-0001"})
	if f == nil || !strings.Contains(f.Additions, addition) {
		t.Fatalf("the planner is not given the project's file with its addition: %+v", f)
	}
	defs := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(defs, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(defs, "planner.md"), []byte("---\nname: planner\ndescription: Plans one item.\ntools: Read\nmodel: inherit\n---\n\nYou are the planner.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// and the planner's claude-code definition takes it as its prompt
	agent := &manifest.Agent{Harness: harness.ClaudeCode}
	name, adapter, err := harness.For(agent, false)
	if err != nil {
		t.Fatal(err)
	}
	st, _, err := l.startOf(AgentConfig{}, &AgentRun{}, adapter, name, harness.Request{Role: conventions.RolePlan, Item: "E-0001", Root: root, Project: "t", Agent: agent, Name: "planner-E-0001"})
	if err != nil {
		t.Fatal(err)
	}
	i := slices.Index(st.Argv, "--agents")
	var agents map[string]map[string]any
	if i < 0 || i+1 >= len(st.Argv) || json.Unmarshal([]byte(st.Argv[i+1]), &agents) != nil {
		t.Fatalf("no --agents in %v", st.Argv)
	}
	if p, _ := agents["planner"]["prompt"].(string); !strings.Contains(p, addition) || strings.Contains(p, roles.Marker) {
		t.Errorf("the planner's prompt does not carry the project's addition:\n%s", p)
	}

	// a story's agent and a defined role carry no built-in file
	if f := given(harness.Request{Story: "S-0001"}); f != nil {
		t.Errorf("a story's agent is given %+v", f)
	}
	if f := given(harness.Request{Role: "review", RoleFile: &roles.Role{Name: "reviewer"}}); f != nil {
		t.Errorf("a defined role is given %+v", f)
	}
}

// S-0944, ADR-0372 § 4: roles.<name>.agent.enabled false refuses every run
// of the role its file defines with the reason, and records no run.
func TestARoleTurnedOffStartsNothing(t *testing.T) {
	lab := roleLab(t)
	path := filepath.Join(lab.root, manifest.File)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(data, "roles:\n  auditor:\n    agent:\n      enabled: false\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err = lab.runRole("auditor", "")
	var no *Refused
	if !errors.As(err, &no) || no.Why != "the role auditor's agent is turned off: roles.auditor.agent.enabled is false in system-flow.yaml" {
		t.Errorf("run: %v, want refused as turned off", err)
	}
	if r := lab.roleRun("auditor", ""); r != nil {
		t.Errorf("a run was recorded: %+v", r)
	}
}
