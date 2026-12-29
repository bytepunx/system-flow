package roles

import (
	"slices"
	"strings"
	"testing"
)

// ADR-0250 §2: each field a start prompt may name renders its value, set or
// empty, and the rendered text is trimmed.
func TestRenderStartRendersEachField(t *testing.T) {
	cases := []struct {
		field, tmpl string
		set         StartFields
		want, empty string
	}{
		{".Name", "{{.Name}}", StartFields{Name: "planner-S-0001"}, "planner-S-0001", ""},
		{".Root", "{{.Root}}", StartFields{Root: "/home/op/project"}, "/home/op/project", ""},
		{".Role", "{{.Role}}", StartFields{Role: "plan"}, "plan", ""},
		{".RoleName", "{{.RoleName}}", StartFields{RoleName: "planner"}, "planner", ""},
		{".File", "{{.File}}", StartFields{File: "design/workflows/roles/planner.md"}, "design/workflows/roles/planner.md", ""},
		{".Body", "{{.Body}}", StartFields{Body: "You are the planner."}, "You are the planner.", ""},
		{".Item", "{{.Item}}", StartFields{Item: "S-0001"}, "S-0001", ""},
		{".Kind", "{{.Kind}}", StartFields{Kind: "story"}, "story", ""},
		{".AskedOn", "{{.AskedOn}}", StartFields{AskedOn: "TH-0007"}, "TH-0007", ""},
		{".Reasons", "{{range .Reasons}}{{.Line}}|{{.Prime}};{{end}}", StartFields{Reasons: []StartReason{{Line: "S-0001 moved to review", Prime: "review:S-0001"}, {Line: "the schedule came round"}}}, "S-0001 moved to review|review:S-0001;the schedule came round|;", ""},
		{".Primed", "{{if .Primed}}primed{{else}}not primed{{end}}", StartFields{Primed: true}, "primed", "not primed"},
		{".PrimeForms", "{{range .PrimeForms}}{{.}};{{end}}", StartFields{PrimeForms: []string{"review:S-0001", "ready-empty"}}, "review:S-0001;ready-empty;", ""},
		{".Queue", "{{if .Queue}}queue{{else}}no queue{{end}}", StartFields{Queue: true}, "queue", "no queue"},
		{".Focus", "{{.Focus}}", StartFields{Focus: "risk"}, "risk", ""},
		{".Since", "{{.Since}}", StartFields{Since: "2026-11-01"}, "2026-11-01", ""},
		{".Inputs", "{{range .Inputs}}{{.Name}}={{.Value}};{{end}}", StartFields{Inputs: []StartInput{{Name: "scope", Value: "the flai CLI"}}}, "scope=the flai CLI;", ""},
	}
	if len(cases) != len(StartFieldNames()) {
		t.Fatalf("%d cases for %d fields %v", len(cases), len(StartFieldNames()), StartFieldNames())
	}
	for i, c := range cases {
		if StartFieldNames()[i] != c.field {
			t.Errorf("field %d is %s, want %s in ADR-0250 §2's order", i, StartFieldNames()[i], c.field)
		}
		r := Role{Name: "reviewer", Path: "design/workflows/roles/reviewer.md", Start: "\n  " + c.tmpl + "\n\n"}
		if err := ValidateStart(r.Start); err != nil {
			t.Errorf("%s: ValidateStart = %v", c.field, err)
		}
		if got, err := r.RenderStart("design", c.set); err != nil || got != c.want {
			t.Errorf("%s set: %q, %v, want %q", c.field, got, err, c.want)
		}
		if got, err := r.RenderStart("design", StartFields{}); err != nil || got != c.empty {
			t.Errorf("%s empty: %q, %v, want %q", c.field, got, err, c.empty)
		}
	}
}

