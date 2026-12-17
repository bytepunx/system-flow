package roles

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// templateRoles is the template's role files' folder, relative to this
// package.
const templateRoles = "../../../template/root/design/workflows/roles"

// S-0416, S-0419, ADR-0373: flai carries the five baseline role files, each parsing
// with no problem at its path under the design folder, byte copies of the
// template's, front matter and body, since the body is the role's prompt;
// BaselineFor finds each by its verb.
func TestBaselineIsTheTemplatesRoles(t *testing.T) {
	got := Baseline("plans")
	if len(got) != len(baselineNames) {
		t.Fatalf("%d baseline roles, want %d", len(got), len(baselineNames))
	}
	for i, name := range baselineNames {
		r := got[i]
		if r.Name != name || r.Path != "plans/workflows/roles/"+name+".md" {
			t.Errorf("role %d: name %q at %q", i, r.Name, r.Path)
		}
		if problems := Validate([]Role{r}, "plans", Vocabulary{}); len(problems) != 0 {
			t.Errorf("%s: %v", name, problems)
		}
		embedded, err := baselineFS.ReadFile("baseline/" + name + ".md")
		if err != nil {
			t.Fatal(err)
		}
		shipped, err := os.ReadFile(filepath.Join(templateRoles, name+".md"))
		if err != nil {
			t.Fatal(err)
		}
		if string(embedded) != string(shipped) {
			t.Errorf("%s: the embedded file is not the template's, front matter and body; run: cp template/root/design/workflows/roles/%s.md flai/internal/roles/baseline/%s.md", name, name, name)
		}
		found, ok := BaselineFor("plans", r.Role)
		if !ok || found.Name != name {
			t.Errorf("BaselineFor(%q): %q, %v", r.Role, found.Name, ok)
		}
	}
	if _, ok := BaselineFor("plans", "review"); ok {
		t.Error("BaselineFor found a role flai does not carry")
	}
}

// S-0419: a project with no role files' folder runs the planner, the
// orchestrator, and the analyzer from the baseline flai carries; a project
// with its own planner.md runs that file, its additions below the marker
// with it; a role flai carries no baseline for and the project lacks is an
// error naming the file.
func TestBuiltinIsTheProjectsFileElseTheBaseline(t *testing.T) {
	bare := t.TempDir()
	for _, name := range []string{"planner", "orchestrator", "analyzer"} {
		r, fromBaseline, err := Builtin(bare, "plans", name)
		if err != nil || !fromBaseline || r.Name != name || r.Path != "plans/workflows/roles/"+name+".md" || r.Body == "" {
			t.Errorf("%s with no roles folder: %q at %q, from baseline %v, %v", name, r.Name, r.Path, fromBaseline, err)
		}
	}

	own := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join(templateRoles, "planner.md"))
	if err != nil {
		t.Fatal(err)
	}
	const addition = "- Plan nothing on Fridays.\n"
	dir := filepath.Join(own, "plans", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "planner.md"), append(shipped, addition...), 0o644); err != nil {
		t.Fatal(err)
	}
	r, fromBaseline, err := Builtin(own, "plans", "planner")
	if err != nil || fromBaseline || r.Name != "planner" {
		t.Fatalf("the project's planner.md: %q, from baseline %v, %v", r.Name, fromBaseline, err)
	}
	if !strings.HasPrefix(r.Additions, Marker) || !strings.HasSuffix(r.Additions, addition) || !strings.HasSuffix(r.Body, addition) {
		t.Errorf("the project's addition is not in its planner: additions %q", r.Additions)
	}
	if r, fromBaseline, err := Builtin(own, "plans", "orchestrator"); err != nil || !fromBaseline || r.Name != "orchestrator" {
		t.Errorf("the orchestrator the project lacks: %q, from baseline %v, %v", r.Name, fromBaseline, err)
	}

	if _, _, err := Builtin(bare, "plans", "reviewer"); err == nil || !strings.Contains(err.Error(), "plans/workflows/roles/reviewer.md") {
		t.Errorf("a role with neither file nor baseline: %v", err)
	}
}

