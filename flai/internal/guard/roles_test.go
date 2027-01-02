package guard

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// reviewerFile is a role a project defines: the reviewer, role review. Its
// release_publish, story_start, flai queue *, and the orchestrator's publish
// setting are entries flai check reports as roles.grant, which the guard
// never grants. Its item_move names the state as a role file writes it now,
// and its flai move by the old name, to-backlog, which flai reads as the same
// (ADR-0304 §5).
const reviewerFile = `---
title: Reviewer
updated: 2026-10-28
status: active
name: reviewer
role: review
definition:
  description: Reviews.
  tools: [Read, Edit, mcp__flai__thread_open]
action: review
trigger: [asked]
item: none
tools:
  - thread_open
  - {call: item_move, when: {to: backlog}}
  - {call: thread_reply, when: own-thread}
  - release_publish
  - story_start
commands:
  - flai issue new
  - {call: flai move, when: to-backlog}
  - flai touches *
  - flai queue
  - flai queue *
files: ["{design}/reviews/"]
permissions:
  - setting: roles.reviewer.permissions.promote_to_ready
    tools: [{call: item_move, when: to-ready}]
    commands: [{call: flai move, when: to-ready}]
  - setting: roles.reviewer.permissions.answer_threads
    tools: [{call: thread_reply, when: answer-threads}]
  - setting: orchestration.permissions.publish
    tools: [release_publish]
---

The reviewer reviews.

<!-- system-flow:end-of-baseline -->

## Project additions
`

// reviewerPath is where the reviewer's file is, under the design folder.
const reviewerPath = "design/workflows/roles/reviewer.md"

// reviewer is a guard in the reviewer's session in a project at root, its
// threads told apart by reviewerOpeners, under its own permissions p.
func reviewer(t *testing.T, root string, p manifest.Permissions) Guard {
	t.Helper()
	r, problem := roles.Parse(reviewerPath, reviewerFile)
	if problem != nil {
		t.Fatal(problem)
	}
	return Guard{Commands: append(slices.Clone(g.Commands), "queue"), Role: "review", RoleFile: &r, RolePermissions: p,
		Root: root, Design: "design", Opener: reviewerOpeners}
}

// reviewerOpeners knows TH-0001, which the reviewer opened, and TH-0002,
// which the operator opened.
func reviewerOpeners(id string) (string, error) {
	switch id {
	case "TH-0001":
		return "reviewer", nil
	case "TH-0002":
		return "alex", nil
	}
	return "", errors.New(id + " not found")
}

// roleTool, roleShell, and roleWrite are the reviewer's own call of a flai
// tool, a command line, and Write on a file.
func roleTool(name string, in Args) Call {
	return Call{Role: "review", Kind: FlaiTool, Tool: name, Args: in}
}

func roleShell(command string) Call { return Call{Role: "review", Kind: Shell, Command: command} }

func roleWrite(file string) Call {
	return Call{Role: "review", Kind: FileWrite, Name: "Write", Path: file}
}

// S-0416, ADR-0207: a role a project defines reads, makes each call its file
// lists under the entry's condition, and is refused every other, naming the
// role, the rule, its file, and thread_open.
func TestADefinedRoleIsHeldToItsFile(t *testing.T) {
	root := t.TempDir()
	rv := reviewer(t, root, manifest.Permissions{})
	for _, c := range []Call{
		roleTool("board", Args{}),
		roleTool("item_get", Args{ID: "S-0001"}),
		roleShell("flai board --json && git log -1 && flai show S-0001"),
		roleTool("thread_open", Args{ID: "S-0001"}),
		roleTool("item_move", Args{ID: "S-0001", To: Backlog}),
		roleTool("thread_reply", Args{ID: "TH-0001"}),
		roleShell("flai issue new x --class defect"),
		roleShell("flai move S-0001 backlog"),
		roleShell("flai touches S-0001 --add flai/x.go && flai touches suggest S-0001"),
		roleShell("flai queue --json"),
	} {
		if v := Decide(rv, c); v.Outcome != Allow {
			t.Errorf("%+v refused: %s", c, v.Reason)
		}
	}
	for _, c := range []struct {
		call    Call
		reason  string
		refused string
	}{
		{roleTool("item_new", Args{Type: "story"}), "the role reviewer cannot call item_new: its role file lists no such call. Ask the operator with thread_open on the item if it needs doing (" + reviewerPath + ", ADR-0207).", "item_new"},
		{roleTool("item_move", Args{ID: "S-0001", To: "review"}), "the role reviewer cannot move S-0001 to review: it may make it only under {to: backlog} (a move to backlog and nowhere else), or to-ready (" + condAllows(t, "to-ready") + ").", "item_move S-0001 review"},
		{roleShell("flai board && flai move S-0001 review"), `the role reviewer cannot run "flai move S-0001 review": it may make it only under {to: backlog} (a move to backlog and nowhere else), or to-ready`, "flai move S-0001 review"},
		{roleTool("thread_reply", Args{ID: "TH-0001", Recommendation: true}), "the role reviewer cannot call thread_reply: it may make it only under own-thread", "thread_reply TH-0001 recommendation"},
		{roleTool("thread_reply", Args{ID: "TH-0002"}), "the role reviewer cannot call thread_reply: it may make it only under own-thread", "thread_reply TH-0002"},
		{roleShell("flai epic new x"), `the role reviewer cannot run "flai epic new x": its role file lists no such call.`, "flai epic new x"},
		{roleShell("git commit -m x"), `the role reviewer cannot run "git commit -m x": it runs only git's reads.`, "git commit -m x"},
		{roleShell("flai queue hold"), `the role reviewer cannot run "flai queue hold": its role file lists no such call.`, "flai queue hold"},
	} {
		v := Decide(rv, c.call)
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, c.reason) || !strings.Contains(v.Reason, "thread_open") || v.Call != c.refused || v.Needs != "" {
			t.Errorf("%+v: %+v", c.call, v)
		}
	}
	// a sub-agent of the role is held as every sub-agent is
	sub := roleTool("item_move", Args{ID: "S-0001", To: Backlog})
	sub.Subagent, sub.Agent = true, "explorer"
	if v := Decide(rv, sub); !strings.Contains(v.Reason, "a sub-agent (explorer) cannot call item_move") {
		t.Errorf("sub-agent: %+v", v)
	}
}

// S-0416: a call a permissions entry lists is refused while the role's own
// setting is off, naming it, and passes once it is on; the orchestrator's
// settings grant the role nothing.
func TestADefinedRolesPermissionIsItsOwnSetting(t *testing.T) {
	root := t.TempDir()
	promote, answer := roleTool("item_move", Args{ID: "S-0001", To: Ready}), roleTool("thread_reply", Args{ID: "TH-0002", Recommendation: true})
	cli := roleShell("flai move S-0001 ready")
	all := manifest.Permissions{PlanBacklogEpics: true, PlanBacklogStories: true, FinalizeDrafts: true, PromoteToReady: true, OrderReady: true, AnswerThreads: manifest.AnswerAutonomous, AcceptReviews: true, Publish: true, EditSubprojects: true}
	off := reviewer(t, root, manifest.Permissions{})
	off.Permissions = all
	setting := "roles.reviewer.permissions." + manifest.PermitPromoteToReady
	for _, c := range []Call{promote, cli} {
		v := Decide(off, c)
		if v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, "it needs "+setting+", which is off") {
			t.Errorf("off: %+v", v)
		}
	}
	if v := Decide(off, answer); v.Outcome != Deny || v.Needs != "roles.reviewer.permissions.answer_threads" {
		t.Errorf("answer off: %+v", v)
	}
	if v := Decide(off, roleTool(ReleasePublish, Args{})); v.Outcome != Deny || !strings.Contains(v.Reason, "lists no such call") {
		t.Errorf("the orchestrator's publish granted the role: %+v", v)
	}

	on := reviewer(t, root, manifest.Permissions{PromoteToReady: true, AnswerThreads: manifest.AnswerRecommend})
	for _, c := range []Call{promote, cli, answer} {
		if v := Decide(on, c); v.Outcome != Allow {
			t.Errorf("on: %+v refused: %s", c, v.Reason)
		}
	}
	// recommend lets it recommend, not answer citing a source
	sourced := roleTool("thread_reply", Args{ID: "TH-0002", Source: "design/system/overview.md"})
	if v := Decide(on, sourced); v.Outcome != Deny || !strings.Contains(v.Reason, "answer-threads") {
		t.Errorf("a sourced answer under recommend: %+v", v)
	}
	on.RolePermissions.AnswerThreads = manifest.AnswerAutonomous
	if v := Decide(on, sourced); v.Outcome != Allow {
		t.Errorf("a sourced answer under autonomous: %+v", v)
	}
	// a move past ready meets the condition, not the setting
	if v := Decide(on, roleTool("item_move", Args{ID: "S-0001", To: "done"})); v.Outcome != Deny || v.Needs != "" {
		t.Errorf("to done: %+v", v)
	}
}

