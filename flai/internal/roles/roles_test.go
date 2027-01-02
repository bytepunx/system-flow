package roles

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/workflow"
)

// orchestratorTrigger is the orchestrator's trigger, ADR-0209 §1's list as
// ADR-0211 and ADR-0329 refine it, on one line.
const orchestratorTrigger = "trigger: [asked, {event: thread, when: awaits-orchestrator}, {event: moved, when: {to: review}}, {event: verified, when: passed-in-review}, {event: moved, when: {to: backlog}}, {event: edited, when: draft-changed}, {event: planned}, {event: release-due}, {event: ready-empty}, {event: reordered}, {schedule: orchestration.schedule}]"

// orchestratorTriggers are the entries of the orchestrator's trigger, the
// first on line first and each next one step lines further.
func orchestratorTriggers(first, step int) []Trigger {
	out := []Trigger{
		{Kind: TriggerAsked},
		{Kind: TriggerEvent, Event: "thread", When: "awaits-orchestrator"},
		{Kind: TriggerEvent, Event: "moved", When: CondTo, To: "review"},
		{Kind: TriggerEvent, Event: "verified", When: "passed-in-review"},
		{Kind: TriggerEvent, Event: "moved", When: CondTo, To: "backlog"},
		{Kind: TriggerEvent, Event: "edited", When: "draft-changed"},
		{Kind: TriggerEvent, Event: "planned"},
		{Kind: TriggerEvent, Event: "release-due"},
		{Kind: TriggerEvent, Event: "ready-empty"},
		{Kind: TriggerEvent, Event: "reordered"},
		{Kind: TriggerSchedule, Schedule: "orchestration.schedule"},
	}
	for i := range out {
		out[i].Line = first + i*step
	}
	return out
}

const orchestratorFile = `---
title: Orchestrator
updated: 2026-10-28
status: active
name: orchestrator
role: orchestrate
definition:
  description: Keeps the work of this project moving.
  tools: [Read, Grep, Bash, mcp__flai__prime, mcp__flai__inbox, mcp__flai__item_edit, mcp__flai__item_move, mcp__flai__thread_reply, mcp__flai__thread_resolve, mcp__flai__plan, mcp__flai__release_publish, mcp__flai__queue_add]
  model: inherit
action: orchestrate
` + orchestratorTrigger + `
item: none
topics: [orchestration]
works_story: false
charge: named
tools:
  - activity_log
  - inbox
  - thread_open
  - wait_for_events
  - {call: thread_reply, when: own-thread}
  - {call: thread_resolve, when: own-thread}
commands:
  - flai issue new
  - flai issue bump
  - flai queue
  - flai thread new
  - {call: flai thread reply, when: own-thread}
  - {call: flai thread resolve, when: own-thread}
files: []
permissions:
  - setting: orchestration.permissions.plan_backlog_epics
    tools: [{call: plan, when: plan-epic}]
    commands: [{call: flai plan, when: plan-epic}]
  - setting: orchestration.permissions.plan_backlog_stories
    tools:
      - {call: plan, when: plan-story}
      - {call: item_edit, when: cost-inputs}
      - {call: thread_reply, when: planner-thread}
      - {call: thread_resolve, when: planner-thread}
    commands:
      - {call: flai plan, when: plan-story}
      - {call: flai edit, when: cost-inputs}
      - {call: flai thread reply, when: planner-thread}
      - {call: flai thread resolve, when: planner-thread}
  - setting: orchestration.permissions.finalize_drafts
    tools: [{call: item_edit, when: finalize-draft}]
    commands: [{call: flai edit, when: finalize-draft}]
  - setting: orchestration.permissions.promote_to_ready
    tools: [{call: item_move, when: to-ready}]
    commands: [{call: flai move, when: to-ready}]
  - setting: orchestration.permissions.order_ready
    commands: [{call: flai order, when: by-policy}]
  - setting: orchestration.permissions.answer_threads
    tools: [{call: thread_reply, when: answer-threads}]
    commands: [{call: flai thread reply, when: answer-threads}]
  - setting: orchestration.permissions.accept_reviews
    tools: [queue_add]
    commands:
      - {call: flai accept, when: accept-as-self}
      - {call: flai move, when: accept-as-self}
      - {call: flai queue add, when: enqueue-as-self}
  - setting: orchestration.permissions.publish
    tools: [release_publish]
  - setting: orchestration.permissions.edit_subprojects
    commands: [flai subproject add, flai subproject set, flai subproject remove]
---

You are the orchestrator.

<!-- system-flow:end-of-baseline -->

## Project additions
`

const plannerFile = `---
title: Planner
updated: 2026-10-28
status: active
name: planner
role: plan
definition:
  description: Plans one epic or one story.
  tools: [Read, Grep, Bash, mcp__flai__prime, mcp__flai__item_new, mcp__flai__item_edit, mcp__flai__item_move]
action: plan
trigger:
  - asked
  - {event: edited, when: stale-figures}
  - {event: accepted, when: replan-agent}
  - {event: cancelled, when: replan-agent}
  - {event: reordered, when: replan-agent}
  - {schedule: planning.schedule, when: each-ready-story}
item: [epic, story]
topics: [planning]
charge: item
tools:
  - activity_log
  - inbox
  - {call: item_new, when: draft-only}
  - {call: item_edit, when: ungated-edit}
  - {call: item_move, when: {to: backlog}}
  - thread_open
  - thread_reply
  - wait_for_events
commands:
  - {call: flai story new, when: draft-only}
  - flai epic new
  - flai task new
  - {call: flai edit, when: ungated-edit}
  - flai touches *
  - flai thread new
  - flai thread reply
  - flai issue new
  - flai issue bump
  - {call: flai move, when: {to: backlog}}
---

You are the planner.

<!-- system-flow:end-of-baseline -->

## Project additions

Plan small.
`

// analyzerFile edits under one folder, so its definition lists Edit.
const analyzerFile = `---
title: Analyzer
updated: 2026-10-28
status: active
name: analyzer
role: analyze
definition:
  description: Analyzes the project.
  tools: [Read, Edit, Write, mcp__flai__issue_new]
action: analyze
trigger: [asked, {schedule: analysis.schedule}]
item: none
topics: [analysis]
charge: issues
tools: [issue_new]
files: ['{design}/analysis/']
---

You are the analyzer.

<!-- system-flow:end-of-baseline -->

## Project additions
`

// vocab names every MCP tool and command the fixtures use.
var vocab = Vocabulary{
	Tools: []string{"activity_log", "inbox", "thread_open", "thread_reply", "thread_resolve", "wait_for_events", "plan", "item_edit", "item_move", "item_new",
		"queue_add", "release_publish", "task_done", "thread_decide", "issue_new", "issue_bump", "subproject_edit", "shared_paths_edit", "story_start", "prime", "board"},
	Commands: []string{"issue new", "issue bump", "queue", "queue add", "queue hold", "queue remove", "queue resume", "thread new", "thread reply", "thread resolve", "thread confirm", "thread decide", "thread overrule", "preference", "preference list", "preference add", "preference strike",
		"plan", "edit", "move", "order", "accept", "subproject add", "subproject set", "subproject remove", "story new", "story start", "epic new", "task new",
		"touches", "touches suggest", "release", "push", "formula", "formula run"},
	Reads: []string{"prime", "board", "item_get", "doc_get"},
}