// ADR-0373 § 1: the assistant is a built-in role flai carries a baseline
// for, verb assist, behind its own host action assistant, started only when
// asked, on no item, with no start prompt; a project's text below the
// marker of its own assistant.md is added to the definition's prompt, and
// its launcher serves asked alone.
func TestAssistantIsABuiltinRole(t *testing.T) {
	bare := t.TempDir()
	r, fromBaseline, err := Builtin(bare, "plans", "assistant")
	if err != nil || !fromBaseline {
		t.Fatalf("the assistant with no roles folder: from baseline %v, %v", fromBaseline, err)
	}
	if r.Role != "assist" || r.Action != "assistant" || r.Start != "" || len(r.Item) != 0 || r.WorksStory || r.Charge != "none" || len(r.Files) != 0 {
		t.Errorf("the assistant's front matter: %+v", r)
	}
	// S-0970: a permissions entry for each of its permissions, in their order
	var perms []string
	for _, p := range r.Permissions {
		perms = append(perms, p.Setting)
	}
	want := make([]string, len(manifest.AssistantPermissions))
	for i, p := range manifest.AssistantPermissions {
		want[i] = manifest.AssistantPermissionKey(p)
	}
	if !slices.Equal(perms, want) {
		t.Errorf("the assistant's permissions entries: %v, want %v", perms, want)
	}
	if len(r.Trigger) != 1 || r.Trigger[0].Kind != TriggerAsked {
		t.Errorf("the assistant's triggers: %+v, want asked alone", r.Trigger)
	}
	if BuiltinActions["assistant"] != "assistant" || slices.Contains(ReservedActions, "assistant") {
		t.Errorf("the assistant's host action: BuiltinActions %v, ReservedActions %v", BuiltinActions, ReservedActions)
	}
	if found, ok := BaselineFor("plans", "assist"); !ok || found.Name != "assistant" {
		t.Errorf("BaselineFor(assist): %q, %v", found.Name, ok)
	}
	// flai's reads, as the guard lists them, which every agent may call
	assisting := vocab
	assisting.Reads = []string{"board", "doc_get", "doc_search", "item_get", "order_by_policy", "prime", "promote_candidates", "thread_get", "who_touches"}
	assisting.Commands = append(slices.Clone(vocab.Commands), "block", "unblock", "touches", "thread resolve", "order", "plan", "checks run",
		"kluster up", "kluster down", "kluster env", "kluster exec", "kluster log", "kluster deploy", "kluster promote", "kluster teardown", "import", "release")
	assisting.Tools = append(slices.Clone(vocab.Tools), "thread_resolve", "issue_new", "issue_bump", "plan", "kluster_deploy", "kluster_checks", "kluster_teardown", "release_publish")
	if problems := Validate([]Role{r}, "plans", assisting); len(problems) != 0 {
		t.Errorf("the baseline assistant against flai's names: %v", problems)
	}
	g, err := Generate(r)
	if err != nil {
		t.Fatal(err)
	}
	if g.Name != "assistant" || g.Model != Inherit || !strings.HasPrefix(g.Prompt, "# Assistant") || strings.Contains(g.Prompt, Marker) {
		t.Errorf("the baseline's definition: %+v", g)
	}

	own := t.TempDir()
	shipped, err := os.ReadFile(filepath.Join(templateRoles, "assistant.md"))
	if err != nil {
		t.Fatal(err)
	}
	const addition = "- Answer in French.\n"
	dir := filepath.Join(own, "plans", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assistant.md"), append(shipped, addition...), 0o644); err != nil {
		t.Fatal(err)
	}
	r, fromBaseline, err = Builtin(own, "plans", "assistant")
	if err != nil || fromBaseline {
		t.Fatalf("the project's assistant.md: from baseline %v, %v", fromBaseline, err)
	}
	g, err = Generate(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(g.Prompt, "## Project additions\n"+strings.TrimSpace(addition)) || !strings.HasPrefix(g.Prompt, "# Assistant") {
		t.Errorf("the project's text is not in the assistant's prompt:\n%s", g.Prompt)
	}

	evented := strings.Replace(string(shipped), "trigger:\n  - asked\n", "trigger:\n  - asked\n  - {event: accepted}\n", 1)
	rs, problems := load(t, map[string]string{"assistant.md": evented})
	if len(problems) != 0 {
		t.Fatalf("load problems: %v", problems)
	}
	got := Validate(rs, "design", assisting)
	if len(got) != 1 || !strings.Contains(got[0].Message, "the assistant's launcher in flai serve does not serve {event: accepted}") || !strings.Contains(got[0].Message, "it serves asked alone") {
		t.Errorf("an assistant started on an event: %v", got)
	}
}

// S-0976: the assistant's role file grants git add, commit, and tag outside
// the project under commit_repos, with git fetch, ls-remote, switch,
// checkout, merge, and pull (S-0981), and npm, pnpm, and yarn publish there under
// publish_packages, and this project's own copy is the template's, as flai's
// is (TestBaselineIsTheTemplatesRoles), but for its additions below the
// marker.
func TestTheAssistantsCopiesGrantCommitsAndPackagesOutsideTheProject(t *testing.T) {
	r, ok := BaselineFor("design", "assist")
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	for perm, want := range map[string][]string{
		CommitRepos: {
			"git add when outside-project", "git commit when outside-project", "git tag when outside-project",
			"git fetch when outside-project", "git ls-remote when outside-project", "git switch when outside-project",
			"git checkout when outside-project", "git merge when outside-project", "git pull when outside-project",
		},
		PublishPackages: {"npm publish when outside-project", "pnpm publish when outside-project", "yarn publish when outside-project"},
	} {
		var got []string
		for _, p := range r.Permissions {
			if p.Setting == manifest.AssistantPermissionKey(perm) {
				for _, c := range p.Commands {
					got = append(got, c.Call+" when "+c.WhenText())
				}
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("the assistant's commands under %s: %q, want %q", perm, got, want)
		}
	}
	copies := assistantCopies(t)
	if copies[0] != copies[1] || copies[0] != copies[2] {
		t.Error("the three copies of assistant.md differ above the marker; run: cp template/root/design/workflows/roles/assistant.md design/workflows/roles/assistant.md && cp template/root/design/workflows/roles/assistant.md flai/internal/roles/baseline/assistant.md")
	}
}

// assistantCopies are the three copies of the assistant's role file above the
// marker: the template's, this project's own, and the one flai carries.
func assistantCopies(t *testing.T) []string {
	t.Helper()
	var copies []string
	for _, dir := range []string{templateRoles, "../../../design/workflows/roles", "baseline"} {
		raw, err := os.ReadFile(filepath.Join(dir, "assistant.md"))
		if err != nil {
			t.Fatal(err)
		}
		baseline, _, _ := strings.Cut(string(raw), Marker)
		copies = append(copies, baseline)
	}
	return copies
}

// S-0978: each copy of the assistant's role file has it file a gap that sends
// the operator to a shell in the system-flow project, with the commands its
// file grants, and says what it does when none is served.
func TestTheAssistantsCopiesFileAGapInSystemFlow(t *testing.T) {
	for i, text := range assistantCopies(t) {
		for _, want := range []string{"`flai issue list --upstream`", "`flai issue bump <id> --upstream ", "`flai issue new \"<the gap, in one line>\" --upstream ", "no system-flow project is served on this host", "File it in no other project instead"} {
			if !strings.Contains(text, want) {
				t.Errorf("copy %d of assistant.md does not say %s", i+1, want)
			}
		}
	}
	r, ok := BaselineFor("design", "assist")
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	for _, call := range []string{"flai issue new", "flai issue bump"} {
		if !slices.ContainsFunc(r.Commands, func(c Call) bool { return c.Call == call && c.WhenText() == "" }) {
			t.Errorf("the assistant's file does not grant %s without a condition", call)
		}
	}
}