// ADR-0250 §1: a project's Start prompt section is rendered over the same
// fields and appended to the rendered start after a blank line, and left
// out of the definition's prompt.
func TestRenderStartAppendsTheProjectsAdditions(t *testing.T) {
	body := "\nYou are the reviewer.\n\n" + Marker + "\n\n## Project additions\n\n- Name the file.\n\n### Start prompt\n\nAlso read {{.Item}}'s narrative.\n\n### Later\n\nMore.\n"
	r, p := Parse("design/workflows/roles/reviewer.md", "---\nname: reviewer\nstart: |\n  Review {{.Item}}.\n---\n"+body)
	if p != nil {
		t.Fatal(p)
	}
	if r.StartAdditions != "Also read {{.Item}}'s narrative." || r.StartAdditionsLine != 15 {
		t.Errorf("additions %q at line %d, want line 15", r.StartAdditions, r.StartAdditionsLine)
	}
	got, err := r.RenderStart("design", StartFields{Item: "S-0042"})
	if want := "Review S-0042.\n\nAlso read S-0042's narrative."; err != nil || got != want {
		t.Errorf("RenderStart = %q, %v, want %q", got, err, want)
	}
	if want := "You are the reviewer.\n\n## Project additions\n\n- Name the file.\n\n### Later\n\nMore."; Prompt(r.Body) != want {
		t.Errorf("Prompt = %q, want %q", Prompt(r.Body), want)
	}
}

// ADR-0250 §1: a role the project defines whose file has no start renders
// flai's default, which says what flai said before start prompts were data
// (harness.definedPrompt), with no item and no inputs, and on a story with
// inputs; a built-in role with no start takes the baseline's.
func TestADefinedRoleWithNoStartRendersTheDefault(t *testing.T) {
	r := Role{Name: "reviewer", Path: "design/workflows/roles/reviewer.md", Role: "review"}
	if r.StartTemplate("design") != DefaultStart {
		t.Fatalf("StartTemplate = %q, want DefaultStart", r.StartTemplate("design"))
	}
	f := StartFields{Name: "reviewer", Root: "/home/op/project", Role: "review", RoleName: "reviewer", File: r.Path, Body: "You are the reviewer.\n\nRead the diff."}
	got, err := r.RenderStart("design", f)
	want := "You are reviewer, the reviewer role this project defines in design/workflows/roles/reviewer.md, started by flai serve on this host because the operator asked for a run of it, in the project at /home/op/project. Your role file says what you are and what you do:\n\nYou are the reviewer.\n\nRead the diff.\n\nThis run is on no item: it works the project as your role file says. Prime your session with flai prime --role review (or the flai MCP tool prime with role review), which prints the conventions you work by, and briefs the design your role's topics select. A brief is not the document: read the section that bears on your work with the flai MCP tool doc_get and its heading before relying on it, and find sections by their words with doc_search. Call the flai MCP tool inbox.\n\nThe run has no inputs.\n\nWork in the main checkout. flai guard holds every call you make to what your role file allows: never work around a refusal, by another tool, another command, or the shell. A refusal from flai guard or from flai ends that attempt.\n\nWhen an input the operator owns is missing, do not guess past it: ask with the flai MCP tool thread_open on the item it concerns, your recommended answer first, do what needs no answer meanwhile, and hold the flai MCP tool wait_for_events, again each time it returns, until the thread is answered; then go on.\n\nEnd with a one-line summary of what you did: flai serve logs the run's activity in wip/agents/reviewer.md with it, with the run's cost, so you need not log it yourself with activity_log."
	if err != nil || got != want {
		t.Errorf("no item, no inputs:\n%q, %v\nwant\n%q", got, err, want)
	}

	f.Name, f.Item, f.Kind = "reviewer-S-0042", "S-0042", "story"
	f.Inputs = []StartInput{{Name: "scope", Value: "the flai CLI"}, {Name: "depth", Value: "deep"}}
	got, err = r.RenderStart("design", f)
	want = "You are reviewer-S-0042, the reviewer role this project defines in design/workflows/roles/reviewer.md, started by flai serve on this host because the operator asked for a run of it on S-0042, in the project at /home/op/project. Your role file says what you are and what you do:\n\nYou are the reviewer.\n\nRead the diff.\n\nThis run is on S-0042: read it with the flai MCP tool item_get, and what it links with item_get and doc_get. Prime your session with flai prime --role review --story S-0042 (or the flai MCP tool prime with role review and story S-0042), which prints the conventions you work by and what S-0042 names whole, and briefs the design your role's topics select. A brief is not the document: read the section that bears on your work with the flai MCP tool doc_get and its heading before relying on it, and find sections by their words with doc_search. Call the flai MCP tool inbox.\n\nThe run's inputs, in the order given:\n\n- scope: the flai CLI\n- depth: deep\n\nWork in the main checkout. flai guard holds every call you make to what your role file allows: never work around a refusal, by another tool, another command, or the shell. A refusal from flai guard or from flai ends that attempt.\n\nWhen an input the operator owns is missing, do not guess past it: ask with the flai MCP tool thread_open on S-0042, your recommended answer first, do what needs no answer meanwhile, and hold the flai MCP tool wait_for_events, again each time it returns, until the thread is answered; then go on.\n\nEnd with a one-line summary of what you did: flai serve logs the run's activity in wip/agents/reviewer.md with it, with the run's cost, so you need not log it yourself with activity_log."
	if err != nil || got != want {
		t.Errorf("a story with two inputs:\n%q, %v\nwant\n%q", got, err, want)
	}

	// S-1063: a run flai serve started for a reply is told the thread
	f.Inputs = nil
	f.Reasons = []StartReason{{Line: "thread TH-0007 has a reply to reviewer-S-0042: Which diff?"}}
	got, err = r.RenderStart("design", f)
	for _, w := range []string{
		"started by flai serve on this host for the reasons below on S-0042,",
		"The run has no inputs.\n\nflai serve started this run for:\n\n- thread TH-0007 has a reply to reviewer-S-0042: Which diff?\n\nRead each thread a reason names with the flai MCP tool thread_get",
	} {
		if err != nil || !strings.Contains(got, w) {
			t.Errorf("a run started for a reply lacks %q:\n%s, %v", w, got, err)
		}
	}
	if strings.Contains(got, "because the operator asked") {
		t.Errorf("a run started for a reason says the operator asked for it:\n%s", got)
	}
	if err := ValidateStart(DefaultStart); err != nil {
		t.Errorf("ValidateStart(DefaultStart) = %v", err)
	}

	for _, name := range baselineNames {
		b := Role{Name: name}
		if got := b.StartTemplate("design"); got != baselineRole("design", name).Start {
			t.Errorf("%s: StartTemplate = %q, want the baseline's", name, got)
		}
	}
	r.Start = "Hello {{.Name}}."
	if got, err := r.RenderStart("design", f); err != nil || got != "Hello reviewer-S-0042." {
		t.Errorf("the file's start: %q, %v", got, err)
	}
}