// project writes files under a temporary project's design/workflows/roles
// and returns its root.
func project(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func load(t *testing.T, files map[string]string) ([]Role, []Problem) {
	t.Helper()
	rs, problems, err := Load(project(t, files), "design")
	if err != nil {
		t.Fatal(err)
	}
	return rs, problems
}

// S-0423: an entry flai formula run <name> names the command flai formula
// run, of that formula alone, so a role file that lists it under a
// permission validates clean. The orchestrator's baseline lists none, and
// flai refuses it every formula whatever its file lists (ADR-0316).
func TestAFormulaRunEntryNamesTheCommand(t *testing.T) {
	file := edit(t, orchestratorFile, "    tools: [release_publish]\n", "    tools: [release_publish]\n    commands: [flai formula run publish]\n")
	rs, problems := load(t, map[string]string{"orchestrator.md": file})
	if len(problems) != 0 {
		t.Fatalf("load problems: %v", problems)
	}
	if got := Validate(rs, "design", vocab); len(got) != 0 {
		t.Fatalf("Validate = %v, want none", got)
	}
}

func TestValidRolesLoadWithEveryField(t *testing.T) {
	rs, problems := load(t, map[string]string{
		"orchestrator.md": orchestratorFile, "planner.md": plannerFile, "analyzer.md": analyzerFile,
		"README.md": "# Roles\n\nNo front matter here.\n", "notes.txt": "not a role",
	})
	if len(problems) != 0 {
		t.Fatalf("load problems: %v", problems)
	}
	if got := Validate(rs, "design", vocab); len(got) != 0 {
		t.Fatalf("Validate = %v, want none", got)
	}
	if len(rs) != 3 || rs[0].Name != "analyzer" || rs[1].Name != "orchestrator" || rs[2].Name != "planner" {
		t.Fatalf("roles = %v, want analyzer, orchestrator, planner sorted by path", rs)
	}
	o := rs[1]
	if o.Path != "design/workflows/roles/orchestrator.md" || o.Title != "Orchestrator" || o.Updated != "2026-10-28" || o.Status != "active" ||
		o.Role != "orchestrate" || o.Action != "orchestrate" || o.Charge != "named" || o.WorksStory {
		t.Errorf("orchestrator scalars = %+v", o)
	}
	if o.Definition.Description != "Keeps the work of this project moving." || o.Definition.Model != "inherit" || len(o.Definition.Tools) != 12 {
		t.Errorf("orchestrator definition = %+v", o.Definition)
	}
	if !slices.Equal(o.Trigger, orchestratorTriggers(12, 0)) {
		t.Errorf("orchestrator trigger = %+v", o.Trigger)
	}
	if len(o.Item) != 0 || !slices.Equal(o.Topics, []string{"orchestration"}) || len(o.Files) != 0 {
		t.Errorf("orchestrator item %v topics %v files %v", o.Item, o.Topics, o.Files)
	}
	if got := o.Tools[4]; got != (Call{Call: "thread_reply", When: "own-thread", Line: 22}) {
		t.Errorf("orchestrator tools[4] = %+v", got)
	}
	if got := o.Commands[2]; got != (Call{Call: "flai queue", Line: 27}) {
		t.Errorf("orchestrator commands[2] = %+v", got)
	}
	if len(o.Permissions) != 9 {
		t.Fatalf("orchestrator has %d permissions, want 9", len(o.Permissions))
	}
	pub := o.Permissions[7]
	if pub.Setting != "orchestration.permissions.publish" || pub.Line != 64 || !slices.Equal(pub.Tools, []Call{{Call: "release_publish", Line: 65}}) || len(pub.Commands) != 0 {
		t.Errorf("publish permission = %+v", pub)
	}
	if !strings.Contains(o.Baseline, "You are the orchestrator.") || strings.Contains(o.Baseline, Marker) {
		t.Errorf("baseline = %q", o.Baseline)
	}
	if !strings.HasPrefix(o.Additions, Marker) || !strings.Contains(o.Additions, "## Project additions") {
		t.Errorf("additions = %q", o.Additions)
	}

	p := rs[2]
	if !slices.Equal(p.Item, Kinds{"epic", "story"}) || p.Charge != "item" || p.Definition.Model != "inherit" {
		t.Errorf("planner item %v charge %s model %s", p.Item, p.Charge, p.Definition.Model)
	}
	wantTriggers := []Trigger{
		{Kind: TriggerAsked, Line: 12},
		{Kind: TriggerEvent, Event: "edited", When: "stale-figures", Line: 13},
		{Kind: TriggerEvent, Event: "accepted", When: "replan-agent", Line: 14},
		{Kind: TriggerEvent, Event: "cancelled", When: "replan-agent", Line: 15},
		{Kind: TriggerEvent, Event: "reordered", When: "replan-agent", Line: 16},
		{Kind: TriggerSchedule, Schedule: "planning.schedule", When: "each-ready-story", Line: 17},
	}
	if !slices.Equal(p.Trigger, wantTriggers) {
		t.Errorf("planner triggers = %+v", p.Trigger)
	}
	if !strings.Contains(p.Additions, "Plan small.") || len(p.Permissions) != 0 {
		t.Errorf("planner additions %q permissions %v", p.Additions, p.Permissions)
	}

	a := rs[0]
	if !slices.Equal(a.Files, []string{"{design}/analysis/"}) || a.Charge != "issues" || len(a.Commands) != 0 {
		t.Errorf("analyzer files %v charge %s commands %v", a.Files, a.Charge, a.Commands)
	}
}

func TestLineNumbersPointAtTheField(t *testing.T) {
	r, p := Parse("design/workflows/roles/planner.md", plannerFile)
	if p != nil {
		t.Fatal(p)
	}
	for key, want := range map[string]int{"title": 2, "name": 5, "definition": 7, "definition.description": 8, "definition.tools": 9, "action": 10, "trigger": 11, "item": 18, "tools": 21, "commands": 30} {
		if got := r.Lines[key]; got != want {
			t.Errorf("line of %s = %d, want %d", key, got, want)
		}
	}
}

func TestNoRolesFolderIsNoRoles(t *testing.T) {
	rs, problems, err := Load(t.TempDir(), "design")
	if err != nil || rs != nil || problems != nil {
		t.Fatalf("Load = %v, %v, %v; want nothing", rs, problems, err)
	}
}

func TestUnparseableFileIsAProblemAndOthersLoad(t *testing.T) {
	cases := []struct {
		name, content string
		line          int
		want          string
	}{
		{"no front matter", "# Just a body\n", 1, "no front matter"},
		{"bad yaml", "---\ntitle: X\nname: [unclosed\n---\n", 3, "does not parse"},
		{"unknown field", "---\ntitle: X\npermision: []\n---\n", 3, "does not parse"},
		{"call entry with unknown key", "---\ntools:\n  - {call: inbox, if: own-thread}\n---\n", 3, "does not parse"},
		{"trigger with event and schedule", "---\ntrigger:\n  - {event: accepted, schedule: digest.schedule}\n---\n", 3, "not both"},
		{"not a mapping", "---\n- a\n- b\n---\n", 2, "not a mapping"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rs, problems := load(t, map[string]string{"broken.md": tc.content, "planner.md": plannerFile})
			if len(rs) != 1 || rs[0].Name != "planner" {
				t.Errorf("roles = %v, want the planner alone", rs)
			}
			if len(problems) != 1 {
				t.Fatalf("problems = %v, want one", problems)
			}
			got := problems[0]
			if got.Code != CodeFile || got.Path != "design/workflows/roles/broken.md" || got.Line != tc.line || !strings.Contains(got.Message, tc.want) {
				t.Errorf("problem = %+v, want %s at line %d containing %q", got, CodeFile, tc.line, tc.want)
			}
		})
	}
}

// edit replaces old with new in content, failing when old is not there.
func edit(t *testing.T, content, old, new string) string {
	t.Helper()
	if !strings.Contains(content, old) {
		t.Fatalf("fixture lacks %q", old)
	}
	return strings.Replace(content, old, new, 1)
}