// S-0416: the role edits a file under a folder its file names, with {design}
// the design folder, and no other, however the path is put; an entry flai
// check reports as roles.grant is never granted.
func TestADefinedRoleEditsUnderItsFolderAndNeverGetsAForbiddenCall(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"design/reviews", "design/system"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "design", "system"), filepath.Join(root, "design", "reviews", "out")); err != nil {
		t.Fatal(err)
	}
	rv := reviewer(t, root, manifest.Permissions{Publish: true, AcceptReviews: true})
	for _, file := range []string{filepath.Join(root, "design", "reviews", "r.md"), "design/reviews/new/r.md"} {
		if v := Decide(rv, roleWrite(file)); v.Outcome != Allow {
			t.Errorf("%s refused: %s", file, v.Reason)
		}
	}
	for _, file := range []string{
		filepath.Join(root, "design", "system", "x.md"),
		filepath.Join(root, "design", "reviews"),
		root + "/design/reviews/../system/x.md",
		filepath.Join(root, "design", "reviews", "out", "x.md"),
	} {
		v := Decide(rv, roleWrite(file))
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role reviewer cannot use Write on "+file+": it edits only a file under design/reviews/.") || v.Call != "Write "+file {
			t.Errorf("%s: %+v", file, v)
		}
	}
	// with no design folder given, {design} names no folder
	rv.Design = ""
	if v := Decide(rv, roleWrite(filepath.Join(root, "design", "reviews", "r.md"))); v.Outcome != Deny || !strings.Contains(v.Reason, "names no folder it may edit") {
		t.Errorf("no design folder: %+v", v)
	}
	rv.Design = "design"
	for _, c := range []Call{roleTool(ReleasePublish, Args{}), roleTool("story_start", Args{ID: "S-0001"}), roleShell("flai queue add S-0001 --by reviewer")} {
		if v := Decide(rv, c); v.Outcome != Deny || !strings.Contains(v.Reason, "lists no such call") {
			t.Errorf("never granted: %+v: %+v", c, v)
		}
	}
}

// S-0416: a role whose file is missing or does not parse reads and is
// refused every other call, naming the file or the role and flai check.
func TestADefinedRoleFailsClosed(t *testing.T) {
	root := t.TempDir()
	problem := reviewerPath + " does not parse: front matter does not parse; run flai check"
	broken := Guard{Commands: g.Commands, Role: "review", RoleProblem: problem, Root: root, Design: "design"}
	parsed := reviewer(t, root, manifest.Permissions{PromoteToReady: true})
	parsed.RoleProblem = problem
	missing := Guard{Commands: g.Commands, Role: "review", Root: root, Design: "design"}
	for _, tc := range []struct {
		name  string
		guard Guard
		why   string
	}{
		{"a file that does not parse", broken, problem},
		{"a problem beside a file", parsed, problem},
		{"no file", missing, "no role file defines the role review; run flai check"},
	} {
		for _, c := range []Call{roleTool("board", Args{}), roleShell("flai board && git status"), {Role: "review", Kind: Other, Name: "Read"}} {
			if v := Decide(tc.guard, c); v.Outcome != Allow {
				t.Errorf("%s: read %+v refused: %s", tc.name, c, v.Reason)
			}
		}
		for _, c := range []Call{roleTool("thread_open", Args{ID: "S-0001"}), roleTool("item_move", Args{ID: "S-0001", To: Ready}), roleShell("flai issue new x"), roleWrite(filepath.Join(root, "design", "reviews", "r.md"))} {
			v := Decide(tc.guard, c)
			if v.Outcome != Deny || !strings.Contains(v.Reason, ": "+tc.why+". ") || !strings.Contains(v.Reason, "flai check") || v.Needs != "" {
				t.Errorf("%s: %+v: %+v", tc.name, c, v)
			}
		}
	}
}

// S-0416: a flai command entry names the command with none of its
// subcommands, or in any form when it has none, a subcommand, or with * any
// form; the subcommands come from the command tree when given, and else
// from the reads, the file, and the calls no setting allows or a setting
// gates.
func TestADefinedRolesCommandEntriesMatchTheCommandTree(t *testing.T) {
	rv := reviewer(t, t.TempDir(), manifest.Permissions{})
	h := rv.roleHeld("review")
	for _, tc := range []struct {
		entry, cmd, sub string
		want            bool
	}{
		{"flai queue", "queue", "", true},
		{"flai queue", "queue", "hold", false},
		{"flai queue", "queue", "add", false},
		{"flai move", "move", "S-0001", true},
		{"flai issue new", "issue", "new", true},
		{"flai issue new", "issue", "bump", false},
		{"flai touches *", "touches", "S-0001", true},
		{"flai touches *", "touches", "suggest", true},
		{"flai touches *", "move", "S-0001", false},
		{"thread_open", "thread", "", false},
	} {
		if got := h.matches(tc.entry, tc.cmd, tc.sub); got != tc.want {
			t.Errorf("nil tree: %q on flai %s %s: %v", tc.entry, tc.cmd, tc.sub, got)
		}
	}
	rv.Subcommands = map[string][]string{"queue": {"add", "hold"}, "move": nil, "stream": {"diff", "sync"}}
	h = rv.roleHeld("review")
	if !h.matches("flai stream", "stream", "S-0001") || h.matches("flai stream", "stream", "sync") || !h.matches("flai move", "move", "sync") {
		t.Error("the command tree's subcommands are not the ones matched")
	}
}

// S-0422: a role whose file lists flai formula run publish runs that formula,
// with --ready, --input, --autocommit, and --json, and no other formula, no
// other flag, and no other flai formula write; a role whose file names no
// formula runs none.
func TestADefinedRoleRunsOnlyTheFormulasItsFileNames(t *testing.T) {
	r, problem := roles.Parse(reviewerPath, strings.Replace(reviewerFile, "  - flai issue new\n", "  - flai issue new\n  - flai formula run publish\n", 1))
	if problem != nil {
		t.Fatal(problem)
	}
	if ps := roles.Validate([]roles.Role{r}, "design", roles.Vocabulary{}); slices.ContainsFunc(ps, func(p roles.Problem) bool { return strings.Contains(p.Message, "formula") }) {
		t.Errorf("the role file's formula run entry is reported: %v", ps)
	}
	gr := reviewer(t, t.TempDir(), manifest.Permissions{})
	gr.RoleFile, gr.Commands = &r, append(gr.Commands, "formula")
	for _, c := range []string{
		"flai formula run publish",
		"flai formula run publish --ready",
		"flai formula run publish --ready --autocommit --json --input version=1.4.0 --input area=docs",
		"flai formula run publish --input=version=1.4.0 --ready=true",
		"flai --json formula run publish --ready",
		"scripts/flai.sh formula run publish --ready --autocommit",
		"flai formula list && flai formula show import",
	} {
		if v := Decide(gr, roleShell(c)); v.Outcome != Allow {
			t.Errorf("%s refused: %s", c, v.Reason)
		}
	}
	for _, c := range []string{
		"flai formula run import",
		"flai formula run import --ready",
		"flai formula run publish --epic E-0001",
		"flai formula run publish --ready --trailer x",
		"flai formula run publish import",
		"flai formula run",
		"flai board && flai formula run import --input version=1",
	} {
		v := Decide(gr, roleShell(c))
		if v.Outcome != Deny || !strings.Contains(v.Reason, "its role file lets it run only the formula publish, with no flag but --ready, --input, --autocommit, and --json") || !strings.HasPrefix(v.Call, "flai formula run") {
			t.Errorf("%s: %+v", c, v)
		}
	}
	// the entry names run, so that a plain flai formula entry does not reach it
	if h := gr.roleHeld("review"); !slices.Contains(h.subcommandsOf("formula"), "run") {
		t.Errorf("the entry's subcommand is not run: %v", h.subcommandsOf("formula"))
	}
	plain := reviewer(t, t.TempDir(), manifest.Permissions{})
	plain.Commands = append(plain.Commands, "formula")
	if v := Decide(plain, roleShell("flai formula run publish --ready")); v.Outcome != Deny || !strings.Contains(v.Reason, ": its role file lists no such call.") {
		t.Errorf("a role whose file names no formula: %+v", v)
	}
}

// S-0837, ADR-0316: the orchestrator's role file, flai's baseline and this
// project's, lists no formula, so the orchestrator runs none, the publish
// formula among them, whether publish is on or off, and the refusal is the
// file's; it publishes with release_publish, which publish gates.
func TestTheOrchestratorRunsNoFormula(t *testing.T) {
	publish := Call{Role: RoleOrchestrate, Kind: FlaiTool, Tool: ReleasePublish}
	for name, file := range map[string]*roles.Role{"baseline": builtInFile(t, "orchestrator"), "project": projectOrchestrator(t)} {
		for _, p := range []manifest.Permissions{allOn, except(manifest.PermitPublish)} {
			gr := orchestrating(p, file)
			gr.Commands = append(gr.Commands, "formula")
			for _, c := range []string{"flai formula run publish --ready --autocommit", "flai formula run publish --ready --autocommit --input judgement=x", "flai formula run import --ready"} {
				if v := Decide(gr, Call{Role: RoleOrchestrate, Kind: Shell, Command: c}); v.Outcome != Deny || v.Call != c || v.Needs != "" ||
					!strings.Contains(v.Reason, ": its role file lists no such call.") {
					t.Errorf("%s file, publish %v: %s: %+v", name, p.Publish, c, v)
				}
			}
		}
		if v := Decide(orchestrating(allOn, file), publish); v.Outcome != Allow {
			t.Errorf("%s file: release_publish, publish on: refused: %s", name, v.Reason)
		}
		if v := Decide(orchestrating(except(manifest.PermitPublish), file), publish); v.Outcome != Deny || v.Needs != "orchestration.permissions.publish" {
			t.Errorf("%s file: release_publish, publish off: %+v", name, v)
		}
	}
}

// projectOrchestrator is this project's orchestrator role file,
// design/workflows/roles/orchestrator.md, with each of edits, old and new in
// turn, made to it.
func projectOrchestrator(t *testing.T, edits ...string) *roles.Role {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "design", "workflows", "roles", "orchestrator.md"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for i := 0; i+1 < len(edits); i += 2 {
		if !strings.Contains(content, edits[i]) {
			t.Fatalf("orchestrator.md has no %q", edits[i])
		}
		content = strings.Replace(content, edits[i], edits[i+1], 1)
	}
	r, problem := roles.Parse("design/workflows/roles/orchestrator.md", content)
	if problem != nil {
		t.Fatal(problem)
	}
	return &r
}

