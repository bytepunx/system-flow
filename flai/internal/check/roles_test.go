package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/roles"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// roleFile is a valid role file, an analyzer of its own named name, with
// front matter edited by edit: each key's line replaced by the given lines,
// or removed when they are empty.
func roleFile(name string, edit map[string]string) string {
	lines := []string{
		"---",
		"title: Reviewer",
		"updated: 2026-10-28",
		"status: active",
		"name: " + name,
		"role: review",
		"definition:",
		"  description: Reviews what is asked.",
		"  tools: [Read, Grep, Write, mcp__flai__board, mcp__flai__inbox, mcp__flai__issue_new]",
		"action: review",
		"trigger: [asked]",
		"item: none",
		"topics: [analysis]",
		"charge: issues",
		"tools: [inbox, issue_new]",
		"commands: [flai issue new]",
		"files: [\"{design}/reviews/\"]",
		"---",
		"",
		"You are the reviewer.",
		"",
		roles.Marker,
		"",
		"## Project additions",
		"",
	}
	var out []string
	for _, l := range lines {
		key, _, _ := strings.Cut(l, ":")
		if repl, ok := edit[key]; ok {
			if repl != "" {
				out = append(out, repl)
			}
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// rolesProject is a project whose design folder's role files are files.
func rolesProject(t *testing.T, files map[string]string) *workitem.Repo {
	t.Helper()
	repo := planningProject(t, "")
	dir := filepath.Join(repo.Root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return repo
}

// roleFindings are the findings flai check's roles rule gives, without the
// other rules, and without the roles.baseline warnings for the built-in role
// files these projects lack, which TestMissingBuiltinRoleFilesWarn covers.
func roleFindings(repo *workitem.Repo) []Finding {
	c := &checker{repo: repo, res: &Result{}}
	c.roles()
	sortFindings(c.res.Findings)
	var out []Finding
	for _, f := range c.res.Findings {
		if f.Rule != roles.CodeBaseline {
			out = append(out, f)
		}
	}
	return out
}

// S-0419: a project with no role files' folder is warned roles.baseline once
// for each role flai carries a baseline for, naming the file under the
// manifest's design folder and flai upgrade, advisory since flai runs the
// baseline and only the operator's flai upgrade clears it; one with the
// template's files is not.
func TestMissingBuiltinRoleFilesWarn(t *testing.T) {
	builtin := []string{"planner", "orchestrator", "analyzer", "curator", "assistant", "merger", "delegate"}
	bare := planningProject(t, "")
	got := findings(t, bare, roles.CodeBaseline)
	if len(got) != len(builtin) {
		t.Fatalf("a project with no roles folder: %+v, want %d warnings", got, len(builtin))
	}
	for _, name := range builtin {
		rel := "design/workflows/roles/" + name + ".md"
		i := slices.IndexFunc(got, func(f Finding) bool { return f.Path == rel })
		if i < 0 {
			t.Errorf("%s: no roles.baseline warning", rel)
			continue
		}
		f := got[i]
		if f.Level != Warning || !f.advisory || f.Line != 1 || !strings.Contains(f.Message, rel+" is missing: flai runs the "+name+" from the baseline") || !strings.Contains(f.Message, "run flai upgrade") {
			t.Errorf("%s: %+v", rel, f)
		}
	}

	full := planningProject(t, "")
	writeTemplateRoles(t, full.Root)
	if got := findings(t, full, roles.CodeBaseline); len(got) != 0 {
		t.Errorf("a project with the template's role files: %+v", got)
	}
}

// ADR-0433 §1: a delegate.md that does not parse is one roles.file error on
// it, and not roles.baseline, since the file is there; the rest of the
// project's findings stay as they were with the template's.
func TestADelegateFileThatDoesNotParseIsReported(t *testing.T) {
	repo := planningProject(t, "")
	writeTemplateRoles(t, repo.Root)
	if got := findings(t, repo, roles.CodeFile); len(got) != 0 {
		t.Fatalf("the template's role files: %+v", got)
	}
	writeFile(t, filepath.Join(repo.Root, "design", "workflows", "roles", "delegate.md"), "---\nname: delegate\nrole: [\n---\n")
	got := findings(t, repo, roles.CodeFile)
	if len(got) != 1 || got[0].Path != "design/workflows/roles/delegate.md" || got[0].Level != Error || !strings.Contains(got[0].Message, "does not parse") {
		t.Errorf("roles.file: %+v, want one on delegate.md", got)
	}
	if got := findings(t, repo, roles.CodeBaseline); len(got) != 0 {
		t.Errorf("roles.baseline for a file that is there: %+v", got)
	}
}

// writeTemplateRoles copies the template's role files into the project at
// root, as flai new renders them.
func writeTemplateRoles(t *testing.T, root string) {
	t.Helper()
	const shipped = "../../../template/root/design/workflows/roles"
	dir := filepath.Join(root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"planner", "orchestrator", "analyzer", "curator", "assistant", "merger", "delegate"} {
		data, err := os.ReadFile(filepath.Join(shipped, name+".md"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".md"), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// S-0415: the roles a convention may list beside flai's own are the verbs
// the project's role files define; files that do not parse define none.
func TestDefinedRolesAreTheRoleFilesVerbs(t *testing.T) {
	repo := rolesProject(t, map[string]string{"auditor.md": roleFile("auditor", nil)})
	c := &checker{repo: repo, res: &Result{}}
	if got := strings.Join(c.definedRoles(), ","); got != "review" {
		t.Errorf("defined roles: %q", got)
	}
	broken := rolesProject(t, map[string]string{"reviewer.md": "---\nrole: [\n---\n"})
	c = &checker{repo: broken, res: &Result{}}
	if got := c.definedRoles(); len(got) != 0 {
		t.Errorf("defined roles of a file that does not parse: %q", got)
	}
}

// S-0414: valid role files, and the index beside them, are not reported, a
// definition's flai MCP read tool among them, and flai check runs the rule.
func TestValidRoleFilesAreClean(t *testing.T) {
	repo := rolesProject(t, map[string]string{
		"README.md":   "# Roles\n\nNo front matter: the index is not a role.\n",
		"reviewer.md": roleFile("reviewer", nil),
	})
	if got := roleFindings(repo); len(got) != 0 {
		t.Errorf("valid role files: %+v", got)
	}
	for _, code := range []string{roles.CodeFile, roles.CodeGrant, roles.CodeDefinition} {
		if got := findings(t, repo, code); len(got) != 0 {
			t.Errorf("flai check on valid role files, %s: %+v", code, got)
		}
	}
}

// S-0535 (ADR-0211), S-0748 (ADR-0304): a trigger naming each new event, and
// each trigger condition on its event, passes flai check, to on a state of
// the baseline workflow and under its old names, and to qualifies item_move
// beside the {event: moved} it qualifies.
func TestNewTriggerEventsAndConditionsAreClean(t *testing.T) {
	repo := rolesProject(t, map[string]string{"reviewer.md": roleFile("reviewer", map[string]string{
		"trigger": "trigger: [asked, {event: moved}, {event: thread}, {event: planned}, {event: ready-empty}, {event: release-due}, " +
			"{event: moved, when: {to: review}}, {event: moved, when: {to: backlog}}, {event: moved, when: {to: in-progress}}, " +
			"{event: moved, when: to-review}, {event: moved, when: to-backlog}, {event: edited, when: draft-changed}, {event: thread, when: awaits-orchestrator}]",
		"  tools":  "  tools: [Read, Grep, Write, mcp__flai__board, mcp__flai__inbox, mcp__flai__issue_new, mcp__flai__item_move]",
		"tools":    "tools: [inbox, issue_new, {call: item_move, when: {to: backlog}}]",
		"commands": "commands: [flai issue new, {call: flai move, when: to-backlog}]",
	})})
	if got := roleFindings(repo); len(got) != 0 {
		t.Errorf("the new events and conditions: %+v", got)
	}
	if got := findings(t, repo, roles.CodeFile); len(got) != 0 {
		t.Errorf("flai check on the new events and conditions: %+v", got)
	}
}

// S-0535 (ADR-0211): each new trigger condition on an event it does not
// qualify is roles.file on the trigger's line.
func TestNewTriggerConditionsOnTheWrongEvent(t *testing.T) {
	for _, tc := range []struct{ trigger, says string }{
		{"{event: edited, when: {to: review}}", "it qualifies an {event} entry for moved"},
		{"{event: edited, when: to-review}", "it qualifies an {event} entry for moved"},
		{"{event: accepted, when: to-backlog}", "it qualifies an {event} entry for moved"},
		{"{event: moved, when: draft-changed}", "it qualifies an {event} entry for edited"},
		{"{event: thread-opened, when: awaits-orchestrator}", "it qualifies an {event} entry for thread"},
	} {
		repo := rolesProject(t, map[string]string{"reviewer.md": roleFile("reviewer", map[string]string{"trigger": "trigger: [asked, " + tc.trigger + "]"})})
		got := roleFindings(repo)
		if len(got) != 1 || got[0].Level != Error || got[0].Rule != roles.CodeFile || got[0].Line != 11 || !strings.Contains(got[0].Message, tc.says) {
			t.Errorf("%s: %+v, want one roles.file error on line 11 saying %q", tc.trigger, got, tc.says)
		}
	}
}

// S-0748 (ADR-0304 §2, §4): a role file whose to names a state the
// workflow lacks is a roles.file error, and one whose call names a state past
// the initial one a roles.grant error, each on its entry's line.
func TestToOnAStateTheWorkflowLacksIsAFinding(t *testing.T) {
	for _, tc := range []struct{ field, line, rule, says string }{
		{"trigger", "trigger: [asked, {event: moved, when: {to: verifying}}]", roles.CodeFile, `state "verifying" is none of the workflow's states`},
		{"tools", "tools: [inbox, issue_new, {call: item_move, when: {to: verifying}}]", roles.CodeFile, `state "verifying" is none of the workflow's states`},
		{"tools", "tools: [inbox, issue_new, {call: item_move, when: {to: ready}}]", roles.CodeGrant, "a move to ready is to-ready's"},
	} {
		repo := rolesProject(t, map[string]string{"reviewer.md": roleFile("reviewer", map[string]string{tc.field: tc.line})})
		got := roleFindings(repo)
		want := 11
		if tc.field == "tools" {
			want = 15
		}
		if len(got) != 1 || got[0].Level != Error || got[0].Rule != tc.rule || got[0].Line != want || !strings.Contains(got[0].Message, tc.says) {
			t.Errorf("%s: %+v, want one %s error on line %d saying %q", tc.line, got, tc.rule, want, tc.says)
		}
	}
}

// S-0755 (ADR-0307 §1): a to condition naming a state the project's own
// workflow file adds passes flai check, as the role is judged against the
// board the project runs, not the baseline.
func TestToOnAStateOfTheProjectsWorkflowFileIsClean(t *testing.T) {
	repo := rolesProject(t, map[string]string{"reviewer.md": roleFile("reviewer", map[string]string{
		"trigger": "trigger: [asked, {event: moved, when: {to: qa}}]",
	})})
	if got := roleFindings(repo); len(got) != 1 || !strings.Contains(got[0].Message, `state "qa" is none of the workflow's states`) {
		t.Fatalf("on the baseline, a to on qa: %+v, want the one roles.file finding", got)
	}
	board := filepath.Join(repo.Root, "design", "workflows", "board.md")
	if err := os.WriteFile(board, []byte(qaBoard(t)), 0o644); err != nil {
		t.Fatal(err)
	}
	reopened, err := workitem.Open(repo.Root)
	if err != nil {
		t.Fatal(err)
	}
	if got := roleFindings(reopened); len(got) != 0 {
		t.Errorf("with the project's file adding qa, a to on qa: %+v, want none", got)
	}
}

// S-0536 (ADR-0209 §1): continuous, alone or beside other entries, is a
// roles.file error on its entry's line.
func TestContinuousTriggerIsAFinding(t *testing.T) {
	for _, tc := range []struct {
		trigger string
		line    int
	}{
		{"trigger: [continuous]", 11},
		{"trigger:\n  - asked\n  - continuous", 13},
	} {
		repo := rolesProject(t, map[string]string{"reviewer.md": roleFile("reviewer", map[string]string{"trigger": tc.trigger})})
		got := findings(t, repo, roles.CodeFile)
		if len(got) != 1 || got[0].Level != Error || got[0].Path != "design/workflows/roles/reviewer.md" || got[0].Line != tc.line || !strings.Contains(got[0].Message, "no longer flai's (ADR-0209 §1)") {
			t.Errorf("%q: %+v, want one roles.file error on line %d saying continuous is no longer flai's", tc.trigger, got, tc.line)
		}
	}
}

// S-0414: flai check reports roles.file, roles.grant, and roles.definition as
// errors on the line of the field each is about, in the role file.
func TestRoleFileProblemsAreErrorsOnTheirLine(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit map[string]string
		code string
		line int
		says string
	}{
		{"a status outside the allowed ones", map[string]string{"status": "status: live"}, roles.CodeFile, 4, `status is "live"`},
		{"a field the format does not have", map[string]string{"item": "item: none\ncolour: red"}, roles.CodeFile, 13, "does not parse"},
		{"an unknown condition", map[string]string{"tools": "tools: [inbox, issue_new, {call: thread_reply, when: sometimes}]"}, roles.CodeFile, 15, `condition "sometimes"`},
		{"a gated call named plainly", map[string]string{"tools": "tools: [inbox, issue_new, item_move]"}, roles.CodeGrant, 15, "item_move named plainly"},
		{"a call no setting allows", map[string]string{"commands": "commands: [flai issue new, flai push]"}, roles.CodeGrant, 16, "flai push is never granted"},
		{"a flai MCP tool the rules refuse", map[string]string{"tools": "tools: [inbox]"}, roles.CodeDefinition, 9, "mcp__flai__issue_new"},
		{"an edit tool and no files", map[string]string{"files": "files: []"}, roles.CodeDefinition, 9, "definition.tools lists Write"},
		{"no definition", map[string]string{"definition": "", "  description": "", "  tools": ""}, roles.CodeDefinition, 1, "needs definition"},
	} {
		repo := rolesProject(t, map[string]string{"reviewer.md": roleFile("reviewer", tc.edit)})
		got := roleFindings(repo)
		if len(got) != 1 {
			t.Errorf("%s: want one finding, got %+v", tc.name, got)
			continue
		}
		f := got[0]
		if f.Level != Error || f.Rule != tc.code || f.Path != "design/workflows/roles/reviewer.md" || f.Line != tc.line || !strings.Contains(f.Message, tc.says) {
			t.Errorf("%s: %+v, want an error %s on line %d saying %q", tc.name, f, tc.code, tc.line, tc.says)
		}
		if all := findings(t, repo, tc.code); len(all) != 1 {
			t.Errorf("%s: flai check gives %+v under %s", tc.name, all, tc.code)
		}
	}
}

// S-0414: a role file that does not load leaves the others checked, and two
// roles with one name are one finding, on the second's name line.
func TestRoleFilesAreCheckedTogether(t *testing.T) {
	repo := rolesProject(t, map[string]string{
		"broken.md":   "no front matter\n",
		"reviewer.md": roleFile("reviewer", map[string]string{"role": "role: plan", "action": "action: plan"}),
	})
	got := roleFindings(repo)
	if len(got) != 2 {
		t.Fatalf("want the broken file and the planner's action: %+v", got)
	}
	if got[0].Path != "design/workflows/roles/broken.md" || got[0].Rule != roles.CodeFile || got[0].Line != 1 {
		t.Errorf("the file that does not load: %+v", got[0])
	}
	if got[1].Path != "design/workflows/roles/reviewer.md" || got[1].Line != 10 || !strings.Contains(got[1].Message, "action plan is the planner's") {
		t.Errorf("the other file is still checked: %+v", got[1])
	}
}

// S-0414: the role files this repository ships give flai check no finding.
func TestShippedRoleFilesAreClean(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: reads the monorepo")
	}
	repo, err := workitem.Open("../../..")
	if err != nil {
		t.Skip("monorepo not present")
	}
	list, _, err := roles.Load(repo.Root, repo.Manifest.Layout["design"])
	if err != nil || len(list) == 0 {
		t.Fatalf("the repository's role files: %d, %v", len(list), err)
	}
	for _, f := range roleFindings(repo) {
		t.Errorf("%s:%d: %s: %s", f.Path, f.Line, f.Rule, f.Message)
	}
}

// S-0553: a built-in role's .claude/agents/<name>.md is warned
// roles.definition when it is neither the link ADR-0236 names, its target
// there or not, nor a copy equal to the definition generated from the role
// file, naming the first field that differs; a missing file is no finding.
func TestBuiltinAgentCopyIsTheLinkOrTheGeneratedDefinition(t *testing.T) {
	generated := func(t *testing.T, root, name string) roles.Generated {
		t.Helper()
		r, _, err := roles.Builtin(root, "design", name)
		if err != nil {
			t.Fatal(err)
		}
		g, err := roles.Generate(r)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	cases := []struct {
		name  string
		write func(t *testing.T, path string, g roles.Generated)
		want  []string // what the finding's message holds; nil means no finding
		line  int
	}{
		{"matching copy", func(t *testing.T, path string, g roles.Generated) {
			writeFile(t, path, string(g.File()))
		}, nil, 0},
		{"drifted description", func(t *testing.T, path string, g roles.Generated) {
			g.Description = "Plans whatever it likes."
			writeFile(t, path, string(g.File()))
		}, []string{".claude/agents/planner.md is a copy whose description differs", "design/workflows/roles/planner.md", "flai role definition --write", "ln -sf ../../.flai-cache/agents/planner.md .claude/agents/planner.md (ADR-0236)"}, 3},
		{"drifted prompt", func(t *testing.T, path string, g roles.Generated) {
			g.Prompt += "\n\nAlso do something else."
			writeFile(t, path, string(g.File()))
		}, []string{"whose prompt differs"}, 1},
		{"accepted link, target missing", func(t *testing.T, path string, _ roles.Generated) {
			if err := os.Symlink("../../.flai-cache/agents/planner.md", path); err != nil {
				t.Fatal(err)
			}
		}, nil, 0},
		{"link elsewhere", func(t *testing.T, path string, _ roles.Generated) {
			if err := os.Symlink("../../design/workflows/roles/planner.md", path); err != nil {
				t.Fatal(err)
			}
		}, []string{"is a symbolic link to ../../design/workflows/roles/planner.md", "it should be the link ../../.flai-cache/agents/planner.md", "(ADR-0236)"}, 1},
		{"missing file", nil, nil, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := planningProject(t, "")
			writeTemplateRoles(t, repo.Root)
			dir := filepath.Join(repo.Root, ".claude", "agents")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			if tc.write != nil {
				tc.write(t, filepath.Join(dir, "planner.md"), generated(t, repo.Root, "planner"))
			}
			var got []Finding
			for _, f := range roleFindings(repo) {
				if f.Rule == roles.CodeDefinition {
					got = append(got, f)
				}
			}
			if tc.want == nil {
				if len(got) != 0 {
					t.Fatalf("want no finding: %+v", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("want one roles.definition finding: %+v", got)
			}
			f := got[0]
			if f.Level != Warning || f.advisory || f.Path != filepath.Join(".claude", "agents", "planner.md") || f.Line != tc.line {
				t.Errorf("finding: %+v", f)
			}
			for _, w := range tc.want {
				if !strings.Contains(f.Message, w) {
					t.Errorf("message %q lacks %q", f.Message, w)
				}
			}
		})
	}
}

// ADR-0433 §4: a class of the delegate's flai cannot read, a key of its that
// is no class, and a class of another role's are manifest.roles errors, each
// on its key's line, and a class that is on, written or not, is no finding.
func TestTheDelegatesClassesAreCheckedOnTheirLines(t *testing.T) {
	findings := func(block string) (out []Finding, last int) {
		t.Helper()
		repo := planningProject(t, block)
		data, err := os.ReadFile(filepath.Join(repo.Root, "system-flow.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		c := &checker{repo: repo, res: &Result{}}
		c.layout()
		c.roles()
		for _, f := range c.res.Findings {
			if f.Rule == "manifest.roles" {
				out = append(out, f)
			}
		}
		return out, strings.Count(string(data[:strings.Index(string(data), "roles:\n")]), "\n") + 1
	}
	got, roles := findings("roles:\n  delegate:\n    permissions:\n      design: true\n      scope: maybe\n      spend:\n      publish: true\n      desing: false\n  reviewer:\n    permissions:\n      host: true\n")
	want := map[string]int{"scope": 4, "spend": 5, "publish": 6, "desing": 7, "host": 10}
	for name, line := range want {
		role := "delegate"
		if name == "host" {
			role = "reviewer"
		}
		key := "roles." + role + ".permissions." + name + " "
		if i := slices.IndexFunc(got, func(f Finding) bool { return strings.HasPrefix(f.Message, key) }); i < 0 || got[i].Line != roles+line || got[i].Level != Error {
			t.Errorf("%s: want an error on line %d, got %+v", key, roles+line, got)
		}
	}
	// no file here defines either role, a warning each
	if len(got) != len(want)+2 {
		t.Errorf("%d findings, want %d: %+v", len(got), len(want)+2, got)
	}
	if got, _ := findings("roles:\n  delegate:\n    permissions:\n      design: true\n      scope: false\n"); slices.ContainsFunc(got, func(f Finding) bool { return f.Level == Error || strings.Contains(f.Message, "permissions") }) {
		t.Errorf("classes that are on and off: %+v", got)
	}
}