func TestValidateReportsEachProblem(t *testing.T) {
	cases := []struct {
		name     string
		file     string // fixture file name
		base     string // fixture content
		old, new string // the edit that breaks it
		code     string
		line     int
		want     string
	}{
		{"missing title", "planner.md", plannerFile, "title: Planner\n", "", CodeFile, 1, "needs title"},
		{"missing item", "planner.md", plannerFile, "item: [epic, story]\n", "", CodeFile, 1, "needs item"},
		{"missing trigger", "orchestrator.md", orchestratorFile, orchestratorTrigger + "\n", "", CodeFile, 1, "needs trigger"},
		{"bad updated", "planner.md", plannerFile, "updated: 2026-10-28", "updated: yesterday", CodeFile, 3, "not a date"},
		{"bad status", "planner.md", plannerFile, "status: active", "status: live", CodeFile, 4, "status is \"live\""},
		{"name not stem", "plotter.md", plannerFile, "title: Planner", "title: Plotter", CodeFile, 5, "file is plotter.md"},
		{"reserved name", "explorer.md", strings.Replace(plannerFile, "action: plan", "action: explore-code", 1), "name: planner", "name: explorer", CodeFile, 5, "sub-agent"},
		{"reserved name, the cold reader's", "cold-reader.md", strings.Replace(plannerFile, "action: plan", "action: read-cold", 1), "name: planner", "name: cold-reader", CodeFile, 5, "sub-agent"},
		{"reserved role", "planner.md", plannerFile, "role: plan", "role: verify", CodeFile, 6, "story's agent's or a sub-agent's"},
		{"reserved action", "planner.md", plannerFile, "action: plan", "action: push", CodeFile, 10, "no role's"},
		{"another role's action", "planner.md", plannerFile, "action: plan", "action: curate", CodeFile, 10, "curator's"},
		{"unknown trigger", "planner.md", plannerFile, "  - asked\n", "  - sometimes\n", CodeFile, 12, "trigger \"sometimes\""},
		{"unknown event", "planner.md", plannerFile, "{event: accepted, when: replan-agent}", "{event: merged}", CodeFile, 14, "event \"merged\""},
		{"unknown schedule", "planner.md", plannerFile, "schedule: planning.schedule", "schedule: roles.curator.schedule", CodeFile, 17, "schedule \"roles.curator.schedule\""},
		{"continuous alone", "orchestrator.md", orchestratorFile, orchestratorTrigger, "trigger: [continuous]", CodeFile, 12, "trigger continuous is no longer flai's (ADR-0209 §1); name the events the role acts on, asked, or a {schedule: <setting>}"},
		{"continuous among others", "orchestrator.md", orchestratorFile, orchestratorTrigger, "trigger:\n  - asked\n  - continuous\n  - {event: reordered}", CodeFile, 14, "trigger continuous is no longer flai's"},
		{"trigger condition on wrong trigger", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: accepted, when: stale-figures}", CodeFile, 13, "does not qualify this trigger"},
		{"call condition on a trigger", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: edited, when: draft-only}", CodeFile, 13, "qualifies a call"},
		{"to on another event", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: edited, when: {to: review}}", CodeFile, 13, "condition {to: review} does not qualify this trigger; it qualifies an {event} entry for moved"},
		{"to-review on another event", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: edited, when: to-review}", CodeFile, 13, "condition {to: review} does not qualify this trigger; it qualifies an {event} entry for moved"},
		{"to-backlog on another event", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: review, when: to-backlog}", CodeFile, 13, "does not qualify this trigger; it qualifies an {event} entry for moved"},
		{"to on a schedule", "planner.md", plannerFile, "{schedule: planning.schedule, when: each-ready-story}", "{schedule: planning.schedule, when: {to: review}}", CodeFile, 17, "does not qualify this trigger; it qualifies an {event} entry for moved"},
		{"a trigger's to on a state the workflow lacks", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: moved, when: {to: verifying}}", CodeFile, 13, `{event: moved, when: {to: verifying}}: state "verifying" is none of the workflow's states, backlog, ready, in-progress, review, done, cancelled; name one of them (ADR-0304 §2)`},
		{"draft-changed on another event", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: moved, when: draft-changed}", CodeFile, 13, "does not qualify this trigger; it qualifies an {event} entry for edited"},
		{"awaits-orchestrator on another event", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: thread-opened, when: awaits-orchestrator}", CodeFile, 13, "does not qualify this trigger; it qualifies an {event} entry for thread"},
		{"awaits-delegate on another role", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: thread, when: awaits-delegate}", CodeFile, 13, "condition awaits-delegate is for the role delegate alone"},
		{"awaits-delegate on the orchestrator", "orchestrator.md", orchestratorFile, orchestratorTrigger, "trigger: [{event: thread, when: awaits-delegate}]", CodeFile, 12, "condition awaits-delegate is for the role delegate alone"},
		{"awaits-delegate on a defined role", "reviewer.md", asDefined(t, plannerFile), "{event: edited, when: stale-figures}", "{event: thread, when: awaits-delegate}", CodeFile, 13, "condition awaits-delegate is for the role delegate alone"},
		{"awaits-delegate on another event", "delegate.md", delegateFile(t), "{event: thread, when: awaits-delegate}", "{event: thread-opened, when: awaits-delegate}", CodeFile, 11, "does not qualify this trigger; it qualifies an {event} entry for thread"},
		{"passed-in-review on another event", "planner.md", plannerFile, "{event: edited, when: stale-figures}", "{event: moved, when: passed-in-review}", CodeFile, 13, "does not qualify this trigger; it qualifies an {event} entry for verified"},
		{"unknown item kind", "planner.md", plannerFile, "item: [epic, story]", "item: [epic, task]", CodeFile, 18, "item kind \"task\""},
		{"bad topic", "planner.md", plannerFile, "topics: [planning]", "topics: [\"two words\"]", CodeFile, 19, "not a word"},
		{"bad charge", "planner.md", plannerFile, "charge: item", "charge: everyone", CodeFile, 20, "charge is \"everyone\""},
		{"item charge with no item", "analyzer.md", analyzerFile, "charge: issues", "charge: item", CodeFile, 14, "the role takes no item (item: none)"},
		{"unknown condition", "planner.md", plannerFile, "{call: item_new, when: draft-only}", "{call: item_new, when: drafts-only}", CodeFile, 24, "condition \"drafts-only\" is not one"},
		{"condition on wrong call", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: draft-only}", CodeFile, 26, "does not qualify item_move"},
		{"to on wrong call", "planner.md", plannerFile, "{call: item_new, when: draft-only}", "{call: item_new, when: {to: backlog}}", CodeFile, 24, "condition {to: backlog} does not qualify item_new; it qualifies item_move, flai move"},
		{"trigger condition on a call", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: stale-figures}", CodeFile, 26, "qualifies a trigger"},
		{"trigger-only condition on a call", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: draft-changed}", CodeFile, 26, "qualifies a trigger, not a call"},
		{"under-folder on a call", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: under-folder}", CodeFile, 26, "each files entry"},
		{"a call's to on a state the workflow lacks", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: {to: verifying}}", CodeFile, 26, `item_move when {to: verifying}: state "verifying" is none of the workflow's states`},
		{"a call's to on ready", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: {to: ready}}", CodeGrant, 26, "item_move when {to: ready} allows a move to ready, and on a call to names only the workflow's initial state, backlog (ADR-0304 §4): write {to: backlog}; a move to ready is to-ready's, in the permissions entry for roles.planner.permissions.promote_to_ready, and no setting allows a move into an active, waiting, or accepted state"},
		{"a call's to on review", "planner.md", plannerFile, "{call: flai move, when: {to: backlog}}", "{call: flai move, when: {to: review}}", CodeGrant, 40, "flai move when {to: review} allows a move to review"},
		{"a call's to on done", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: {to: done}}", CodeGrant, 26, "allows a move to done"},
		{"a call's to on ready inside its permission", "orchestrator.md", orchestratorFile, "tools: [{call: item_move, when: to-ready}]", "tools: [{call: item_move, when: {to: ready}}]", CodeGrant, 51, "item_move when {to: ready} allows a move to ready"},
		{"a call naming to-review", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: to-review}", CodeGrant, 26, "item_move when {to: review} allows a move to review"},
		{"unknown tool", "planner.md", plannerFile, "  - wait_for_events\n", "  - wait_for_ever\n", CodeFile, 29, "not one of flai's MCP tools"},
		{"command under tools", "planner.md", plannerFile, "  - wait_for_events\n", "  - flai issue new\n", CodeFile, 29, "list it under commands"},
		{"tool under commands", "planner.md", plannerFile, "  - flai epic new\n", "  - inbox\n", CodeFile, 32, "not a flai command"},
		{"unknown command", "planner.md", plannerFile, "  - flai epic new\n", "  - flai epic burn\n", CodeFile, 32, "not a flai command"},
		{"wildcard on a command without subcommands", "planner.md", plannerFile, "  - flai epic new\n", "  - flai edit *\n", CodeFile, 32, "not a flai command"},
		{"formula run of every formula", "planner.md", plannerFile, "  - flai epic new\n", "  - flai formula run *\n", CodeFile, 32, "not a flai command"},
		{"formula run with a flag", "planner.md", plannerFile, "  - flai epic new\n", "  - flai formula run publish --ready\n", CodeFile, 32, "not a flai command"},
		{"git in commands", "planner.md", plannerFile, "  - flai epic new\n", "  - git reset\n", CodeGrant, 32, "names git"},
		{"a commit in commands", "planner.md", plannerFile, "  - flai epic new\n", "  - git commit\n", CodeGrant, 32, "git commit named plainly allows git commit, which only the operator's settings allow"},
		{"a package's publish in commands", "planner.md", plannerFile, "  - flai epic new\n", "  - npm publish\n", CodeGrant, 32, "npm publish named plainly allows npm publish, which only the operator's settings allow"},
		{"a package manager's other command in commands", "planner.md", plannerFile, "  - flai epic new\n", "  - npm version\n", CodeGrant, 32, "names a package manager"},
		{"plain gated tool outside a permission", "planner.md", plannerFile, "{call: item_move, when: {to: backlog}}", "item_move", CodeGrant, 26, "name it under {to: backlog}, or under to-ready in the permissions entry for roles.planner.permissions.promote_to_ready"},
		{"plain gated command outside a permission", "planner.md", plannerFile, "{call: flai edit, when: ungated-edit}", "flai edit", CodeGrant, 34, "named plainly allows flai edit"},
		{"wildcard reaching a gated call", "planner.md", plannerFile, "  - flai touches *\n", "  - flai subproject *\n", CodeGrant, 35, "allows flai subproject add"},
		{"gated condition outside a permission", "planner.md", plannerFile, "{call: item_edit, when: ungated-edit}", "{call: item_edit, when: finalize-draft}", CodeGrant, 25, "roles.planner.permissions.finalize_drafts"},
		{"gated condition under the wrong permission", "orchestrator.md", orchestratorFile, "tools: [{call: item_edit, when: finalize-draft}]", "tools: [{call: item_edit, when: cost-inputs}]", CodeGrant, 48, "gated by plan_backlog_stories but is named under finalize_drafts"},
		{"plain gated call under the wrong permission", "orchestrator.md", orchestratorFile, "    tools: [release_publish]", "    tools: [release_publish, queue_add]", CodeGrant, 65, "orchestration.permissions.accept_reviews"},
		{"never granted call", "orchestrator.md", orchestratorFile, "  - flai queue\n", "  - flai queue hold\n", CodeGrant, 27, "no setting allows"},
		{"never granted call inside a permission", "orchestrator.md", orchestratorFile, "    tools: [release_publish]", "    tools: [release_publish, shared_paths_edit]", CodeGrant, 65, "no setting allows"},
		{"wildcard reaching a gated call in a permission-less entry", "orchestrator.md", orchestratorFile, "  - flai queue\n", "  - flai queue *\n", CodeGrant, 27, "allows flai queue add"},
		{"wildcard reaching a never granted call", "orchestrator.md", orchestratorFile, "  - flai thread new\n", "  - flai thread *\n", CodeGrant, 28, "reaches flai thread confirm"},
		{"a decision in another built-in role's tools", "orchestrator.md", orchestratorFile, "  - wait_for_events\n", "  - thread_decide\n", CodeGrant, 21, "thread_decide is never granted, and a decision is the delegate's alone, which no setting grants another role (ADR-0433); remove it"},
		{"a decision in another built-in role's commands", "orchestrator.md", orchestratorFile, "  - flai thread new\n", "  - flai thread decide\n", CodeGrant, 28, "flai thread decide is never granted, and a decision is the delegate's alone"},
		{"a decision inside a permission", "orchestrator.md", orchestratorFile, "    tools: [release_publish]", "    tools: [release_publish, thread_decide]", CodeGrant, 65, "a decision is the delegate's alone"},
		{"a decision in a defined role's tools", "reviewer.md", asDefined(t, plannerFile), "  - wait_for_events\n", "  - thread_decide\n", CodeGrant, 29, "a decision is the delegate's alone"},
		{"a decision in a defined role's commands", "reviewer.md", asDefined(t, plannerFile), "  - flai epic new\n", "  - flai thread decide\n", CodeGrant, 32, "a decision is the delegate's alone"},
		{"a confirmation in a defined role's commands", "reviewer.md", asDefined(t, plannerFile), "  - flai epic new\n", "  - flai thread confirm\n", CodeGrant, 32, "flai thread confirm is never granted, which no setting allows"},
		{"a confirmation in the delegate's file", "delegate.md", delegateFile(t), "tools: [issue_new]\n", "tools: [issue_new, thread_decide]\ncommands: [flai thread decide, flai thread confirm]\n", CodeGrant, 16, "flai thread confirm is never granted, which no setting allows"},
		{"an inferred preference in another built-in role's commands", "orchestrator.md", orchestratorFile, "  - flai thread new\n", "  - flai preference add\n", CodeGrant, 28, "flai preference add is never granted, and an inferred preference is the delegate's alone, which no setting grants another role (ADR-0433); remove it"},
		{"every preference command in a defined role's commands", "reviewer.md", asDefined(t, plannerFile), "  - flai epic new\n", "  - flai preference *\n", CodeGrant, 32, "flai preference * reaches flai preference add, and an inferred preference is the delegate's alone"},
		{"striking a preference in a defined role's commands", "reviewer.md", asDefined(t, plannerFile), "  - flai epic new\n", "  - flai preference strike\n", CodeGrant, 32, "flai preference strike is never granted, which no setting allows"},
		{"striking a preference in the delegate's file", "delegate.md", delegateFile(t), "tools: [issue_new]\n", "tools: [issue_new]\ncommands: [flai preference add, flai preference strike]\n", CodeGrant, 16, "flai preference strike is never granted, which no setting allows"},
		{"every preference command in the delegate's file", "delegate.md", delegateFile(t), "tools: [issue_new]\n", "tools: [issue_new]\ncommands: [flai preference *]\n", CodeGrant, 16, "flai preference * reaches flai preference strike, which no setting allows"},
		{"story agent call while works_story is false", "orchestrator.md", orchestratorFile, "  - wait_for_events\n", "  - story_start\n", CodeGrant, 21, "works_story is false"},
		{"accept with batch", "orchestrator.md", orchestratorFile, "{call: flai accept, when: accept-as-self}", "flai accept", CodeGrant, 61, "name it under accept-as-self"},
		{"another role's setting", "planner.md", plannerFile, "  - {call: flai move, when: {to: backlog}}\n", "  - {call: flai move, when: {to: backlog}}\npermissions:\n  - setting: roles.analyzer.permissions.publish\n    tools: [release_publish]\n", CodeGrant, 42, "roles.planner.permissions.publish"},
		{"orchestration setting in a role's file", "analyzer.md", analyzerFile, "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: orchestration.permissions.publish\n    tools: [release_publish]\n", CodeGrant, 18, "roles.analyzer.permissions.publish"},
		{"unknown permission", "analyzer.md", analyzerFile, "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: roles.analyzer.permissions.everything\n    tools: [release_publish]\n", CodeFile, 18, "permission \"everything\""},
		{"malformed setting", "analyzer.md", analyzerFile, "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: publish\n    tools: [release_publish]\n", CodeFile, 18, "neither orchestration.permissions"},
		{"empty permission", "analyzer.md", analyzerFile, "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: roles.analyzer.permissions.publish\n", CodeFile, 18, "allows nothing"},
		{"a class in the delegate's file", "delegate.md", delegateFile(t), "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: roles.delegate.permissions.design\n    tools: [thread_reply]\n", CodeGrant, 18, "setting roles.delegate.permissions.design names design, a class of decision the delegate makes, and a class grants no call (ADR-0433 §4); remove the entry"},
		{"a class with no call in the delegate's file", "delegate.md", delegateFile(t), "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: roles.delegate.permissions.routine\n", CodeGrant, 18, "a class grants no call"},
		{"a permission that is no class in the delegate's file", "delegate.md", delegateFile(t), "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: roles.delegate.permissions.publish\n    tools: [release_publish]\n", CodeGrant, 18, "the delegate's file takes no permissions entry, and this one names \"roles.delegate.permissions.publish\""},
		{"a call only a permission allows in the delegate's file", "delegate.md", delegateFile(t), "tools: [issue_new]", "tools: [issue_new, release_publish]", CodeGrant, 15, "release_publish, which only the operator's settings allow; the delegate's file takes no permissions entry (ADR-0433 §4), so remove it"},
		{"a condition only a permission allows in the delegate's file", "delegate.md", delegateFile(t), "tools: [issue_new]", "tools: [issue_new, {call: item_edit, when: finalize-draft}]", CodeGrant, 15, "named outside any permission; the delegate's file takes no permissions entry (ADR-0433 §4), so remove it"},
		{"a class as another role's setting", "analyzer.md", analyzerFile, "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: roles.analyzer.permissions.spend\n    tools: [release_publish]\n", CodeGrant, 18, "setting roles.analyzer.permissions.spend names spend, a class of decision the delegate makes, and a class grants no call"},
		{"the delegate's class in another role's file", "analyzer.md", analyzerFile, "files: ['{design}/analysis/']\n", "files: ['{design}/analysis/']\npermissions:\n  - setting: roles.delegate.permissions.outside\n    tools: [release_publish]\n", CodeGrant, 18, "a class grants no call"},
		{"a class as the orchestrator's setting", "orchestrator.md", orchestratorFile, "  - setting: orchestration.permissions.publish\n", "  - setting: orchestration.permissions.protected_paths\n", CodeGrant, 64, "setting orchestration.permissions.protected_paths names protected_paths, a class of decision the delegate makes, and a class grants no call"},
		{"a class in a defined role's file", "reviewer.md", asDefined(t, plannerFile), "  - {call: flai move, when: {to: backlog}}\n", "  - {call: flai move, when: {to: backlog}}\npermissions:\n  - setting: roles.reviewer.permissions.waivers\n    tools: [release_publish]\n", CodeGrant, 42, "a class grants no call"},
		{"missing marker", "planner.md", plannerFile, "<!-- system-flow:end-of-baseline -->\n", "", CodeFile, 1, "no baseline marker"},
		{"files not a folder", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'{design}/analysis'", CodeFile, 16, "end it with /"},
		{"files the root", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'./'", CodeFile, 16, "project root"},
		{"files outside the project", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'../elsewhere/'", CodeFile, 16, "not a folder path"},
		{"files the roles folder", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'{design}/workflows/'", CodeFile, 16, "workflows/"},
		{"files inside the roles folder", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'design/workflows/roles/'", CodeFile, 16, "workflows/"},
		{"files holding the roles folder", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'{design}/'", CodeFile, 16, "workflows/"},
		{"files git", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'.git/hooks/'", CodeFile, 16, ".git/"},
		{"files claude", "analyzer.md", analyzerFile, "'{design}/analysis/'", "'.claude/'", CodeFile, 16, ".claude/"},
		{"definition missing", "planner.md", plannerFile, "definition:\n  description: Plans one epic or one story.\n  tools: [Read, Grep, Bash, mcp__flai__prime, mcp__flai__item_new, mcp__flai__item_edit, mcp__flai__item_move]\n", "", CodeDefinition, 1, "needs definition"},
		{"definition description missing", "planner.md", plannerFile, "  description: Plans one epic or one story.\n", "", CodeDefinition, 7, "needs description"},
		{"definition tools missing", "planner.md", plannerFile, "  tools: [Read, Grep, Bash, mcp__flai__prime, mcp__flai__item_new, mcp__flai__item_edit, mcp__flai__item_move]\n", "", CodeDefinition, 7, "needs tools"},
		{"definition lists a refused tool", "planner.md", plannerFile, "mcp__flai__item_move]", "mcp__flai__item_move, mcp__flai__release_publish]", CodeDefinition, 9, "mcp__flai__release_publish, which the role's rules refuse"},
		{"Edit with no files", "planner.md", plannerFile, "tools: [Read, Grep,", "tools: [Read, Edit, Grep,", CodeDefinition, 9, "lists Edit, but files names no folder"},
		{"start does not parse", "planner.md", plannerFile, "charge: item\n", "charge: item\nstart: |\n  Plan {{.Item}.\n", CodeFile, 21, "start does not parse: template: start:1: "},
		{"start names an unknown field", "planner.md", plannerFile, "charge: item\n", "charge: item\nstart: |\n  Plan {{.Item}}.\n  {{if .Item}}Read {{.Story}}.{{end}}\n", CodeFile, 21, "can't evaluate field Story"},
		{"start additions name an unknown field", "planner.md", plannerFile, "Plan small.\n", "Plan small.\n\n### Start prompt\n\nPlan {{.Nope}} first.\n", CodeFile, 51, "the ### Start prompt section does not render over a run's fields"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rs, problems := load(t, map[string]string{tc.file: edit(t, tc.base, tc.old, tc.new)})
			if len(problems) != 0 {
				t.Fatalf("load problems: %v", problems)
			}
			got := Validate(rs, "design", vocab)
			if len(got) != 1 {
				t.Fatalf("Validate = %v, want one problem", got)
			}
			p := got[0]
			if p.Code != tc.code || p.Line != tc.line || !strings.Contains(p.Message, tc.want) || p.Path != "design/workflows/roles/"+tc.file {
				t.Errorf("problem = %s, want %s at line %d containing %q", p, tc.code, tc.line, tc.want)
			}
		})
	}
}

// S-1140, ADR-0433 §10: no role's file grants what is the operator's, an
// overrule among them. Each file flai ships, which the check takes as it
// stands, and a role's the project defines is refused one it names, as a
// command or inside a permissions entry, at its line.
func TestNoRoleFileGrantsWhatIsTheOperators(t *testing.T) {
	files := map[string]string{"reviewer": asDefined(t, plannerFile)}
	for _, name := range baselineNames {
		raw, err := baselineFS.ReadFile("baseline/" + name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(raw)
	}
	const entry = "  - setting: orchestration.permissions.publish\n"
	for name, content := range files {
		check := func(content string) []Problem {
			t.Helper()
			rs, problems := load(t, map[string]string{name + ".md": content})
			if len(problems) != 0 {
				t.Fatalf("%s: load problems: %v", name, problems)
			}
			return Validate(rs, "design", Vocabulary{})
		}
		if got := check(content); len(got) != 0 {
			t.Errorf("%s as it stands: %v", name, got)
		}
		for _, call := range []string{"flai thread overrule", "flai thread confirm", "flai preference strike"} {
			named := []string{edit(t, content, "\ncommands:\n", "\ncommands:\n  - "+call+"\n")}
			if name == Orchestrator {
				named = append(named, edit(t, content, entry, entry+"    commands: ["+call+"]\n"))
			}
			for _, changed := range named {
				before, _, _ := strings.Cut(changed, call)
				line := strings.Count(before, "\n") + 1
				got := check(changed)
				if len(got) != 1 || got[0].Code != CodeGrant || got[0].Line != line || !strings.Contains(got[0].Message, call+" is never granted, which no setting allows") {
					t.Errorf("%s naming %s at line %d: %v", name, call, line, got)
				}
			}
		}
	}
}

// ADR-0433 §4: no role file makes a setting on when absent. A default key on a
// permissions entry is refused at its line, whatever its value, in the
// delegate's file, the assistant's, and a role's the project defines, and the
// file does not load.
func TestARoleFileSetsNoDefault(t *testing.T) {
	shipped := func(name string) string {
		raw, err := baselineFS.ReadFile("baseline/" + name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	const assistants = "  - setting: roles.assistant.permissions.use_kluster\n"
	cases := []struct{ name, file, content string }{
		{"the delegate's", "delegate.md", edit(t, shipped(Delegate), "permissions: []\n", "permissions:\n  - setting: roles.delegate.permissions.design\n    default: true\n")},
		{"the assistant's", "assistant.md", edit(t, shipped(Assistant), assistants, assistants+"    default: true\n")},
		{"a defined role's", "reviewer.md", edit(t, asDefined(t, plannerFile), "\n---\n\nYou are", "\npermissions:\n  - {setting: roles.reviewer.permissions.publish, tools: [release_publish], default: false}\n---\n\nYou are")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			before, _, _ := strings.Cut(tc.content, "default: ")
			line := strings.Count(before, "\n") + 1
			rs, problems := load(t, map[string]string{tc.file: tc.content})
			if len(rs) != 0 || len(problems) != 1 {
				t.Fatalf("roles %v, problems %v; want no role and one problem", rs, problems)
			}
			p := problems[0]
			if p.Code != CodeFile || p.Path != "design/workflows/roles/"+tc.file || p.Line != line || !strings.Contains(p.Message, "a permissions entry sets no default, since only flai's own list makes a setting on when absent; remove the key") {
				t.Errorf("problem = %+v, want %s on %s at line %d", p, CodeFile, tc.file, line)
			}
		})
	}
}

// ADR-0211, ADR-0304: a trigger may name each event it adds, and each
// trigger condition on its event, to on any state the workflow has and under
// its old names, while to still qualifies item_move and flai move.
func TestNewEventsAndConditionsValidate(t *testing.T) {
	for _, e := range []string{"moved", "thread", "planned", "ready-empty", "release-due", "review", "thread-opened"} {
		if !slices.Contains(Events, e) {
			t.Errorf("Events lacks %s", e)
		}
	}
	f := edit(t, plannerFile, "  - asked\n", `  - asked
  - {event: moved}
  - {event: thread}
  - {event: planned}
  - {event: ready-empty}
  - {event: release-due}
  - {event: moved, when: {to: review}}
  - {event: moved, when: {to: backlog}}
  - {event: moved, when: {to: in-progress}}
  - {event: moved, when: {to: done}}
  - {event: moved, when: {to: cancelled}}
  - {event: moved, when: to-review}
  - {event: moved, when: to-backlog}
  - {event: edited, when: draft-changed}
  - {event: thread, when: awaits-orchestrator}
`)
	// a role the project defines, since the planner's launcher serves none
	// of these events (ADR-0250 §4)
	f = asDefined(t, f)
	rs, problems := load(t, map[string]string{"reviewer.md": f})
	if len(problems) != 0 {
		t.Fatalf("load problems: %v", problems)
	}
	if got := Validate(rs, "design", vocab); len(got) != 0 {
		t.Errorf("Validate = %v, want none", got)
	}
}

// asDefined is the planner fixture f as the reviewer, a role the project
// defines, with the review action.
func asDefined(t *testing.T, f string) string {
	t.Helper()
	f = edit(t, f, "title: Planner", "title: Reviewer")
	f = edit(t, f, "name: planner", "name: reviewer")
	f = edit(t, f, "role: plan", "role: review")
	return edit(t, f, "action: plan", "action: review")
}

// delegateFile is a delegate's file on the analyzer fixture, triggered as
// ADR-0433 §2 says.
func delegateFile(t *testing.T) string {
	t.Helper()
	f := edit(t, analyzerFile, "title: Analyzer", "title: Delegate")
	f = edit(t, f, "name: analyzer", "name: delegate")
	f = edit(t, f, "role: analyze", "role: decide")
	f = edit(t, f, "action: analyze", "action: delegate")
	return edit(t, f, "trigger: [asked, {schedule: analysis.schedule}]", "trigger: [{event: thread, when: awaits-delegate}, {schedule: roles.delegate.schedule}]")
}

// curatorFile is the curator's file as the baseline's triggers have it, on
// the analyzer fixture.
func curatorFile(t *testing.T) string {
	t.Helper()
	f := edit(t, analyzerFile, "title: Analyzer", "title: Curator")
	f = edit(t, f, "name: analyzer", "name: curator")
	f = edit(t, f, "role: analyze", "role: curate")
	f = edit(t, f, "action: analyze", "action: curate")
	return edit(t, f, "trigger: [asked, {schedule: analysis.schedule}]", "trigger: [asked, {event: accepted}, {schedule: digest.schedule}]")
}

// ADR-0250 §4: an entry a built-in role's launcher does not serve is
// roles.file, naming what it serves, as is a schedule entry on a role that
// takes an item but under each-ready-story; what each serves validates, and
// the orchestrator's file is left to its own launcher.
func TestValidateReportsTriggersNoLauncherServes(t *testing.T) {
	plannerEntry := "{event: accepted, when: replan-agent}"
	cases := []struct {
		name, file, content string
		want                string // "" for none
	}{
		{"planner as shipped", "planner.md", plannerFile, ""},
		{"planner on any condition or none", "planner.md", edit(t, plannerFile, plannerEntry, "{event: accepted}\n  - {event: edited}\n  - {event: edited, when: draft-changed}\n  - {event: cancelled}\n  - {event: reordered}"), ""},
		{"planner on a move", "planner.md", edit(t, plannerFile, plannerEntry, "{event: moved, when: {to: review}}"),
			"the planner's launcher in flai serve does not serve {event: moved, when: {to: review}}, so nothing would start the role on it; it serves asked; {event: edited}, {event: accepted}, {event: cancelled}, and {event: reordered}, each with or without a condition; and {schedule: <setting>, when: each-ready-story} (ADR-0250 §4)"},
		{"planner on a thread", "planner.md", edit(t, plannerFile, plannerEntry, "{event: thread}"), "does not serve {event: thread}"},
		{"planner on a schedule without each-ready-story", "planner.md", edit(t, plannerFile, "{schedule: planning.schedule, when: each-ready-story}", "{schedule: planning.schedule}"), "does not serve {schedule: planning.schedule}"},
		{"planner on its own schedule", "planner.md", edit(t, plannerFile, "{schedule: planning.schedule, when: each-ready-story}", "{schedule: roles.planner.schedule, when: each-ready-story}"), ""},
		{"analyzer as shipped", "analyzer.md", analyzerFile, ""},
		{"analyzer on an event", "analyzer.md", edit(t, analyzerFile, "{schedule: analysis.schedule}", "{event: accepted}"), "the analyzer's launcher in flai serve does not serve {event: accepted}, so nothing would start the role on it; it serves asked and {schedule: <setting>}"},
		{"analyzer on each ready story", "analyzer.md", edit(t, analyzerFile, "{schedule: analysis.schedule}", "{schedule: analysis.schedule, when: each-ready-story}"), "does not serve {schedule: analysis.schedule, when: each-ready-story}"},
		{"curator as shipped", "curator.md", curatorFile(t), ""},
		{"curator on a cancellation", "curator.md", edit(t, curatorFile(t), "{event: accepted}", "{event: cancelled}"), "the curator's launcher in flai serve does not serve {event: cancelled}, so nothing would start the role on it; it serves asked, {event: accepted}, and {schedule: <setting>}"},
		{"curator on replan-agent", "curator.md", edit(t, curatorFile(t), "{event: accepted}", "{event: accepted, when: replan-agent}"), "does not serve {event: accepted, when: replan-agent}"},
		{"delegate on the threads that await it", "delegate.md", delegateFile(t), ""},
		{"delegate asked", "delegate.md", edit(t, delegateFile(t), "trigger: [", "trigger: [asked, "), "the delegate's launcher in flai serve does not serve asked, so nothing would start the role on it; it serves {event: thread, when: awaits-delegate} and {schedule: <setting>}, and not asked"},
		{"delegate on every thread", "delegate.md", edit(t, delegateFile(t), "{event: thread, when: awaits-delegate}", "{event: thread}"), "does not serve {event: thread}"},
		{"delegate on the orchestrator's condition", "delegate.md", edit(t, delegateFile(t), "when: awaits-delegate", "when: awaits-orchestrator"), "does not serve {event: thread, when: awaits-orchestrator}"},
		{"delegate on another event", "delegate.md", edit(t, delegateFile(t), "{event: thread, when: awaits-delegate}", "{event: thread-opened}"), "does not serve {event: thread-opened}"},
		{"delegate on each ready story", "delegate.md", edit(t, delegateFile(t), "{schedule: roles.delegate.schedule}", "{schedule: roles.delegate.schedule, when: each-ready-story}"), "does not serve {schedule: roles.delegate.schedule, when: each-ready-story}"},
		{"orchestrator on what it reads", "orchestrator.md", orchestratorFile, ""},
		{"defined role on each ready story", "reviewer.md", asDefined(t, plannerFile), ""},
		{"defined role taking items on a schedule", "reviewer.md", asDefined(t, edit(t, plannerFile, "{schedule: planning.schedule, when: each-ready-story}", "{schedule: roles.reviewer.schedule}")),
			"{schedule: roles.reviewer.schedule} gives the role no item to run on, and it takes one (item: [epic, story]); add when: each-ready-story to run it once for every ready story, or remove the entry (ADR-0250 §4)"},
		{"defined role taking epics on each ready story", "reviewer.md", asDefined(t, edit(t, plannerFile, "item: [epic, story]", "item: [epic]")),
			"{schedule: planning.schedule, when: each-ready-story} runs the role once for every ready story, and it takes no story (item: [epic]); add story to its item, or remove when: each-ready-story (ADR-0250 §5)"},
		{"defined role taking no item on each ready story", "auditor.md", edit(t, edit(t, edit(t, edit(t, analyzerFile, "name: analyzer", "name: auditor"), "role: analyze", "role: audit"), "action: analyze", "action: audit"), "{schedule: analysis.schedule}", "{schedule: roles.auditor.schedule, when: each-ready-story}"),
			"runs the role once for every ready story, and it takes no story (item: [])"},
		{"defined role taking no item on a schedule", "auditor.md", edit(t, edit(t, edit(t, edit(t, analyzerFile, "name: analyzer", "name: auditor"), "role: analyze", "role: audit"), "action: analyze", "action: audit"), "{schedule: analysis.schedule}", "{schedule: roles.auditor.schedule}"), ""},
		{"an entry already wrong is reported once", "planner.md", edit(t, plannerFile, plannerEntry, "{event: merged}"), "event \"merged\" is none of"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rs, problems := load(t, map[string]string{tc.file: tc.content})
			if len(problems) != 0 {
				t.Fatalf("load problems: %v", problems)
			}
			got := Validate(rs, "design", vocab)
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatalf("Validate = %v, want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].Code != CodeFile || !strings.Contains(got[0].Message, tc.want) {
				t.Fatalf("Validate = %v, want one roles.file containing %q", got, tc.want)
			}
		})
	}
}

// ADR-0250 §4: the four baseline role files, flai's, this repository's, and
// the template's, name only entries their launchers serve.
func TestShippedRolesNameOnlyServedTriggers(t *testing.T) {
	for _, dir := range []string{"baseline", "../../../design/workflows/roles", templateRoles} {
		for _, name := range baselineNames {
			data, err := os.ReadFile(filepath.Join(dir, name+".md"))
			if err != nil {
				t.Fatal(err)
			}
			r, p := Parse("design/workflows/roles/"+name+".md", string(data))
			if p != nil {
				t.Fatalf("%s/%s: %v", dir, name, p)
			}
			for _, got := range Validate([]Role{r}, "design", Vocabulary{}) {
				if strings.Contains(got.Message, "launcher") || strings.Contains(got.Message, "no item to run on") {
					t.Errorf("%s/%s: %s", dir, name, got)
				}
			}
		}
	}
}

// S-0536 (ADR-0209 §1, ADR-0211): orchestrator.md and its template copy
// name the orchestrator's trigger events, one entry a line, and validate
// clean.
func TestShippedOrchestratorNamesItsTriggerEvents(t *testing.T) {
	for _, dir := range []string{"../../../design/workflows/roles", templateRoles} {
		data, err := os.ReadFile(filepath.Join(dir, "orchestrator.md"))
		if err != nil {
			t.Fatal(err)
		}
		r, p := Parse("design/workflows/roles/orchestrator.md", string(data))
		if p != nil {
			t.Fatalf("%s: %v", dir, p)
		}
		if !slices.Equal(r.Trigger, orchestratorTriggers(13, 1)) {
			t.Errorf("%s: trigger = %+v", dir, r.Trigger)
		}
		if got := Validate([]Role{r}, "design", Vocabulary{}); len(got) != 0 {
			t.Errorf("%s: Validate = %v, want none", dir, got)
		}
	}
}

// S-0536 (ADR-0209 §1): any role may name orchestration.schedule as its
// schedule.
func TestOrchestrationScheduleIsASchedule(t *testing.T) {
	rs, problems := load(t, map[string]string{"analyzer.md": edit(t, analyzerFile, "{schedule: analysis.schedule}", "{schedule: orchestration.schedule}")})
	if len(problems) != 0 {
		t.Fatalf("load problems: %v", problems)
	}
	if got := Validate(rs, "design", vocab); len(got) != 0 {
		t.Errorf("Validate = %v, want none", got)
	}
}

func TestValidateReportsDuplicateNamesAndVerbs(t *testing.T) {
	other := edit(t, edit(t, plannerFile, "name: planner", "name: replanner"), "action: plan", "action: replan")
	rs, _ := load(t, map[string]string{"planner.md": plannerFile, "replanner.md": other})
	got := Validate(rs, "design", vocab)
	if len(got) != 1 || got[0].Code != CodeFile || got[0].Line != 6 || !strings.Contains(got[0].Message, "role plan is also design/workflows/roles/planner.md's") {
		t.Errorf("Validate = %v, want the second file's duplicate role", got)
	}
}

// ADR-0433 §1: the delegate's host action and its verb are its own. A role
// file of another name that claims either is reported once, whether the
// project has a delegate.md or runs the baseline.
func TestValidateKeepsTheDelegatesActionAndVerb(t *testing.T) {
	reviewer := asDefined(t, plannerFile)
	action := edit(t, reviewer, "action: review", "action: delegate")
	verb := edit(t, reviewer, "role: review", "role: decide")
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  string
	}{
		{"the action, with no delegate.md", map[string]string{"reviewer.md": action}, "action delegate is the delegate's; give the role an action of its own"},
		{"the action, beside delegate.md", map[string]string{"delegate.md": delegateFile(t), "reviewer.md": action}, "action delegate is the delegate's; give the role an action of its own"},
		{"the verb, with no delegate.md", map[string]string{"reviewer.md": verb}, "role decide is the delegate's; give the role a verb of its own"},
		{"the verb, beside delegate.md", map[string]string{"delegate.md": delegateFile(t), "reviewer.md": verb}, "role decide is also design/workflows/roles/delegate.md's"},
		{"the verb, in a file before delegate.md", map[string]string{"delegate.md": delegateFile(t), "auditor.md": edit(t, verb, "name: reviewer", "name: auditor")}, "role decide is the delegate's; give the role a verb of its own"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rs, problems := load(t, tc.files)
			if len(problems) != 0 {
				t.Fatalf("load problems: %v", problems)
			}
			got := Validate(rs, "design", vocab)
			if len(got) != 1 || got[0].Code != CodeFile || strings.HasSuffix(got[0].Path, "delegate.md") || !strings.Contains(got[0].Message, tc.want) {
				t.Errorf("Validate = %v, want one roles.file on the other file containing %q", got, tc.want)
			}
		})
	}
}

func TestWorksStoryAllowsAStoryAgentsCalls(t *testing.T) {
	f := edit(t, edit(t, plannerFile, "charge: item\n", "charge: item\nworks_story: true\n"), "  - wait_for_events\n", "  - story_start\n  - task_done\n")
	rs, _ := load(t, map[string]string{"planner.md": f})
	if got := Validate(rs, "design", vocab); len(got) != 0 {
		t.Errorf("Validate = %v, want none", got)
	}
}

func TestNilVocabularySkipsNameChecks(t *testing.T) {
	f := edit(t, edit(t, plannerFile, "  - wait_for_events\n", "  - some_future_tool\n"), "mcp__flai__item_move]", "mcp__flai__item_move, mcp__flai__some_other]")
	rs, _ := load(t, map[string]string{"planner.md": f})
	if got := Validate(rs, "design", Vocabulary{}); len(got) != 0 {
		t.Errorf("Validate = %v, want none with a nil vocabulary", got)
	}
}

func TestDesignFolderFromTheManifest(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "docs", "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f := edit(t, analyzerFile, "'{design}/analysis/'", "'docs/design/workflows/'")
	if err := os.WriteFile(filepath.Join(dir, "analyzer.md"), []byte(f), 0o644); err != nil {
		t.Fatal(err)
	}
	rs, problems, err := Load(root, "docs/design")
	if err != nil || len(problems) != 0 || len(rs) != 1 || rs[0].Path != "docs/design/workflows/roles/analyzer.md" {
		t.Fatalf("Load = %v, %v, %v", rs, problems, err)
	}
	got := Validate(rs, "docs/design", vocab)
	if len(got) != 1 || !strings.Contains(got[0].Message, "docs/design/workflows/") {
		t.Errorf("Validate = %v, want the files entry reaching docs/design/workflows/", got)
	}
}

// ADR-0250 §1: a role file's start is read from its front matter, and its
// Start prompt section from its additions, with the heading's line, and
// both validate clean when they name only the run's fields.
func TestStartAndItsAdditionsAreRead(t *testing.T) {
	f := edit(t, edit(t, plannerFile, "charge: item\n", "charge: item\nstart: |\n  You are {{.Name}}; plan {{.Item}}.\n"),
		"Plan small.\n", "Plan small.\n\n### Start prompt\n\nPlan {{.Kind}} {{.Item}} small.\n")
	rs, problems := load(t, map[string]string{"planner.md": f})
	if len(problems) != 0 {
		t.Fatalf("load problems: %v", problems)
	}
	if got := Validate(rs, "design", vocab); len(got) != 0 {
		t.Fatalf("Validate = %v, want none", got)
	}
	r := rs[0]
	if r.Start != "You are {{.Name}}; plan {{.Item}}.\n" || r.Lines["start"] != 21 {
		t.Errorf("start %q at line %d", r.Start, r.Lines["start"])
	}
	if r.StartAdditions != "Plan {{.Kind}} {{.Item}} small." || r.StartAdditionsLine != 53 {
		t.Errorf("start additions %q at line %d", r.StartAdditions, r.StartAdditionsLine)
	}
	if got, err := r.RenderStart("design", StartFields{Name: "planner-S-0001", Item: "S-0001", Kind: "story"}); err != nil || got != "You are planner-S-0001; plan S-0001.\n\nPlan story S-0001 small." {
		t.Errorf("RenderStart = %q, %v", got, err)
	}
	if p, _ := Parse(r.Path, plannerFile); p.Start != "" || p.StartAdditions != "" || p.StartAdditionsLine != 0 {
		t.Errorf("a file with neither: start %q, additions %q at %d", p.Start, p.StartAdditions, p.StartAdditionsLine)
	}
}

// ADR-0304 §1, §5: when: {to: <state>} reads as the condition to and the
// state, on a trigger and on a call, and the old names to-review and
// to-backlog read as {to: review} and {to: backlog}, with no finding.
func TestToNamesTheStateAMoveGoesTo(t *testing.T) {
	for _, tc := range []struct{ name, trigger, call string }{
		{"the mapping", "  - {event: moved, when: {to: review}}\n", "  - {call: item_move, when: {to: backlog}}\n"},
		{"the old names", "  - {event: moved, when: to-review}\n", "  - {call: item_move, when: to-backlog}\n"},
		{"a block mapping", "  - event: moved\n    when:\n      to: review\n", "  - call: item_move\n    when:\n      to: backlog\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := edit(t, plannerFile, "  - asked\n", "  - asked\n"+tc.trigger)
			f = edit(t, f, "  - {call: item_move, when: {to: backlog}}\n", tc.call)
			f = asDefined(t, f)
			r, p := Parse("design/workflows/roles/reviewer.md", f)
			if p != nil {
				t.Fatalf("Parse: %s", p)
			}
			if got := r.Trigger[1]; got.When != CondTo || got.To != "review" || got.Event != "moved" {
				t.Errorf("trigger = %+v, want moved when to review", got)
			}
			move := r.Tools[slices.IndexFunc(r.Tools, func(c Call) bool { return c.Call == "item_move" })]
			if move.When != CondTo || move.To != "backlog" {
				t.Errorf("item_move entry = %+v, want when to backlog", move)
			}
			if got := Validate([]Role{r}, "design", vocab); len(got) != 0 {
				t.Errorf("Validate = %v, want none", got)
			}
		})
	}
}

// ADR-0304 §1: to with no argument, a when of two conditions, and an
// argument on a condition other than to are roles.file on the entry's line.
func TestToTakesOneArgumentAndNoOtherConditionDoes(t *testing.T) {
	for _, tc := range []struct{ name, when, want string }{
		{"to alone", "to", "condition to takes the state the move goes to; write when: {to: <state>}"},
		{"to with an empty argument", "{to: }", "condition to takes the state the move goes to"},
		{"to with a list", "{to: [review, done]}", "condition to takes the state the move goes to"},
		{"two conditions", "{to: review, draft-changed: x}", "when names one condition"},
		{"an argument on another condition", "{draft-changed: x}", "condition draft-changed takes no argument, and only to does; write when: draft-changed, or {to: <state>}"},
		{"a list", "[to, review]", "when is a condition's name, or {to: <state>}"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, p := Parse("design/workflows/roles/planner.md", edit(t, plannerFile, "{event: edited, when: stale-figures}", "{event: moved, when: "+tc.when+"}"))
			if p == nil || p.Code != CodeFile || p.Line != 13 || !strings.Contains(p.Message, tc.want) {
				t.Errorf("Parse = %v, want %s at line 13 saying %q", p, CodeFile, tc.want)
			}
		})
		t.Run(tc.name+" on a call", func(t *testing.T) {
			_, p := Parse("design/workflows/roles/planner.md", edit(t, plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: "+tc.when+"}"))
			if p == nil || p.Code != CodeFile || p.Line != 26 || !strings.Contains(p.Message, tc.want) {
				t.Errorf("Parse = %v, want %s at line 26 saying %q", p, CodeFile, tc.want)
			}
		})
	}
}

// verifyingBoard is a workflow with a state of its own, verifying, between
// in-progress and review, and checking as an old name of review.
const verifyingBoard = `---
title: Board
updated: 2026-11-15
status: active
states:
  - {name: backlog, kind: queue, initial: true, order: true}
  - {name: ready, kind: queue, order: true, limit: true}
  - {name: in-progress, kind: active, limit: true}
  - {name: verifying, kind: waiting}
  - {name: review, kind: waiting, limit: true, aliases: [checking]}
  - {name: done, kind: accepted}
transitions:
  - {from: backlog, to: ready}
  - {from: ready, to: in-progress}
  - {from: in-progress, to: verifying}
  - {from: verifying, to: review}
  - {from: review, to: done}
---
`

// ADR-0304 §2, §4: to's state is checked against the workflow the project
// runs, the baseline when none is given: a trigger on a state the workflow
// has is clean, whatever its kind, one it lacks or names by an old name is
// roles.file, and a call naming any state but the initial one is
// roles.grant.
func TestToIsCheckedAgainstTheWorkflow(t *testing.T) {
	w, wp := workflow.Parse("design/workflows/board.md", verifyingBoard)
	if wp != nil {
		t.Fatalf("workflow.Parse: %s", wp)
	}
	own := vocab
	own.Workflow = &w
	trigger := func(state string) string {
		return asDefined(t, edit(t, plannerFile, "  - asked\n", "  - asked\n  - {event: moved, when: {to: "+state+"}}\n"))
	}
	call := func(state string) string {
		return asDefined(t, edit(t, plannerFile, "{call: item_move, when: {to: backlog}}", "{call: item_move, when: {to: "+state+"}}"))
	}
	cases := []struct {
		name, content string
		v             Vocabulary
		code          string // "" for clean
		line          int
		want          string
	}{
		{"a trigger on the project's own state", trigger("verifying"), own, "", 0, ""},
		{"a trigger on the project's own state against the baseline", trigger("verifying"), vocab, CodeFile, 13,
			`{event: moved, when: {to: verifying}}: state "verifying" is none of the workflow's states, backlog, ready, in-progress, review, done, cancelled; name one of them (ADR-0304 §2)`},
		{"a trigger on review against both", trigger("review"), own, "", 0, ""},
		{"a trigger on a state neither has", trigger("archived"), own, CodeFile, 13,
			`state "archived" is none of the workflow's states, backlog, ready, in-progress, verifying, review, done; name one of them`},
		{"a trigger on an old name", trigger("checking"), own, CodeFile, 13,
			"state checking is an old name of review, and a move names the state by its name; write {to: review}"},
		{"a call to the initial state", call("backlog"), own, "", 0, ""},
		{"a call to the project's own state", call("verifying"), own, CodeGrant, 26, "item_move when {to: verifying} allows a move to verifying, and on a call to names only the workflow's initial state, backlog"},
		{"a call to the project's own state against the baseline", call("verifying"), vocab, CodeFile, 26, `item_move when {to: verifying}: state "verifying" is none of the workflow's states`},
		{"a call to ready", call("ready"), own, CodeGrant, 26, "a move to ready is to-ready's, in the permissions entry for roles.reviewer.permissions.promote_to_ready"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r, p := Parse("design/workflows/roles/reviewer.md", tc.content)
			if p != nil {
				t.Fatalf("Parse: %s", p)
			}
			got := Validate([]Role{r}, "design", tc.v)
			if tc.code == "" {
				if len(got) != 0 {
					t.Errorf("Validate = %v, want none", got)
				}
				return
			}
			if len(got) != 1 || got[0].Code != tc.code || got[0].Line != tc.line || !strings.Contains(got[0].Message, tc.want) {
				t.Errorf("Validate = %v, want one %s at line %d saying %q", got, tc.code, tc.line, tc.want)
			}
		})
	}
}

// ADR-0304 §1: a trigger entry and a call's condition read as a role file
// writes them, to with its state as a mapping.
func TestEntriesReadAsTheFileWritesThem(t *testing.T) {
	for _, tc := range []struct {
		t    Trigger
		want string
	}{
		{Trigger{Kind: TriggerEvent, Event: "moved", When: CondTo, To: "review"}, "{event: moved, when: {to: review}}"},
		{Trigger{Kind: TriggerEvent, Event: "edited", When: "stale-figures"}, "{event: edited, when: stale-figures}"},
		{Trigger{Kind: TriggerEvent, Event: "moved"}, "{event: moved}"},
		{Trigger{Kind: TriggerSchedule, Schedule: "planning.schedule", When: CondEachReadyStory}, "{schedule: planning.schedule, when: each-ready-story}"},
		{Trigger{Kind: TriggerAsked}, "asked"},
	} {
		if got := tc.t.String(); got != tc.want {
			t.Errorf("%+v.String() = %q, want %q", tc.t, got, tc.want)
		}
	}
	for _, tc := range []struct {
		c    Call
		want string
	}{
		{Call{Call: "item_move", When: CondTo, To: "backlog"}, "{to: backlog}"},
		{Call{Call: "item_new", When: "draft-only"}, "draft-only"},
		{Call{Call: "inbox"}, ""},
	} {
		if got := tc.c.WhenText(); got != tc.want {
			t.Errorf("%+v.WhenText() = %q, want %q", tc.c, got, tc.want)
		}
	}
}

// S-0874: a role file may name its indicator, a hue and an icon from their
// vocabularies and a label, and the role carries it; a file with none has
// none.
func TestAnIndicatorParses(t *testing.T) {
	r, p := Parse("design/workflows/roles/planner.md", edit(t, plannerFile, "charge: item\n", "charge: item\nindicator:\n  hue: blue\n  icon: brain\n  label: planning\n"))
	if p != nil {
		t.Fatal(p)
	}
	if r.Indicator == nil || *r.Indicator != (Indicator{Hue: "blue", Icon: "brain", Label: "planning"}) {
		t.Fatalf("indicator = %+v, want the blue brain labelled planning", r.Indicator)
	}
	for key, want := range map[string]int{"indicator": 21, "indicator.hue": 22, "indicator.icon": 23, "indicator.label": 24} {
		if got := r.Lines[key]; got != want {
			t.Errorf("line of %s = %d, want %d", key, got, want)
		}
	}
	if got := Validate([]Role{r}, "design", vocab); len(got) != 0 {
		t.Errorf("Validate = %v, want none", got)
	}
	if r, _ := Parse("design/workflows/roles/planner.md", plannerFile); r.Indicator != nil {
		t.Errorf("a file with no indicator has %+v", r.Indicator)
	}
}

// ADR-0357 §3: helm, the ship's wheel the deploying indicator draws, is an
// icon a role file may name too.
func TestARoleMayNameTheHelm(t *testing.T) {
	r, p := Parse("design/workflows/roles/planner.md", edit(t, plannerFile, "charge: item\n", "charge: item\nindicator:\n  hue: blue\n  icon: helm\n  label: steering\n"))
	if p != nil {
		t.Fatal(p)
	}
	if got := Validate([]Role{r}, "design", vocab); len(got) != 0 {
		t.Errorf("Validate = %v, want none", got)
	}
}

// S-0874: an indicator that is empty, names a hue or an icon outside its
// vocabulary, or has no label is a roles.file problem at the line of its
// key, or of indicator when the key is absent.
func TestValidateReportsABadIndicator(t *testing.T) {
	cases := []struct {
		name, indicator string
		line            int
		want            string
	}{
		{"unknown hue", "indicator: {hue: teal, icon: brain, label: planning}\n", 21, `indicator hue "teal" is none of blue, green, yellow, orange, red, purple, grey`},
		{"unknown icon", "indicator:\n  hue: blue\n  icon: lightbulb\n  label: planning\n", 23, `indicator icon "lightbulb" is none of brain, pencil,`},
		{"empty label", "indicator:\n  hue: blue\n  icon: brain\n  label: \"  \"\n", 24, "indicator needs label"},
		{"no label", "indicator:\n  hue: blue\n  icon: brain\n", 21, "indicator needs label"},
		{"no hue", "indicator:\n  icon: brain\n  label: planning\n", 21, "indicator needs hue; name one of blue,"},
		{"no icon", "indicator: {hue: blue, label: planning}\n", 21, "indicator needs icon; name one of brain,"},
		{"empty", "indicator:\n", 21, "indicator is empty"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rs, problems := load(t, map[string]string{"planner.md": edit(t, plannerFile, "charge: item\n", "charge: item\n"+tc.indicator)})
			if len(problems) != 0 {
				t.Fatalf("load problems: %v", problems)
			}
			got := Validate(rs, "design", vocab)
			if len(got) != 1 {
				t.Fatalf("Validate = %v, want one problem", got)
			}
			if p := got[0]; p.Code != CodeFile || p.Path != "design/workflows/roles/planner.md" || p.Line != tc.line || !strings.Contains(p.Message, tc.want) {
				t.Errorf("problem = %s, want %s at line %d containing %q", p, CodeFile, tc.line, tc.want)
			}
		})
	}
}

// S-0874: an indicator key outside hue, icon, and label keeps the file
// from parsing, as any unknown key does.
func TestAnIndicatorWithAnUnknownKeyDoesNotParse(t *testing.T) {
	_, p := Parse("design/workflows/roles/planner.md", edit(t, plannerFile, "charge: item\n", "charge: item\nindicator: {hue: blue, icon: brain, label: planning, pulse: true}\n"))
	if p == nil || p.Code != CodeFile || p.Line != 21 || !strings.Contains(p.Message, "does not parse") {
		t.Errorf("problem = %v, want roles.file at line 21 saying the front matter does not parse", p)
	}
}

// S-0970: use_kluster, manage_deployments, run_scripts, and run_commands are
// the assistant's alone: another role's file that declares one is roles.grant,
// as is scripts: true or writes: true (S-0972) under another permission, and a kluster call named
// plainly, outside its permission.
func TestTheAssistantsPermissionsAreItsAlone(t *testing.T) {
	assistant, ok := BaselineFor("design", "assist")
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	found := func(r Role) string {
		var out []string
		for _, p := range Validate([]Role{r}, "design", Vocabulary{}) {
			out = append(out, p.Code+": "+p.Message)
		}
		return strings.Join(out, "\n")
	}
	if got := found(assistant); got != "" {
		t.Errorf("the baseline: %s", got)
	}
	plain := assistant
	plain.Commands = append(slices.Clone(assistant.Commands), Call{Call: "flai kluster down"})
	if got := found(plain); !strings.Contains(got, CodeGrant+": flai kluster down named plainly allows flai kluster down, which only the operator's settings allow; name it plainly in the permissions entry for roles.assistant.permissions.use_kluster") {
		t.Errorf("flai kluster down named plainly: %q", got)
	}
	astray := assistant
	astray.Permissions = []Permission{{Setting: "roles.assistant.permissions.use_kluster", Scripts: true}}
	if got := found(astray); !strings.Contains(got, CodeGrant+": scripts: true stands under roles.assistant.permissions.use_kluster, and only run_scripts allows running a script file") {
		t.Errorf("scripts under use_kluster: %q", got)
	}
	astray.Permissions = []Permission{{Setting: "roles.assistant.permissions.run_scripts", Writes: true}}
	if got := found(astray); !strings.Contains(got, CodeGrant+": writes: true stands under roles.assistant.permissions.run_scripts, and only run_commands allows a shell command's writes") {
		t.Errorf("writes under run_scripts: %q", got)
	}
	curator, _ := BaselineFor("design", "curate")
	curator.Permissions = []Permission{{Setting: "roles.curator.permissions.use_kluster", Commands: []Call{{Call: "flai kluster up"}}}}
	if got := found(curator); !strings.Contains(got, CodeGrant+": permission use_kluster is the assistant's alone, so no setting grants it to curator") {
		t.Errorf("the curator's use_kluster: %q", got)
	}
	curator.Permissions = []Permission{{Setting: "roles.curator.permissions.run_commands", Writes: true}}
	if got := found(curator); !strings.Contains(got, CodeGrant+": permission run_commands is the assistant's alone, so no setting grants it to curator") {
		t.Errorf("the curator's run_commands: %q", got)
	}
}

// S-0973: git clone and flai import are granted to the assistant alone, in
// its permissions entry for import_projects, each under under-import-root;
// anywhere else, or plainly, each is roles.grant, as any other git command
// is under any setting.
func TestCloningAndImportingAreTheAssistantsUnderAnImportRoot(t *testing.T) {
	base, ok := BaselineFor("design", "assist")
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	const importing, scripts = "roles.assistant.permissions.import_projects", "roles.assistant.permissions.run_scripts"
	under := func(call string) Call { return Call{Call: call, When: CondUnderImportRoot} }
	for _, c := range []struct {
		name, setting string
		call          Call
		want          string
	}{
		{"a clone under the condition", importing, under("git clone"), ""},
		{"an import under the condition", importing, under("flai import"), ""},
		{"a clone named plainly", importing, Call{Call: "git clone"}, CodeGrant + ": git clone named plainly allows git clone, which only the operator's settings allow; name it under under-import-root in the permissions entry for " + importing},
		{"an import named plainly", importing, Call{Call: "flai import"}, CodeGrant + ": flai import named plainly allows flai import"},
		{"an import in any form", importing, Call{Call: "flai import *"}, CodeGrant + ": flai import * named plainly allows flai import"},
		{"a clone under another setting", scripts, under("git clone"), CodeGrant + ": git clone when under-import-root is gated by import_projects but is named under run_scripts"},
		{"a clone under no setting", "", under("git clone"), CodeGrant + ": git clone when under-import-root is gated by import_projects but is named outside any permission"},
		{"another git command", importing, Call{Call: "git reset"}, CodeGrant + ": git reset names git, of which a role file grants only git clone"},
		{"a push under the condition", importing, under("git push"), CodeFile + ": condition under-import-root does not qualify git push"},
		{"another command under the condition", importing, under("flai plan"), CodeFile + ": condition under-import-root does not qualify flai plan; it qualifies git clone, flai import"},
	} {
		r := base
		r.Permissions = nil
		if c.setting == "" {
			r.Commands = append(slices.Clone(base.Commands), c.call)
		} else {
			r.Permissions = []Permission{{Setting: c.setting, Commands: []Call{c.call}}}
		}
		r.Definition.Tools = nil
		var got []string
		for _, p := range Validate([]Role{r}, "design", Vocabulary{}) {
			if p.Code != CodeDefinition {
				got = append(got, p.Code+": "+p.Message)
			}
		}
		if said := strings.Join(got, "\n"); (c.want == "") != (said == "") || !strings.Contains(said, c.want) {
			t.Errorf("%s: %q, want %q", c.name, said, c.want)
		}
	}
	curator, _ := BaselineFor("design", "curate")
	curator.Permissions = []Permission{{Setting: "roles.curator.permissions.import_projects", Commands: []Call{under("git clone")}}}
	if got := Validate([]Role{curator}, "design", Vocabulary{}); len(got) != 1 || !strings.Contains(got[0].Message, "permission import_projects is the assistant's alone") {
		t.Errorf("the curator's import_projects: %v", got)
	}
	tools := base
	tools.Tools = append(slices.Clone(base.Tools), under("git clone"))
	if got := Validate([]Role{tools}, "design", Vocabulary{}); len(got) != 1 || !strings.Contains(got[0].Message, "git clone is a command; list it under commands") {
		t.Errorf("git clone under tools: %v", got)
	}
}

// S-0974: release_publish, flai release --pending, git push, and git remote
// add are granted to the assistant alone, in its permissions entry for
// publish_repos, each but the first under its condition; anywhere else, or
// plainly, each is roles.grant, and the other ways to the remote still are
// under any setting.
func TestPublishingAndPushingAreTheAssistantsUnderPublishRepos(t *testing.T) {
	base, ok := BaselineFor("design", "assist")
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	const publishing, scripts = "roles.assistant.permissions.publish_repos", "roles.assistant.permissions.run_scripts"
	outside := func(call string) Call { return Call{Call: call, When: CondOutsideProject} }
	pending := Call{Call: "flai release", When: CondPendingOnly}
	for _, c := range []struct {
		name, setting string
		call          Call
		want          string
	}{
		{"a push outside the project", publishing, outside("git push"), ""},
		{"a remote outside the project", publishing, outside("git remote add"), ""},
		{"a pending release", publishing, pending, ""},
		{"a push named plainly", publishing, Call{Call: "git push"}, CodeGrant + ": git push named plainly allows git push, which only the operator's settings allow; name it under outside-project in the permissions entry for " + publishing},
		{"a remote named plainly", publishing, Call{Call: "git remote add"}, CodeGrant + ": git remote add named plainly"},
		{"a release named plainly", publishing, Call{Call: "flai release"}, CodeGrant + ": flai release reaches flai release any form but --evaluate, which no setting allows"},
		{"a push under another setting", scripts, outside("git push"), CodeGrant + ": git push when outside-project is gated by publish_repos but is named under run_scripts"},
		{"a release under no setting", "", pending, CodeGrant + ": flai release when pending-only is gated by publish_repos but is named outside any permission"},
		{"another git command", publishing, outside("git reset"), CodeGrant + ": git reset names git, of which a role file grants only git clone, git push, git remote add, git add, git commit, git tag, git fetch, git ls-remote, git switch, git checkout, git merge, git pull, to the assistant"},
		{"another command on remotes", publishing, outside("git remote set-url"), CodeGrant + ": git remote set-url names git"},
		{"flai push", publishing, Call{Call: "flai push"}, CodeGrant + ": flai push is never granted"},
		{"flai forge push", publishing, Call{Call: "flai forge push"}, CodeGrant + ": flai forge push is never granted"},
	} {
		r := base
		r.Permissions, r.Definition.Tools = nil, nil
		if c.setting == "" {
			r.Commands = append(slices.Clone(base.Commands), c.call)
		} else {
			r.Permissions = []Permission{{Setting: c.setting, Commands: []Call{c.call}}}
		}
		var got []string
		for _, p := range Validate([]Role{r}, "design", Vocabulary{}) {
			if p.Code != CodeDefinition {
				got = append(got, p.Code+": "+p.Message)
			}
		}
		if said := strings.Join(got, "\n"); (c.want == "") != (said == "") || !strings.Contains(said, c.want) {
			t.Errorf("%s: %q, want %q", c.name, said, c.want)
		}
	}
	r := base
	r.Definition.Tools = []string{"Bash", "mcp__flai__release_publish"}
	r.Permissions = []Permission{{Setting: publishing, Tools: []Call{{Call: "release_publish"}}}}
	if got := Validate([]Role{r}, "design", Vocabulary{}); len(got) != 0 {
		t.Errorf("release_publish under publish_repos: %v", got)
	}
	r.Definition.Tools = []string{"Bash"}
	r.Permissions = []Permission{{Setting: scripts, Tools: []Call{{Call: "release_publish"}}}}
	if got := Validate([]Role{r}, "design", Vocabulary{}); len(got) != 1 || got[0].Code != CodeGrant || !strings.Contains(got[0].Message, "plainly in the permissions entry for "+publishing) {
		t.Errorf("release_publish under run_scripts: %v", got)
	}
	curator, _ := BaselineFor("design", "curate")
	curator.Permissions = []Permission{{Setting: "roles.curator.permissions.publish_repos", Commands: []Call{outside("git push")}}}
	if got := Validate([]Role{curator}, "design", Vocabulary{}); len(got) != 1 || !strings.Contains(got[0].Message, "permission publish_repos is the assistant's alone") {
		t.Errorf("the curator's publish_repos: %v", got)
	}
}

// S-0976: git add, git commit, and git tag are granted to the assistant
// alone, in its permissions entry for commit_repos, with git fetch,
// ls-remote, switch, checkout, merge, and pull (S-0981), and npm, pnpm, and
// yarn publish in the one for publish_packages, each under outside-project;
// plainly, under another setting, or in another role's file each is
// roles.grant, and neither permission grants the other's calls, or a push,
// which share the condition.
func TestCommittingAndPublishingPackagesAreTheAssistantsEachUnderItsPermission(t *testing.T) {
	base, ok := BaselineFor("design", "assist")
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	under := func(p string) string { return "roles.assistant.permissions." + p }
	outside := func(call string) Call { return Call{Call: call, When: CondOutsideProject} }
	// found is what Validate says of r but for its definition's tools
	found := func(r Role) string {
		var got []string
		for _, p := range Validate([]Role{r}, "design", Vocabulary{}) {
			if p.Code != CodeDefinition {
				got = append(got, p.Code+": "+p.Message)
			}
		}
		return strings.Join(got, "\n")
	}
	granting := func(setting string, call Call) Role {
		r := base
		r.Permissions, r.Definition.Tools = nil, nil
		if setting == "" {
			r.Commands = append(slices.Clone(base.Commands), call)
		} else {
			r.Permissions = []Permission{{Setting: setting, Commands: []Call{call}}}
		}
		return r
	}
	curator, _ := BaselineFor("design", "curate")
	for _, g := range []struct{ call, perm, other string }{
		{"git add", "commit_repos", "publish_packages"},
		{"git commit", "commit_repos", "publish_packages"},
		{"git tag", "commit_repos", "publish_packages"},
		{"git fetch", "commit_repos", "publish_packages"},
		{"git ls-remote", "commit_repos", "publish_packages"},
		{"git switch", "commit_repos", "publish_packages"},
		{"git checkout", "commit_repos", "publish_packages"},
		{"git merge", "commit_repos", "publish_packages"},
		{"git pull", "commit_repos", "publish_packages"},
		{"npm publish", "publish_packages", "commit_repos"},
		{"pnpm publish", "publish_packages", "commit_repos"},
		{"yarn publish", "publish_packages", "commit_repos"},
	} {
		call, own := g.call, under(g.perm)
		gated := CodeGrant + ": " + call + " when outside-project is gated by " + g.perm + " but is named "
		for _, c := range []struct {
			name, setting string
			call          Call
			want          string
		}{
			{"outside the project", own, outside(call), ""},
			{"named plainly", own, Call{Call: call}, CodeGrant + ": " + call + " named plainly allows " + call + ", which only the operator's settings allow; name it under outside-project in the permissions entry for " + own},
			{"under publish_repos", under("publish_repos"), outside(call), gated + "under publish_repos; move it into the permissions entry whose setting is " + own},
			{"under " + g.other, under(g.other), outside(call), gated + "under " + g.other},
			{"under run_scripts", under("run_scripts"), outside(call), gated + "under run_scripts"},
			{"under no setting", "", outside(call), gated + "outside any permission"},
			{"under another condition", own, Call{Call: call, When: CondUnderImportRoot}, CodeFile + ": condition under-import-root does not qualify " + call},
		} {
			if said := found(granting(c.setting, c.call)); (c.want == "") != (said == "") || !strings.Contains(said, c.want) {
				t.Errorf("%s %s: %q, want %q", call, c.name, said, c.want)
			}
		}
		other := curator
		other.Permissions = []Permission{{Setting: "roles.curator.permissions." + g.perm, Commands: []Call{outside(call)}}}
		if said := found(other); !strings.Contains(said, CodeGrant+": permission "+g.perm+" is the assistant's alone, so no setting grants it to curator") {
			t.Errorf("the curator's %s: %q", call, said)
		}
		if f, ok := Forbids(call, "", Role{WorksStory: true}); !ok || f.Call != call || !strings.Contains(f.Form, "in this project") {
			t.Errorf("Forbids(%s) = %+v, %v; want it forbidden in this project", call, f, ok)
		}
		if f, ok := Forbids(call, CondOutsideProject, Role{}); ok {
			t.Errorf("Forbids(%s, outside-project) = %+v, want it clear", call, f)
		}
	}
	for _, p := range []string{"commit_repos", "publish_packages"} {
		if said := found(granting(under(p), outside("git push"))); !strings.Contains(said, CodeGrant+": git push when outside-project is gated by publish_repos but is named under "+p) {
			t.Errorf("a push under %s: %q", p, said)
		}
	}
	// no other command of a package manager is granted, under any condition
	for _, call := range []string{"npm install", "npm version", "npm unpublish", "pnpm version", "yarn version"} {
		for _, c := range []Call{outside(call), {Call: call}} {
			want := CodeGrant + ": " + call + " names a package manager, of which a role file grants only npm publish, pnpm publish, yarn publish, to the assistant"
			if said := found(granting(under("publish_packages"), c)); !strings.Contains(said, want) {
				t.Errorf("%s when %q: %q, want %q", call, c.When, said, want)
			}
		}
	}
	tools := base
	tools.Tools = append(slices.Clone(base.Tools), outside("npm publish"))
	if said := found(tools); !strings.Contains(said, "npm publish is a command; list it under commands") {
		t.Errorf("npm publish under tools: %q", said)
	}
}