// TestUngatedEditLeavesOutOnlyAFinalizingAndTheCostInputs: ungated-edit lets
// an edit set a cost of delay value but refuses one that finalizes a draft,
// sets a cost of delay input, or clears the cost of delay (ADR-0207 §5).
func TestUngatedEditLeavesOutOnlyAFinalizingAndTheCostInputs(t *testing.T) {
	file := strings.Replace(reviewerFile, "  - thread_open\n", "  - thread_open\n  - {call: item_edit, when: ungated-edit}\n", 1)
	file = strings.Replace(file, "  - flai issue new\n", "  - flai issue new\n  - {call: flai edit, when: ungated-edit}\n", 1)
	r, problem := roles.Parse(reviewerPath, file)
	if problem != nil {
		t.Fatal(problem)
	}
	gr := reviewer(t, t.TempDir(), manifest.Permissions{})
	gr.RoleFile = &r
	value := map[string]json.RawMessage{"value": json.RawMessage("12")}
	input := map[string]json.RawMessage{"revenue_per_week": json.RawMessage("500")}
	for _, in := range []Args{
		{ID: "S-0001", Fields: []string{"id", "title"}},
		{ID: "S-0001", Fields: []string{"cost_of_delay", "id"}, CostOfDelay: value},
	} {
		if v := Decide(gr, roleTool("item_edit", in)); v.Outcome != Allow {
			t.Errorf("item_edit %v: refused: %s", in.Fields, v.Reason)
		}
	}
	for _, in := range []Args{
		{ID: "S-0001", Fields: []string{"draft", "id"}},
		{ID: "S-0001", Fields: []string{"cost_of_delay", "id"}, CostOfDelay: input},
		{ID: "S-0001", Fields: []string{"clear_cost_of_delay", "id"}},
	} {
		if v := Decide(gr, roleTool("item_edit", in)); v.Outcome == Allow || !strings.Contains(v.Reason, "ungated-edit") {
			t.Errorf("item_edit %v: want a refusal under ungated-edit, got %+v", in.Fields, v)
		}
	}
	for _, c := range []string{"flai edit S-0001 --title x", "flai edit S-0001 --cost-of-delay-value 12"} {
		if v := Decide(gr, roleShell(c)); v.Outcome != Allow {
			t.Errorf("%s: refused: %s", c, v.Reason)
		}
	}
	for _, c := range []string{"flai edit S-0001 --no-draft", "flai edit S-0001 --revenue-per-week 500", "flai edit S-0001 --clear-cost-of-delay"} {
		if v := Decide(gr, roleShell(c)); v.Outcome == Allow || !strings.Contains(v.Reason, "ungated-edit") {
			t.Errorf("%s: want a refusal under ungated-edit, got %+v", c, v)
		}
	}
}

// builtInFile is flai's baseline role file of name, as the project's file
// at design/workflows/roles/<name>.md, with each of edits, old and new in
// turn, made to it.
func builtInFile(t *testing.T, name string, edits ...string) *roles.Role {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "roles", "baseline", name+".md"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	for i := 0; i+1 < len(edits); i += 2 {
		if !strings.Contains(content, edits[i]) {
			t.Fatalf("%s.md has no %q", name, edits[i])
		}
		content = strings.Replace(content, edits[i], edits[i+1], 1)
	}
	r, problem := roles.Parse("design/workflows/roles/"+name+".md", content)
	if problem != nil {
		t.Fatal(problem)
	}
	return &r
}

// S-1240: the baseline role files the guard parses once are those
// roles.BaselineFor parses anew, under every design folder a project may
// name, and a verb that is no built-in role's has none.
func TestTheBaselineRolesParsedOnceAreThoseParsedAnew(t *testing.T) {
	for _, design := range []string{"design", "", "docs/plans", "plans/", "./design"} {
		for role := range explains {
			want, known := roles.BaselineFor(design, role)
			if got, ok := baselineFor(design, role); !ok || !known || !reflect.DeepEqual(got, want) {
				t.Errorf("%s under %q: %+v, want %+v", role, design, got, want)
			}
		}
	}
	for _, role := range []string{"", "review", "planner"} {
		if got, ok := baselineFor("design", role); ok {
			t.Errorf("%q has the baseline file %s", role, got.Path)
		}
	}
}

// S-1240: sessions judged side by side, each under its own role, design
// folder, and permissions, are judged as when each is judged alone, and leave
// the baseline role files they share as they were parsed.
func TestSessionsJudgedSideBySideShareNothingOfTheirOwn(t *testing.T) {
	type judged struct {
		g Guard
		c Call
	}
	var all []judged
	for role := range explains {
		for _, design := range []string{"design", "plans"} {
			for _, p := range []manifest.Permissions{{}, {CommitRepos: true, RunCommands: true, RunScripts: true, PublishRepos: true, AcceptReviews: true, Publish: true}} {
				s := Guard{Commands: g.Commands, Role: role, Served: true, Root: t.TempDir(), Design: design, Permissions: p, RolePermissions: p}
				for _, line := range []string{"flai board", "git push origin main", "echo x > " + design + "/analysis/a.md", "sh -c 'flai move S-0001 ready'", "flai accept S-0001 --by orchestrator", "git -C /srv/other fetch origin"} {
					all = append(all, judged{s, Call{Role: role, Kind: Shell, Command: line}})
				}
				all = append(all, judged{s, Call{Role: role, Kind: FlaiTool, Name: "item_move", Tool: "item_move", Args: Args{ID: "S-0001", To: Ready}}},
					judged{s, Call{Role: role, Kind: FileWrite, Name: "Write", Path: design + "/analysis/a.md"}})
			}
		}
	}
	alone := make([]Verdict, len(all))
	for i, j := range all {
		alone[i] = Decide(j.g, j.c)
	}
	var wg sync.WaitGroup
	for n := range 4 {
		wg.Go(func() {
			for i := range all {
				at := (i + n*len(all)/4) % len(all)
				if v := Decide(all[at].g, all[at].c); !reflect.DeepEqual(v, alone[at]) {
					t.Errorf("%+v side by side: %+v, alone %+v", all[at].c, v, alone[at])
				}
			}
		})
	}
	wg.Wait()
	for role := range explains {
		want, _ := roles.BaselineFor("design", role)
		if got, _ := baselineFor("design", role); !reflect.DeepEqual(got, want) {
			t.Errorf("the baseline file of %s changed as sessions were judged: %+v, want %+v", role, got, want)
		}
	}
}

// S-0416, ADR-0207: the planner is held to its role file, the project's
// when there is one: a call the file leaves out is refused it with the
// file's reason, where its rule in Go allowed it, and a call the file adds
// passes, where its rule in Go refused it.
func TestThePlannerIsHeldToItsRoleFile(t *testing.T) {
	narrower := Guard{Commands: g.Commands, Role: RolePlan, Design: "design", RoleFile: builtInFile(t, "planner", "  - thread_reply\n", "")}
	reply := Call{Role: RolePlan, Kind: FlaiTool, Tool: "thread_reply", Args: Args{ID: "TH-0001"}}
	v := Decide(narrower, reply)
	want := "the role planner cannot call thread_reply: its role file lists no such call. Ask the operator with thread_open on the item if it needs doing (design/workflows/roles/planner.md, ADR-0207)."
	if v.Outcome != Deny || v.Reason != want || v.Call != "thread_reply TH-0001" {
		t.Errorf("thread_reply left out of the file: %+v", v)
	}
	if v := Decide(planGuard, reply); v.Outcome != Allow {
		t.Errorf("thread_reply under the baseline file: %+v", v)
	}

	wider := Guard{Commands: g.Commands, Role: RolePlan, Design: "design", RoleFile: builtInFile(t, "planner", "  - inbox\n", "  - inbox\n  - issue_new\n")}
	file := Call{Role: RolePlan, Kind: FlaiTool, Tool: "issue_new"}
	if v := Decide(wider, file); v.Outcome != Allow {
		t.Errorf("issue_new added to the file: %+v", v)
	}
	if v := Decide(planGuard, file); v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the planner cannot call issue_new: ") {
		t.Errorf("issue_new under the baseline file: %+v", v)
	}
}

// S-0416, ADR-0207: with no file of its own, the planner is held to flai's
// baseline file: ungated-edit refuses an edit that finalizes a draft or sets
// a cost of delay input, which its rule in Go allowed by MCP, with the
// file's reason; a refusal its rule in Go makes too keeps its wording; and
// the commands it lists match with no command tree.
func TestThePlannerIsHeldToTheBaselineFile(t *testing.T) {
	input := map[string]json.RawMessage{"revenue_per_week": json.RawMessage("500")}
	for _, in := range []Args{
		{ID: "S-0001", Fields: []string{"draft", "id"}},
		{ID: "S-0001", Fields: []string{"cost_of_delay", "id"}, CostOfDelay: input},
	} {
		v := Decide(planGuard, Call{Role: RolePlan, Kind: FlaiTool, Tool: "item_edit", Args: in})
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role planner cannot call item_edit: it may make it only under ungated-edit") || !strings.Contains(v.Reason, "workflows/roles/planner.md, ADR-0207") {
			t.Errorf("item_edit %v: %+v", in.Fields, v)
		}
	}
	if v := Decide(planGuard, Call{Role: RolePlan, Kind: Shell, Command: "flai edit S-0001 --revenue-per-week 500"}); v.Outcome != Deny || !strings.Contains(v.Reason, "ungated-edit") {
		t.Errorf("flai edit with a cost of delay input: %+v", v)
	}
	for c, want := range map[string]string{
		"flai edit S-0001 --no-draft": "finalizing a draft is the operator's",
		"flai story new x":            drafts,
		"flai move S-0001 ready":      "it moves an item to backlog and no further",
	} {
		if v := Decide(planGuard, Call{Role: RolePlan, Kind: Shell, Command: c}); v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the planner cannot run") || !strings.Contains(v.Reason, want) || v.Call != "" {
			t.Errorf("%s: %+v", c, v)
		}
	}
	if v := Decide(planGuard, Call{Role: RolePlan, Kind: FlaiTool, Tool: "item_new", Args: Args{Type: "story"}}); v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the planner cannot create a story that is not a draft") {
		t.Errorf("item_new of a story that is not a draft: %+v", v)
	}
	for _, c := range []string{
		"flai touches S-0001 --add flai/x.go", "flai touches suggest S-0001", "flai edit S-0001 --title x",
		"flai move S-0001 backlog", "flai story new x --draft", "flai epic new x", "flai task new --story S-0001 x",
		"flai thread new S-0001 x", "flai thread reply TH-0001 x", "flai issue new x", "flai issue bump I-0001",
	} {
		if v := Decide(planGuard, Call{Role: RolePlan, Kind: Shell, Command: c}); v.Outcome != Allow {
			t.Errorf("%s refused: %s", c, v.Reason)
		}
	}
}