// I-0475: a cost of delay orders only the stories that wait in the backlog
// and ready. The baseline planner, in its start prompt for a story and in
// its body, asks for no cost of delay input on a story that has left ready,
// reading its status first; the baseline orchestrator resolves a story
// planner's cost of delay question on such a story and escalates none.
func TestTheBaselineAsksNoCostOfDelayOnAStoryUnderWay(t *testing.T) {
	planner := baselineRole("design", "planner")
	start, err := planner.RenderStart("design", StartFields{Name: "planner-S-0940", Root: "/home/op/project", Role: "plan", RoleName: "planner", Item: "S-0940", Kind: "story"})
	if err != nil {
		t.Fatal(err)
	}
	for where, text := range map[string]string{"start": start, "body": Prompt(planner.Body)} {
		for _, w := range []string{
			"A cost of delay orders only the stories that wait in the backlog and ready",
			"says it needs no cost of delay input now, so write no cost of delay value and ask for no input",
			"that the story is under way, so a value would order nothing",
			"Ask for a story's cost of delay input only while the story is in the backlog or ready",
			"just before you ask, since it may have moved on while you planned, and on a story that has left ready ask nothing.",
		} {
			if !strings.Contains(text, w) {
				t.Errorf("the planner's %s lacks %q:\n%s", where, w, text)
			}
		}
	}

	orchestrator := baselineRole("design", "orchestrator")
	start, err = orchestrator.RenderStart("design", StartFields{Name: "orchestrator", Root: "/home/op/project", Role: "orchestrate", RoleName: "orchestrator"})
	if err != nil {
		t.Fatal(err)
	}
	for where, text := range map[string]string{"start": start, "body": Prompt(orchestrator.Body)} {
		for _, w := range []string{
			"when it has left ready, as one in progress or in review has, answer a cost of delay question on it with",
			"saying the figure orders nothing now that the story is under way, and resolve the thread with",
			"setting no input, whatever state the story was in when the planner asked.",
			"or, on a story still in the backlog or ready, for a cost of delay input other than a backlog story's first",
		} {
			if !strings.Contains(text, w) {
				t.Errorf("the orchestrator's %s lacks %q:\n%s", where, w, text)
			}
		}
		if strings.Contains(text, "or for a cost of delay input other than a backlog story's first") {
			t.Errorf("the orchestrator's %s escalates a cost of delay question on a story under way", where)
		}
	}
}