// S-0748, ADR-0304 §4, §5: the planner's file holds its item_move and flai
// move to backlog with {to: backlog}, as it held them with to-backlog, which
// it may still write: a move to backlog passes and a move to ready is
// refused, under the one spelling as under the other.
func TestThePlannersMoveIsHeldToTheStateItsToConditionNames(t *testing.T) {
	const now = "when: {to: backlog}}"
	for name, file := range map[string]*roles.Role{
		"{to: backlog}": builtInFile(t, "planner"),
		"to-backlog":    builtInFile(t, "planner", now, "when: to-backlog}", now, "when: to-backlog}"),
	} {
		if moves := slices.IndexFunc(file.Tools, func(e roles.Call) bool { return e.Call == "item_move" }); moves < 0 || file.Tools[moves].When != roles.CondTo || file.Tools[moves].To != Backlog {
			t.Fatalf("%s: the planner's file holds item_move by no {to: backlog}: %+v", name, file.Tools)
		}
		pg := Guard{Commands: g.Commands, Role: RolePlan, Design: "design", RoleFile: file}
		for _, c := range []Call{
			{Role: RolePlan, Kind: FlaiTool, Tool: "item_move", Args: Args{ID: "S-0001", To: Backlog}},
			{Role: RolePlan, Kind: Shell, Command: "flai move S-0001 backlog"},
		} {
			if v := Decide(pg, c); v.Outcome != Allow {
				t.Errorf("%s: %+v refused: %s", name, c, v.Reason)
			}
		}
		for _, c := range []Call{
			{Role: RolePlan, Kind: FlaiTool, Tool: "item_move", Args: Args{ID: "S-0001", To: Ready}},
			{Role: RolePlan, Kind: Shell, Command: "flai move S-0001 ready"},
		} {
			if v := Decide(pg, c); v.Outcome != Deny || !strings.Contains(v.Reason, "backlog") {
				t.Errorf("%s: %+v: %+v, want refused naming backlog", name, c, v)
			}
		}
	}
}

// I-0230, S-0613: a redirection neither allows nor refuses a call a role
// file judges. The planner's, the analyzer's, and the curator's reads and
// writes their baseline files allow pass with a redirection as without one,
// and what their files refuse is refused alike with one, wherever it stands.
func TestARedirectionNeitherAllowsNorRefusesARoleFilesCall(t *testing.T) {
	curator := Guard{Commands: append(slices.Clone(g.Commands), "digest"), Role: RoleCurate}
	analyzer := Guard{Commands: g.Commands, Role: RoleAnalyze}
	redirected := func(line string) []string {
		program, rest, _ := strings.Cut(line, " ")
		return []string{line + " 2>&1", line + " 2>/dev/null", program + " 2>/dev/null " + rest, line + " >/dev/null 2>&1 | tail -1"}
	}
	for _, c := range []struct {
		gr    Guard
		lines []string
	}{
		{planGuard, []string{"flai board --json", "flai show S-0001", "flai touches suggest S-0001", "flai touches S-0001 --add flai/x.go", "flai story new x --draft", "flai move S-0001 backlog"}},
		{analyzer, []string{"flai board --json", "flai stats --json", "flai issue new x --class defect"}},
		{curator, []string{"flai digest harvest", "flai digest new x", "flai board --json"}},
	} {
		for _, line := range c.lines {
			if v := Decide(c.gr, Call{Role: c.gr.Role, Kind: Shell, Command: line}); v.Outcome != Allow {
				t.Fatalf("%s: %q refused without a redirection: %s", c.gr.Role, line, v.Reason)
			}
			for _, with := range redirected(line) {
				if v := Decide(c.gr, Call{Role: c.gr.Role, Kind: Shell, Command: with}); v.Outcome != Allow {
					t.Errorf("%s: %q refused: %s", c.gr.Role, with, v.Reason)
				}
			}
		}
	}
	for _, c := range []struct {
		gr    Guard
		lines []string
	}{
		{planGuard, []string{"flai move S-0001 ready", "flai story new x", "flai edit S-0001 --no-draft"}},
		{analyzer, []string{"flai issue story I-0001"}},
		{curator, []string{"flai digest seed"}},
	} {
		for _, line := range c.lines {
			want := Decide(c.gr, Call{Role: c.gr.Role, Kind: Shell, Command: line})
			if want.Outcome != Deny {
				t.Fatalf("%s: %q passes without a redirection", c.gr.Role, line)
			}
			for _, with := range redirected(line) {
				if v := Decide(c.gr, Call{Role: c.gr.Role, Kind: Shell, Command: with}); v.Outcome != Deny || v.Reason != want.Reason {
					t.Errorf("%s: %q: %+v, want it refused as %q is: %+v", c.gr.Role, with, v, line, want)
				}
			}
		}
	}
}

// S-0416: the analyzer and the curator are held to their role files too,
// the analyzer's files entry under the design folder its reports folder
// lies in when no design folder is given, and their refusals keep the
// wording of their rules in Go where those refuse the call too.
func TestTheAnalyzerAndTheCuratorAreHeldToTheirRoleFiles(t *testing.T) {
	root := t.TempDir()
	elsewhere := Guard{Commands: g.Commands, Role: RoleAnalyze, Root: root, Design: "design", RoleFile: builtInFile(t, "analyzer", `["{design}/analysis/"]`, `["{design}/findings/"]`)}
	write := func(file string) Call {
		return Call{Role: RoleAnalyze, Kind: FileWrite, Name: "Write", Path: filepath.Join(root, file)}
	}
	if v := Decide(elsewhere, write("design/findings/r.md")); v.Outcome != Allow {
		t.Errorf("a write under the file's folder: %+v", v)
	}
	// its rule in Go, given no reports folder, refuses the write too, and
	// words the refusal
	if v := Decide(elsewhere, write("design/analysis/r.md")); v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the analyzer cannot use Write on ") {
		t.Errorf("a write under analysis/ the file leaves out: %+v", v)
	}
	elsewhere.Reports = "design/analysis"
	if v := Decide(elsewhere, write("design/analysis/r.md")); v.Outcome != Deny || !strings.Contains(v.Reason, "it edits only a file under design/findings/") {
		t.Errorf("a write under the reports folder the file leaves out: %+v", v)
	}
	reports := Guard{Commands: g.Commands, Role: RoleAnalyze, Root: root, Reports: "design/analysis"}
	if v := Decide(reports, write("design/analysis/r.md")); v.Outcome != Allow {
		t.Errorf("a write under the reports folder: %+v", v)
	}
	analyzer := Guard{Commands: g.Commands, Role: RoleAnalyze}
	for _, c := range []string{"flai issue new x --class defect", "flai issue bump I-0001"} {
		if v := Decide(analyzer, Call{Role: RoleAnalyze, Kind: Shell, Command: c}); v.Outcome != Allow {
			t.Errorf("%s refused: %s", c, v.Reason)
		}
	}
	if v := Decide(analyzer, Call{Role: RoleAnalyze, Kind: Shell, Command: "flai issue story I-0001"}); v.Outcome != Deny || !strings.Contains(v.Reason, authorsNoStories) {
		t.Errorf("flai issue story: %+v", v)
	}

	curator := Guard{Commands: append(slices.Clone(g.Commands), "digest"), Role: RoleCurate}
	for _, sub := range []string{"harvest", "new x", "edit D-0001", "absorb D-0001 --by design/system/x.md", "cited", "compact"} {
		if v := Decide(curator, Call{Role: RoleCurate, Kind: Shell, Command: "flai digest " + sub}); v.Outcome != Allow {
			t.Errorf("flai digest %s refused: %s", sub, v.Reason)
		}
	}
	if v := Decide(curator, Call{Role: RoleCurate, Kind: Shell, Command: "flai digest seed"}); v.Outcome != Deny || !strings.Contains(v.Reason, seedsUnjudged) {
		t.Errorf("flai digest seed: %+v", v)
	}
	curator.RoleFile = builtInFile(t, "curator", "  - flai digest compact\n", "")
	if v := Decide(curator, Call{Role: RoleCurate, Kind: Shell, Command: "flai digest compact"}); v.Outcome != Deny || !strings.HasPrefix(v.Reason, `the role curator cannot run "flai digest compact": its role file lists no such call.`) {
		t.Errorf("flai digest compact left out of the file: %+v", v)
	}
}

// I-0443, S-0920, ADR-0351: a strategic role's own shell command is held to
// the folders its role file lets it edit, as its Edit and Write are: the
// planner, the orchestrator, and the curator write no file of the checkout
// through the shell, the analyzer writes under the design folder's analysis/
// alone, and every file a command writes is judged, a relative one from the
// project's root with its links followed. A file under the temporary folder,
// /dev/null, and a descriptor duplication pass.
func TestARolesShellWriteIsHeldToTheFoldersItsFileLetsItEdit(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"design/analysis", "design/system"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(root, "design", "system"), filepath.Join(root, "design", "analysis", "system")); err != nil {
		t.Fatal(err)
	}
	planner := Guard{Commands: g.Commands, Role: RolePlan, Root: root, Design: "design"}
	orchestrator := orchestrating(allOn, nil)
	orchestrator.Root = root
	curator := Guard{Commands: append(slices.Clone(g.Commands), "digest"), Role: RoleCurate, Root: root, Design: "design"}
	analyzer := Guard{Commands: g.Commands, Role: RoleAnalyze, Root: root, Design: "design"}
	shell := func(gr Guard, command string) Verdict {
		return Decide(gr, Call{Role: gr.Role, Kind: Shell, Command: command})
	}

	v := shell(planner, "sed -i s/a/b/ x.go")
	want := `the role planner cannot run "sed -i s/a/b/ x.go": this writes x.go, and its role file names no folder it may edit. Ask the operator with thread_open on the item if it needs doing (design/workflows/roles/planner.md, ADR-0207).`
	if v.Outcome != Deny || v.Reason != want || v.Call != "sed -i s/a/b/ x.go" {
		t.Errorf("the planner's sed -i: %+v", v)
	}
	for _, c := range []struct {
		gr            Guard
		command, file string
		why           string
	}{
		{orchestrator, "echo x > wip/kanban/board.md", "wip/kanban/board.md", "its role file names no folder it may edit"},
		{curator, "cp /tmp/a design/digest/D-1.md", "design/digest/D-1.md", "its role file names no folder it may edit"},
		{planner, "flai board --json && bash -c 'rm -rf design'", "design", "its role file names no folder it may edit"},
		{planner, `echo x > "$TMPDIR/x"`, "$TMPDIR/x", "its role file names no folder it may edit"},
		{analyzer, "tee design/analysis/r.md design/system/x.md", "design/system/x.md", "it edits only a file under design/analysis/"},
		{analyzer, "cp a ../design/analysis/r.md", "../design/analysis/r.md", "it edits only a file under design/analysis/"},
		{analyzer, "cp a design/analysis/system/x.md", "design/analysis/system/x.md", "it edits only a file under design/analysis/"},
	} {
		v := shell(c.gr, c.command)
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role ") || !strings.Contains(v.Reason, ": this writes "+c.file+", and "+c.why+". ") || v.Call == "" {
			t.Errorf("%s: %q: %+v", c.gr.Role, c.command, v)
		}
	}
	for _, c := range []struct {
		gr      Guard
		command string
	}{
		{analyzer, "cat > design/analysis/2026-12-09-all.md"},
		{analyzer, "tee -a design/analysis/README.md < /tmp/entry 2>&1"},
	} {
		if v := shell(c.gr, c.command); v.Outcome != Allow {
			t.Errorf("%s: %q refused: %s", c.gr.Role, c.command, v.Reason)
		}
	}
	for _, gr := range []Guard{planner, orchestrator, curator, analyzer} {
		for _, command := range []string{"go test ./... > /tmp/out 2>&1", "flai board 2>/dev/null", "mkdir -p /tmp/x && cp a /tmp/x/ >&2", "grep -r x . | sort > /dev/null"} {
			if v := shell(gr, command); v.Outcome != Allow {
				t.Errorf("%s: %q refused: %s", gr.Role, command, v.Reason)
			}
		}
	}
	// a flai command its rule refuses is refused as before, a redirection to
	// the temporary folder or not
	for _, command := range []string{"flai move S-0001 ready > /tmp/out 2>&1", "flai move S-0001 ready > notes.md"} {
		if v := shell(planner, command); v.Outcome != Deny || !strings.Contains(v.Reason, "it moves an item to backlog and no further") {
			t.Errorf("%q: %+v", command, v)
		}
	}
	// while the file cannot hold the role, every write is refused for its
	// problem
	problem := "design/workflows/roles/analyzer.md does not parse: front matter does not parse; run flai check"
	broken := analyzer
	broken.RoleProblem = problem
	if v := shell(broken, "cat > design/analysis/r.md"); v.Outcome != Deny || !strings.Contains(v.Reason, ": "+problem+". ") {
		t.Errorf("a write under analysis/ with no file to hold the role: %+v", v)
	}
}

// S-0416: a built-in role whose project file does not parse reads and is
// refused every other call, naming the file and flai check, rather than
// falling back on the baseline file.
func TestABuiltInRoleWhoseFileDoesNotParseFailsClosed(t *testing.T) {
	problem := "design/workflows/roles/planner.md does not parse: front matter does not parse; run flai check"
	broken := Guard{Commands: g.Commands, Role: RolePlan, Design: "design", RoleProblem: problem}
	for _, c := range []Call{{Role: RolePlan, Kind: FlaiTool, Tool: "board"}, {Role: RolePlan, Kind: Shell, Command: "flai board && git status"}} {
		if v := Decide(broken, c); v.Outcome != Allow {
			t.Errorf("read %+v refused: %s", c, v.Reason)
		}
	}
	for _, c := range []Call{
		{Role: RolePlan, Kind: FlaiTool, Tool: "thread_open", Args: Args{ID: "S-0001"}},
		{Role: RolePlan, Kind: FlaiTool, Tool: "item_new", Args: Args{Type: "story", Draft: true}},
		{Role: RolePlan, Kind: Shell, Command: "flai story new x --draft"},
	} {
		v := Decide(broken, c)
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role planner cannot ") || !strings.Contains(v.Reason, ": "+problem+". ") {
			t.Errorf("%+v: %+v", c, v)
		}
	}
}

// ADR-0373 § 5: the assistant, FLAI_ROLE=assist, is a built-in role held to
// its role file, flai's baseline when the project has none: it reads, writes
// a draft story, an epic, a task, an ungated edit, and a thread as its file
// names them, and is refused a file edit, a call or a command its file does
// not name, a story that is not a draft, an edit that finalizes one, a write
// as another, and the host configuration, each refusal telling it to tell
// the operator in its answer.
func TestTheAssistantIsHeldToItsRoleFile(t *testing.T) {
	if !BuiltInFromFile(RoleAssist) || !HeldByFile(RoleAssist) {
		t.Fatalf("the assistant is not a built-in role held to its file")
	}
	root := t.TempDir()
	assistant := Guard{Commands: append(slices.Clone(g.Commands), "serve"), Role: RoleAssist, Root: root, Agent: "assistant-c1"}
	tool := func(name string, in Args) Call { return Call{Role: RoleAssist, Kind: FlaiTool, Tool: name, Args: in} }
	for _, c := range []Call{
		tool("board", Args{}), tool("item_get", Args{ID: "S-0001"}), tool("inbox", Args{}),
		tool("item_new", Args{Type: "story", Draft: true}), tool("item_new", Args{Type: "epic"}), tool("item_new", Args{Type: "task", Story: "S-0001"}),
		tool("item_edit", Args{ID: "S-0001", Fields: []string{"id", "title"}}),
		tool("thread_open", Args{ID: "S-0001"}), tool("thread_reply", Args{ID: "TH-0001"}),
	} {
		if v := Decide(assistant, c); v.Outcome != Allow {
			t.Errorf("%s %+v refused: %s", c.Tool, c.Args, v.Reason)
		}
	}
	for _, c := range []string{
		"flai board", "git status", "flai story new x --draft", "flai epic new x", "flai task new --story S-0001 x",
		"flai edit S-0001 --title x", "flai thread new S-0001 x", "flai thread reply TH-0001 x",
	} {
		if v := Decide(assistant, Call{Role: RoleAssist, Kind: Shell, Command: c}); v.Outcome != Allow {
			t.Errorf("%s refused: %s", c, v.Reason)
		}
	}

	ends := "Tell the operator in your answer what you could not do, and do not work around it"
	for _, name := range []string{"Edit", "Write"} {
		v := Decide(assistant, Call{Role: RoleAssist, Kind: FileWrite, Name: name, Path: filepath.Join(root, "design/system/x.md")})
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role assistant cannot use "+name+" on ") || !strings.Contains(v.Reason, "its role file names no folder it may edit. "+ends) || !strings.Contains(v.Reason, "ADR-0373).") {
			t.Errorf("%s of a file: %+v", name, v)
		}
	}
	for _, c := range []struct {
		call Call
		want string
	}{
		{tool("item_edit", Args{ID: "S-0001", Fields: []string{"draft", "id"}}), "the role assistant cannot call item_edit: it may make it only under ungated-edit"},
		{tool("item_move", Args{ID: "S-0001", To: "done"}), "the role assistant cannot move S-0001 to done: it may make it only under {to: backlog}"},
		{tool("accept", Args{ID: "S-0001"}), "the role assistant cannot call accept: its role file lists no such call"},
		{Call{Role: RoleAssist, Kind: Shell, Command: "flai move S-0001 done"}, `the role assistant cannot run "flai move S-0001 done": it may make it only under {to: backlog}`},
		{Call{Role: RoleAssist, Kind: Shell, Command: "flai accept S-0001"}, `the role assistant cannot run "flai accept S-0001": `},
	} {
		if v := Decide(assistant, c.call); v.Outcome != Deny || !strings.HasPrefix(v.Reason, c.want) || !strings.Contains(v.Reason, ends) {
			t.Errorf("%+v: %+v, want a refusal beginning %q", c.call, v, c.want)
		}
	}
	// it writes as itself alone, and never the host configuration
	for _, c := range []string{"flai thread reply TH-0001 x --by alex", "flai serve enable assistant"} {
		if v := Decide(assistant, Call{Role: RoleAssist, Kind: Shell, Command: c}); v.Outcome != Deny || !strings.Contains(v.Reason, "cannot run") {
			t.Errorf("%s: %+v", c, v)
		}
	}

	// the project's own file holds it in place of the baseline
	narrower := Guard{Commands: g.Commands, Role: RoleAssist, Design: "design", Agent: "assistant-c1", RoleFile: builtInFile(t, "assistant", "  - thread_reply\n", "")}
	v := Decide(narrower, tool("thread_reply", Args{ID: "TH-0001"}))
	want := "the role assistant cannot call thread_reply: its role file lists no such call. " + ends + " (design/workflows/roles/assistant.md, ADR-0373)."
	if v.Outcome != Deny || v.Reason != want {
		t.Errorf("thread_reply left out of the file: %+v", v)
	}
}