// I-0469: a removal's callers name what it removes without having changed
// with it, so co-change misses them. The baseline planner, in its start
// prompt for a story and in its body, runs flai touches suggest --refs on
// each name a story removes or renames, keeps every file it lists or says
// why not, and sizes the forecast from those touches.
func TestTheBaselinePlannerListsTheCallersOfWhatAStoryRemoves(t *testing.T) {
	planner := baselineRole("design", "planner")
	start, err := planner.RenderStart("design", StartFields{Name: "planner-S-0940", Root: "/home/op/project", Role: "plan", RoleName: "planner", Item: "S-0940", Kind: "story"})
	if err != nil {
		t.Fatal(err)
	}
	if w := "run flai touches suggest S-0940 --refs <name> on each name"; !strings.Contains(start, w) {
		t.Errorf("the planner's start lacks %q:\n%s", w, start)
	}
	if w := "run `flai touches suggest` with `--refs <name>` on each name"; !strings.Contains(Prompt(planner.Body), w) {
		t.Errorf("the planner's body lacks %q", w)
	}
	for where, text := range map[string]string{"start": start, "body": Prompt(planner.Body)} {
		for _, w := range []string{
			"removes or renames a key, field, flag, command, type, or function",
			"keep every file it lists among the touches of the story and of its tasks, or say under",
			"why one is left out",
			"size the forecast from those touches, not from the idea that removing is quicker than writing",
		} {
			if !strings.Contains(strings.ToLower(text), strings.ToLower(w)) {
				t.Errorf("the planner's %s lacks %q:\n%s", where, w, text)
			}
		}
	}
}

// ADR-0250 §2: a start that does not parse, or names a field outside the
// table, in any branch, is refused, naming what failed and where.
func TestValidateStartRefusesWhatDoesNotRender(t *testing.T) {
	for _, c := range []struct{ tmpl, want string }{
		{"Plan {{.Item}.", "does not parse"},
		{"Plan {{upper .Item}}.", "does not parse"},
		{"Plan {{.Story}}.", "does not render over a run's fields"},
		{"{{if .Item}}{{.Story}}{{end}}", "can't evaluate field Story"},
		{"{{range .Inputs}}{{.Key}}{{end}}", "can't evaluate field Key"},
		{"{{range .Reasons}}{{.Reason}}{{end}}", "can't evaluate field Reason"},
	} {
		if err := ValidateStart(c.tmpl); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("ValidateStart(%q) = %v, want %q", c.tmpl, err, c.want)
		}
	}
	r := Role{Name: "reviewer", Path: "design/workflows/roles/reviewer.md", Start: "{{.Story}}"}
	if _, err := r.RenderStart("design", StartFields{}); err == nil || !strings.Contains(err.Error(), "the start field of design/workflows/roles/reviewer.md") {
		t.Errorf("RenderStart = %v, want the file named", err)
	}
	r = Role{Name: "reviewer", Path: "design/workflows/roles/reviewer.md", Start: "Hi.", StartAdditions: "{{.Story}}"}
	if _, err := r.RenderStart("design", StartFields{}); err == nil || !strings.Contains(err.Error(), "the ### Start prompt section of design/workflows/roles/reviewer.md") {
		t.Errorf("RenderStart = %v, want the section named", err)
	}
}

// ADR-0250 §1: the Start prompt section runs to the next heading of level
// three or above, skipping fenced code; text with none is left as it is.
func TestCutStartFindsTheSection(t *testing.T) {
	text := Marker + "\n\n## Project additions\n\n### Start prompt\n\nOne.\n```\n# not a heading\n```\n#### Deeper\n\nTwo.\n\n## After\n\nKept.\n\n### Start prompt\nThree.\n"
	rest, section, line := cutStart(text)
	if want := Marker + "\n\n## Project additions\n\n## After\n\nKept.\n"; rest != want {
		t.Errorf("rest = %q, want %q", rest, want)
	}
	if want := "One.\n```\n# not a heading\n```\n#### Deeper\n\nTwo.\n\nThree."; section != want || line != 4 {
		t.Errorf("section %q at %d, want %q at 4", section, line, want)
	}
	for _, none := range []string{"", Marker + "\n\n## Project additions\n\n### Start prompts\n", "\n\n- ### Start prompt\n"} {
		if rest, section, line := cutStart(none); rest != none || section != "" || line != -1 {
			t.Errorf("cutStart(%q) = %q, %q, %d", none, rest, section, line)
		}
	}
	if !slices.Contains(StartFieldNames(), ".AskedOn") {
		t.Errorf("StartFieldNames = %v", StartFieldNames())
	}
}