// ADR-0373 § 5: an assistant whose project file does not parse reads and is
// refused every other call, naming the file and flai check, rather than
// falling back on the baseline file.
func TestTheAssistantWhoseFileDoesNotParseFailsClosed(t *testing.T) {
	problem := "design/workflows/roles/assistant.md does not parse: front matter does not parse; run flai check"
	broken := Guard{Commands: g.Commands, Role: RoleAssist, Design: "design", RoleProblem: problem}
	for _, c := range []Call{{Role: RoleAssist, Kind: FlaiTool, Tool: "board"}, {Role: RoleAssist, Kind: Shell, Command: "flai board && git status"}} {
		if v := Decide(broken, c); v.Outcome != Allow {
			t.Errorf("read %+v refused: %s", c, v.Reason)
		}
	}
	for _, c := range []Call{
		{Role: RoleAssist, Kind: FlaiTool, Tool: "thread_reply", Args: Args{ID: "TH-0001"}},
		{Role: RoleAssist, Kind: FlaiTool, Tool: "item_new", Args: Args{Type: "story", Draft: true}},
		{Role: RoleAssist, Kind: Shell, Command: "flai story new x --draft"},
	} {
		v := Decide(broken, c)
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role assistant cannot ") || !strings.Contains(v.Reason, ": "+problem+". "+fixesRoleFile) {
			t.Errorf("%+v: %+v", c, v)
		}
	}
}

// ADR-0398 §4: the merger, FLAI_ROLE=merge, is a built-in role held to its
// role file, flai's baseline when the project has none: it edits files in the
// upgrade session's worktree alone, never one under a .claude folder or a
// .mcp.json there, runs flai upgrade status and resolve, flai upgrade block
// with --say alone (say-only), and flai's reads, and is refused every other
// write, its session's state, the main checkout's files, the session and
// block commands that are the operator's, and git's writes among them, each
// refusal telling it how to record a block instead.
func TestTheMergerIsHeldToTheUpgradeWorktreeAndItsRoleFile(t *testing.T) {
	if !BuiltInFromFile(RoleMerge) || !HeldByFile(RoleMerge) || !DefinedRole(RoleMerge) {
		t.Fatalf("the merger is not a built-in role held to its file")
	}
	root := t.TempDir()
	worktree := filepath.Join(root, ".flai-cache", "upgrade", "worktree")
	if err := os.MkdirAll(filepath.Join(worktree, "design"), 0o755); err != nil {
		t.Fatal(err)
	}
	merger := Guard{Commands: append(slices.Clone(g.Commands), "upgrade"), Role: RoleMerge, Root: root, Design: "design", Agent: "merger"}
	project := merger
	project.RoleFile = builtInFile(t, "merger")
	ends := "record each block with flai upgrade resolve <path> <block>"
	for _, gr := range []Guard{merger, project} {
		for _, c := range []struct {
			name  string
			call  Call
			allow bool
			want  string
		}{
			{"a write in the worktree", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(worktree, "CLAUDE.md")}, true, ""},
			{"an edit deep in the worktree", Call{Kind: FileWrite, Name: "Edit", Path: filepath.Join(worktree, "design", "conventions", "git.md")}, true, ""},
			{"a relative write in the worktree", Call{Kind: FileWrite, Name: "Write", Path: ".flai-cache/upgrade/worktree/Makefile"}, true, ""},
			{"the worktree's .claude/settings.json", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(worktree, ".claude", "settings.json")}, false, "it edits nothing in a .git or .claude folder, nor a .mcp.json, even under .flai-cache/upgrade/worktree/"},
			{"the worktree's .mcp.json", Call{Kind: FileWrite, Name: "Edit", Path: filepath.Join(worktree, ".mcp.json")}, false, "nor a .mcp.json"},
			{"the worktree's .git file", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(worktree, ".git")}, false, "in a .git or .claude folder"},
			{"a file of the main checkout", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(root, "design", "system", "x.md")}, false, "it edits only a file under .flai-cache/upgrade/worktree/"},
			{"the session's state", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(root, ".flai-cache", "upgrade", "session.json")}, false, "it edits only a file under .flai-cache/upgrade/worktree/"},
			{"a way out of the worktree", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(worktree, "..", "session.json")}, false, "it edits only a file under .flai-cache/upgrade/worktree/"},
			{"a story's worktree", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(root, ".flai-cache", "worktrees", "S-0007", "README.md")}, false, "it edits a story's worktree under .flai-cache/worktrees/ only in a run flai serve started for that story's rebase merge"},
			{"flai upgrade resolve --story", Call{Kind: Shell, Command: "flai upgrade resolve --story S-0007 a.md 1 --note x"}, false, "its run merges the template upgrade session, and was not started for S-0007's rebase merge"},
			{"flai upgrade resolve", Call{Kind: Shell, Command: "flai upgrade resolve a.md 1 --note x"}, true, ""},
			{"flai upgrade resolve --open", Call{Kind: Shell, Command: `flai upgrade resolve design/x.md 2 --open --note "both changed it"`}, true, ""},
			{"flai upgrade status", Call{Kind: Shell, Command: "flai upgrade status"}, true, ""},
			{"flai upgrade status of a file", Call{Kind: Shell, Command: "flai upgrade status --json CLAUDE.md"}, true, ""},
			{"flai's reads and git's", Call{Kind: Shell, Command: "flai board && git diff --stat && cat .flai-cache/upgrade/project/CLAUDE.md"}, true, ""},
			{"a redirect in the worktree", Call{Kind: Shell, Command: "cat .flai-cache/upgrade/template/CLAUDE.md > .flai-cache/upgrade/worktree/CLAUDE.md"}, true, ""},
			{"flai upgrade block --say", Call{Kind: Shell, Command: `flai upgrade block x 1 --say "hi"`}, true, ""},
			{"flai upgrade block --json --say=", Call{Kind: Shell, Command: `flai upgrade block design/x.md 2 --json --say="kept the project's test command"`}, true, ""},
			{"flai upgrade block --restore", Call{Kind: Shell, Command: "flai upgrade block x 1 --restore"}, false, `the role merger cannot run "flai upgrade block x 1 --restore": it may run flai upgrade block only with --say "<reply>", and --json, since restoring and approving a block are the operator's.`},
			{"flai upgrade block --approve", Call{Kind: Shell, Command: "flai upgrade block x 1 --approve"}, false, "it may run flai upgrade block only with --say"},
			{"flai upgrade block --say and --approve", Call{Kind: Shell, Command: "flai upgrade block x 1 --say ok --approve"}, false, "it may run flai upgrade block only with --say"},
			{"flai upgrade block with no flag", Call{Kind: Shell, Command: "flai upgrade block x 1"}, false, "it may run flai upgrade block only with --say"},
			{"flai upgrade finish", Call{Kind: Shell, Command: "flai upgrade finish"}, false, `the role merger cannot run "flai upgrade finish": its role file lists no such call.`},
			{"flai upgrade approve --all", Call{Kind: Shell, Command: "flai upgrade approve --all"}, false, `the role merger cannot run "flai upgrade approve --all": its role file lists no such call.`},
			{"flai upgrade abandon", Call{Kind: Shell, Command: "flai upgrade abandon"}, false, "its role file lists no such call"},
			{"flai upgrade start", Call{Kind: Shell, Command: "flai upgrade start"}, false, "its role file lists no such call"},
			{"git commit", Call{Kind: Shell, Command: "git commit -m merged"}, false, `the role merger cannot run "git commit -m merged": `},
			{"git push", Call{Kind: Shell, Command: "git -C .flai-cache/upgrade/worktree push"}, false, "cannot run"},
			{"a redirect into the session's state", Call{Kind: Shell, Command: "echo {} > .flai-cache/upgrade/session.json"}, false, "this writes .flai-cache/upgrade/session.json, and it edits only a file under .flai-cache/upgrade/worktree/"},
			{"tee into the worktree's .mcp.json", Call{Kind: Shell, Command: "tee .flai-cache/upgrade/worktree/.mcp.json < /tmp/x"}, false, "nor a .mcp.json"},
			{"prime", Call{Kind: FlaiTool, Tool: "prime"}, true, ""},
			{"doc_get", Call{Kind: FlaiTool, Tool: "doc_get"}, true, ""},
			{"doc_search", Call{Kind: FlaiTool, Tool: "doc_search"}, true, ""},
			{"activity_log", Call{Kind: FlaiTool, Tool: "activity_log"}, true, ""},
			{"item_edit", Call{Kind: FlaiTool, Tool: "item_edit", Args: Args{ID: "S-0001"}}, false, "the role merger cannot call item_edit: its role file lists no such call."},
			{"thread_open", Call{Kind: FlaiTool, Tool: "thread_open", Args: Args{ID: "S-0001"}}, false, "the role merger cannot call thread_open: "},
		} {
			c.call.Role = RoleMerge
			v := Decide(gr, c.call)
			switch {
			case c.allow && v.Outcome != Allow:
				t.Errorf("%s (file %v): refused: %s", c.name, gr.RoleFile != nil, v.Reason)
			case !c.allow && (v.Outcome != Deny || !strings.Contains(v.Reason, c.want) || !strings.Contains(v.Reason, ends) || !strings.Contains(v.Reason, "ADR-0398).")):
				t.Errorf("%s (file %v): %+v, want a refusal with %q that says how to record a block", c.name, gr.RoleFile != nil, v, c.want)
			}
		}
	}
}

// ADR-0400 §3: the merger's run on a story's rebase merge, FLAI_MERGE_STORY
// set, edits the conflicting paths of that story's round in its worktree
// alone, never one under a .claude folder there, and is refused every other
// file of the story's worktree, every other story's worktree, the upgrade
// session's worktree, and the merge's state; it runs flai upgrade resolve
// and block with --story and its story alone, block with --say alone, and
// is refused git's writes, each refusal telling it how to record a block of
// the story's merge instead. A merge it could not read leaves it no file.
func TestTheMergerOnAStorysRebaseMergeIsHeldToItsConflictingPaths(t *testing.T) {
	root := t.TempDir()
	story := filepath.Join(root, ".flai-cache", "worktrees", "S-0007")
	other := filepath.Join(root, ".flai-cache", "worktrees", "S-0008")
	for _, dir := range []string{filepath.Join(story, "flai"), other} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	scope := &MergeScope{Story: "S-0007", Files: []string{filepath.Join(story, "flai", "a.go"), filepath.Join(story, "README.md"), filepath.Join(story, ".claude", "settings.json")}}
	merger := Guard{Commands: append(slices.Clone(g.Commands), "upgrade"), Role: RoleMerge, Root: root, Design: "design", Agent: "merger", Merge: scope}
	project := merger
	project.RoleFile = builtInFile(t, "merger")
	ends := "record each block with flai upgrade resolve --story S-0007 <path> <block>"
	for _, gr := range []Guard{merger, project} {
		for _, c := range []struct {
			name  string
			call  Call
			allow bool
			want  string
		}{
			{"an edit of a conflicting path", Call{Kind: FileWrite, Name: "Edit", Path: filepath.Join(story, "flai", "a.go")}, true, ""},
			{"a relative write of a conflicting path", Call{Kind: FileWrite, Name: "Write", Path: ".flai-cache/worktrees/S-0007/README.md"}, true, ""},
			{"a redirect into a conflicting path", Call{Kind: Shell, Command: "cat .flai-cache/merge/S-0007/story/README.md > .flai-cache/worktrees/S-0007/README.md"}, true, ""},
			{"another story's worktree", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(other, "README.md")}, false, "it edits no story's worktree but S-0007's, whose rebase merge its run settles, and there only the round's conflicting paths: .flai-cache/worktrees/S-0007/flai/a.go"},
			{"a file of the story's that does not conflict", Call{Kind: FileWrite, Name: "Edit", Path: filepath.Join(story, "flai", "b.go")}, false, "it edits only the conflicting paths of S-0007's rebase merge round, in its worktree: .flai-cache/worktrees/S-0007/flai/a.go, .flai-cache/worktrees/S-0007/README.md"},
			{"a conflicting path under .claude", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(story, ".claude", "settings.json")}, false, "it edits nothing in a .git or .claude folder, nor a .mcp.json, even under .flai-cache/worktrees/"},
			{"the story's worktree's .git file", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(story, ".git")}, false, "in a .git or .claude folder"},
			{"the upgrade session's worktree", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(root, ".flai-cache", "upgrade", "worktree", "CLAUDE.md")}, false, "it edits only the conflicting paths of S-0007's rebase merge round"},
			{"the merge's state", Call{Kind: FileWrite, Name: "Write", Path: filepath.Join(root, ".flai-cache", "merge", "S-0007", "session.json")}, false, "it edits only the conflicting paths of S-0007's rebase merge round"},
			{"a redirect into another story's worktree", Call{Kind: Shell, Command: "echo x > .flai-cache/worktrees/S-0008/README.md"}, false, "this writes .flai-cache/worktrees/S-0008/README.md, and it edits no story's worktree but S-0007's"},
			{"flai upgrade status --story", Call{Kind: Shell, Command: "flai upgrade status --story S-0007 --json"}, true, ""},
			{"flai upgrade resolve --story", Call{Kind: Shell, Command: "flai upgrade resolve --story S-0007 flai/a.go 1 --note x"}, true, ""},
			{"flai upgrade resolve --story= --open", Call{Kind: Shell, Command: `flai upgrade resolve README.md 2 --story=S-0007 --open --note "both changed it"`}, true, ""},
			{"flai upgrade block --story --say", Call{Kind: Shell, Command: `flai upgrade block --story S-0007 README.md 2 --say "kept the story's line"`}, true, ""},
			{"flai upgrade block --story= --json --say=", Call{Kind: Shell, Command: `flai upgrade block README.md 2 --story=S-0007 --json --say="kept it"`}, true, ""},
			{"flai upgrade resolve on another story", Call{Kind: Shell, Command: "flai upgrade resolve --story S-0008 a.md 1 --note x"}, false, "its run settles S-0007's rebase merge, so it runs flai upgrade resolve with --story S-0007, and on no other merge"},
			{"flai upgrade resolve with no story", Call{Kind: Shell, Command: "flai upgrade resolve a.md 1 --note x"}, false, "so it runs flai upgrade resolve with --story S-0007"},
			{"flai upgrade block --say with no story", Call{Kind: Shell, Command: "flai upgrade block a.md 1 --say hi"}, false, "so it runs flai upgrade block with --story S-0007"},
			{"flai upgrade block --story --restore", Call{Kind: Shell, Command: "flai upgrade block --story S-0007 README.md 2 --restore"}, false, "it may run flai upgrade block only with --say"},
			{"flai upgrade block --story --approve", Call{Kind: Shell, Command: "flai upgrade block --story=S-0007 README.md 2 --approve"}, false, "it may run flai upgrade block only with --say"},
			{"git add in the story's worktree", Call{Kind: Shell, Command: "git -C .flai-cache/worktrees/S-0007 add README.md"}, false, "cannot run"},
			{"git rebase --continue", Call{Kind: Shell, Command: "git -C .flai-cache/worktrees/S-0007 rebase --continue"}, false, "cannot run"},
			{"git commit", Call{Kind: Shell, Command: "git commit -m merged"}, false, "cannot run"},
		} {
			c.call.Role = RoleMerge
			v := Decide(gr, c.call)
			switch {
			case c.allow && v.Outcome != Allow:
				t.Errorf("%s (file %v): refused: %s", c.name, gr.RoleFile != nil, v.Reason)
			case !c.allow && (v.Outcome != Deny || !strings.Contains(v.Reason, c.want) || !strings.Contains(v.Reason, ends) || !strings.Contains(v.Reason, "ADR-0400).")):
				t.Errorf("%s (file %v): %+v, want a refusal with %q that says how to record a block of S-0007's merge", c.name, gr.RoleFile != nil, v, c.want)
			}
		}
	}
	unread := merger
	unread.Merge = &MergeScope{Story: "S-0007", Problem: "its rebase merge could not be read: no rebase merge is open"}
	if v := Decide(unread, Call{Role: RoleMerge, Kind: FileWrite, Name: "Edit", Path: filepath.Join(story, "flai", "a.go")}); v.Outcome != Deny || !strings.Contains(v.Reason, "its rebase merge could not be read") {
		t.Errorf("an edit with the merge unread: %+v", v)
	}
}

// orchestrating is a guard in an orchestrator session under permissions p,
// held to file, flai's baseline file when nil, its threads told apart by
// orchestratorOpeners.
func orchestrating(p manifest.Permissions, file *roles.Role) Guard {
	return Guard{Commands: append(slices.Clone(g.Commands), "plan", "queue", "subproject"), Role: RoleOrchestrate, Permissions: p,
		Design: "design", RoleFile: file, Opener: orchestratorOpeners, Agent: "system-flow"}
}

// orchestratorOpeners knows TH-0001, which the orchestrator opened, TH-0002,
// a story's planner's, and TH-0003, which the session named by the hook's
// FLAI_AGENT, system-flow, opened.
func orchestratorOpeners(id string) (string, error) {
	switch id {
	case "TH-0001":
		return "orchestrator", nil
	case "TH-0002":
		return "planner-S-0002", nil
	case "TH-0003":
		return "system-flow", nil
	}
	return "", errors.New("no such thread")
}

// S-0416, ADR-0207: the orchestrator is held to its role file: a call its
// rule in Go allowed is refused when the file leaves it out, with the file's
// reason, the call, and, when an entry under a setting that is off would
// allow it, that setting; and a call the file adds passes, where its rule in
// Go refused it.
func TestTheOrchestratorIsHeldToItsRoleFile(t *testing.T) {
	publish := Call{Role: RoleOrchestrate, Kind: FlaiTool, Tool: ReleasePublish}
	noPublish := orchestrating(allOn, builtInFile(t, "orchestrator", "  - setting: orchestration.permissions.publish\n    tools: [release_publish]\n", ""))
	want := "the role orchestrator cannot call release_publish: its role file lists no such call. Ask the operator with thread_open on the item if it needs doing (design/workflows/roles/orchestrator.md, ADR-0207)."
	if v := Decide(noPublish, publish); v.Outcome != Deny || v.Reason != want || v.Call != ReleasePublish || v.Needs != "" {
		t.Errorf("release_publish left out of the file, publish on: %+v", v)
	}
	if v := Decide(orchestrating(allOn, nil), publish); v.Outcome != Allow {
		t.Errorf("release_publish under the baseline file, publish on: %+v", v)
	}

	open := Call{Role: RoleOrchestrate, Kind: FlaiTool, Tool: "thread_open"}
	noOpen := orchestrating(allOn, builtInFile(t, "orchestrator", "  - thread_open\n", ""))
	if v := Decide(noOpen, open); v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role orchestrator cannot call thread_open: its role file lists no such call.") || v.Call != "thread_open" {
		t.Errorf("thread_open left out of the file: %+v", v)
	}
	gated := builtInFile(t, "orchestrator", "  - thread_open\n", "", "    tools: [release_publish]\n", "    tools: [release_publish, thread_open]\n")
	v := Decide(orchestrating(except(manifest.PermitPublish), gated), open)
	if v.Outcome != Deny || !strings.Contains(v.Reason, "cannot call thread_open: it needs orchestration.permissions.publish, which is off.") || v.Call != "thread_open" || v.Needs != "orchestration.permissions.publish" {
		t.Errorf("thread_open under publish, publish off: %+v", v)
	}
	if v := Decide(orchestrating(allOn, gated), open); v.Outcome != Allow {
		t.Errorf("thread_open under publish, publish on: %+v", v)
	}

	issue := Call{Role: RoleOrchestrate, Kind: FlaiTool, Tool: "issue_new"}
	if v := Decide(orchestrating(allOn, nil), issue); v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the orchestrator cannot call issue_new: the orchestrator never does it") || v.Call != "issue_new" {
		t.Errorf("issue_new under the baseline file: %+v", v)
	}
	if v := Decide(orchestrating(manifest.Permissions{}, builtInFile(t, "orchestrator", "  - inbox\n", "  - inbox\n  - issue_new\n")), issue); v.Outcome != Allow {
		t.Errorf("issue_new added to the file: %+v", v)
	}
}

// S-0416: under flai's baseline file, the orchestrator makes each call the
// file lists while its setting is on, as its rules in Go allowed.
func TestTheOrchestratorsBaselineFileAllowsWhatItLists(t *testing.T) {
	input := map[string]json.RawMessage{"revenue_per_week": json.RawMessage("500")}
	tools := []Call{
		{Tool: "activity_log"}, {Tool: "inbox"}, {Tool: "thread_open"}, {Tool: "wait_for_events"},
		{Tool: "thread_reply", Args: Args{ID: "TH-0001"}}, {Tool: "thread_resolve", Args: Args{ID: "TH-0001"}},
		{Tool: "plan", Args: Args{ID: "E-0001"}}, {Tool: "plan", Args: Args{ID: "S-0001"}},
		{Tool: "item_edit", Args: Args{ID: "S-0001", Fields: []string{"cost_of_delay", "id"}, CostOfDelay: input}},
		{Tool: "thread_reply", Args: Args{ID: "TH-0002", Source: "design/x.md"}}, {Tool: "thread_resolve", Args: Args{ID: "TH-0002"}},
		{Tool: "item_edit", Args: Args{ID: "S-0001", Fields: []string{"draft", "id"}}},
		{Tool: "item_move", Args: Args{ID: "S-0001", To: Ready}},
		{Tool: "thread_reply", Args: Args{ID: "TH-0003", Recommendation: true}},
		{Tool: QueueAdd, Args: Args{Story: "S-0001"}}, {Tool: ReleasePublish}, {Tool: SubprojectEdit},
	}
	commands := []string{
		"flai issue new x", "flai issue bump I-0001", "flai queue", "flai thread new S-0001 x",
		"flai thread reply TH-0001 x --by orchestrator", "flai thread resolve TH-0001", "flai plan E-0001", "flai plan S-0001",
		"flai edit S-0001 --revenue-per-week 500", "flai thread reply TH-0002 x", "flai edit S-0001 --no-draft",
		"flai move S-0001 ready", "flai order --by wsjf --apply", "flai thread reply TH-0003 x --recommend",
		"flai accept S-0001 --by orchestrator", "flai move S-0001 done --by orchestrator", "flai queue add S-0001 --by orchestrator",
		"flai subproject add web --kind go --autocommit",
	}
	for _, gr := range []Guard{orchestrating(allOn, nil), orchestrating(allOn, builtInFile(t, "orchestrator"))} {
		for _, c := range tools {
			c.Role, c.Kind = RoleOrchestrate, FlaiTool
			if v := Decide(gr, c); v.Outcome != Allow {
				t.Errorf("%s %+v refused: %s", c.Tool, c.Args, v.Reason)
			}
		}
		for _, c := range commands {
			if v := Decide(gr, Call{Role: RoleOrchestrate, Kind: Shell, Command: c}); v.Outcome != Allow {
				t.Errorf("%s refused: %s", c, v.Reason)
			}
		}
	}
}

// S-0416, S-0220, ADR-0093: the orchestrator's own name under its role file
// is orchestrator alone, not the hook's FLAI_AGENT: a thread that name opened
// is another's, and it neither accepts, enqueues, nor writes to a thread
// naming it.
func TestTheOrchestratorsOwnNameIsOrchestratorAlone(t *testing.T) {
	gr := orchestrating(allOn, nil)
	for c, want := range map[string]string{
		"flai accept S-0001 --by system-flow":          acceptsAsSelf,
		"flai move S-0001 done --by system-flow":       acceptsAsSelf,
		"flai queue add S-0001 --by system-flow":       enqueuesAsSelf,
		"flai thread reply TH-0001 x --by system-flow": writesAsSelf,
		"flai thread resolve TH-0003":                  resolvesOwn,
	} {
		if v := Decide(gr, Call{Role: RoleOrchestrate, Kind: Shell, Command: c}); v.Outcome != Deny || !strings.Contains(v.Reason, want) || v.Call == "" {
			t.Errorf("%s: %+v", c, v)
		}
	}
}

// S-0416: a defined role's call on a thread under own-thread names no author
// with --by but the role itself; the file refuses another, before ADR-0210's
// rule is reached.
func TestADefinedRolesThreadConditionsHoldItToItsOwnName(t *testing.T) {
	r, problem := roles.Parse(reviewerPath, strings.Replace(reviewerFile, "  - flai issue new\n", "  - flai issue new\n  - {call: flai thread reply, when: own-thread}\n", 1))
	if problem != nil {
		t.Fatal(problem)
	}
	gr := reviewer(t, t.TempDir(), manifest.Permissions{})
	gr.RoleFile = &r
	for _, c := range []string{"flai thread reply TH-0001 x", "flai thread reply TH-0001 x --by reviewer"} {
		if v := Decide(gr, roleShell(c)); v.Outcome != Allow {
			t.Errorf("%s refused: %s", c, v.Reason)
		}
	}
	if v := Decide(gr, roleShell("flai thread reply TH-0001 x --by alex")); v.Outcome != Deny || !strings.Contains(v.Reason, "only under own-thread") || strings.Contains(v.Reason, "ADR-0143") {
		t.Errorf("a reply on its own thread naming another: %+v", v)
	}
}

// S-0568, I-0245: every sub-agent and every strategic agent's own call reads
// the roles with flai role, role list, role show, and role definition, but
// none runs flai role run, which starts an agent, nor flai role definition
// with --write in any form, which writes the definitions.
func TestEveryAgentReadsTheRolesButNoneRunsOneOrWritesItsDefinition(t *testing.T) {
	cmds := append(slices.Clone(g.Commands), "role")
	sub := Guard{Commands: cmds, Story: "S-0001", ReadOnly: func(agentType string) bool { return agentType == "verifier" || agentType == "explorer" }}
	plan, orch, curator := planGuard, orchestrator(allOn), itsCurator
	plan.Commands, orch.Commands, curator.Commands = cmds, cmds, append(slices.Clone(itsCurator.Commands), "role")
	reads := []string{"flai role", "flai role list --json", "flai role show planner", "flai role definition planner", "scripts/flai.sh role definition planner"}
	writes := []string{"flai role definition --write", "flai role definition --write planner", "flai role definition --write=true planner"}
	for _, who := range []string{"explorer", "verifier", "general-purpose"} {
		for _, c := range reads {
			if why := sub.Check(bash(who, c)); why != "" {
				t.Errorf("%s: %q refused: %s", who, c, why)
			}
		}
		for _, c := range append([]string{"flai role run reviewer"}, writes...) {
			if why := sub.Check(bash(who, c)); !strings.Contains(why, "a sub-agent ("+who+") cannot run "+strconv.Quote(c)) {
				t.Errorf("%s: %q: %q", who, c, why)
			}
		}
	}
	for _, s := range []struct {
		name string
		gd   Guard
	}{
		{"planner", plan},
		{"orchestrator", orch},
		{"analyzer", Guard{Commands: cmds, Role: RoleAnalyze}},
		{"curator", curator},
	} {
		for _, c := range reads {
			if why := s.gd.Check(bash("", c)); why != "" {
				t.Errorf("the %s: %q refused: %s", s.name, c, why)
			}
		}
		for _, c := range writes {
			if why := s.gd.Check(bash("", c)); !strings.HasPrefix(why, "the "+s.name+" cannot run "+strconv.Quote(c)) {
				t.Errorf("the %s: %q: %q", s.name, c, why)
			}
		}
	}
}

// condAllows is what the condition name allows, as internal/roles says it,
// so that a test of the guard's refusal follows a rewording of the condition
// rather than copying its words (I-0229).
func condAllows(t *testing.T, name string) string {
	t.Helper()
	c, ok := roles.Condition(name)
	if !ok {
		t.Fatalf("internal/roles defines no condition %q", name)
	}
	return c.Allows
}
