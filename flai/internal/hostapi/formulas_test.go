package hostapi

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/gittest"
)

func init() {
	coverWrites(writeCover{
		table: formulaSpecs,
		good: map[string]goodCall{
			// S-0984: a formula's instance, with its inputs in order, its epic, and ready, committed for the dashboard
			"formula.run": {`{"name":"release-check","inputs":[{"name":"version","value":"--json 1.4.0"},{"name":"area","value":"the\ndocs"}],"epic":"E-0007","ready":true,` + rid + `}`,
				"formula run release-check --input=version=--json 1.4.0 --input=area=the\ndocs --epic=E-0007 --ready --autocommit --trailer=" + Trailer + " --json", ""},
		},
		refused: map[string][]string{
			// S-0984: a formula's name, each input's name one word and its value with no NUL, an epic's ID
			"formula.run": {
				`{` + rid + `}`, `{"name":"--help",` + rid + `}`, `{"name":"Release Check",` + rid + `}`, `{"name":"release-check --ready",` + rid + `}`,
				`{"name":["release-check"],` + rid + `}`, `{"name":"release-check","inputs":[{"name":"--epic","value":"E-1"}],` + rid + `}`,
				`{"name":"release-check","inputs":[{"name":"version=1","value":"2"}],` + rid + `}`, `{"name":"release-check","inputs":[{"name":"","value":"2"}],` + rid + `}`,
				`{"name":"release-check","inputs":[{"name":"version","value":"1\u0000"}],` + rid + `}`, `{"name":"release-check","inputs":{"version":"1"},` + rid + `}`,
				`{"name":"release-check","epic":"S-0001",` + rid + `}`, `{"name":"release-check","epic":"--json",` + rid + `}`, `{"name":"release-check","ready":"yes",` + rid + `}`,
				`{"name":"release-check"}`,
			},
		},
	})
}

// releaseFormula is a formula with a required input and one with a default,
// a script step, and a flai step after it.
const releaseFormula = `---
title: "Release check for {{version}}"
updated: 2026-12-17
status: active
name: release-check
description: "Check that main is ready to publish as {{version}}."
nature: remediation
inputs:
  - name: version
    description: The version to check, such as 1.4.0.
  - name: area
    description: What the check looks at.
    default: the changes since the last release
steps:
  - id: test
    title: The tests pass
    run: {script: scripts/test.sh --short}
  - id: evaluate
    title: The release evaluation agrees on {{version}} in {{area}}
    run: {flai: release --evaluate}
    after: [test]
---

# Release check

Run before a release is published.

<!-- system-flow:end-of-baseline -->

## Project additions
`

// formulaFixture is a project in git with the release-check formula, one
// whose role step names a role no file defines, and a formula file that does
// not load.
func formulaFixture(t *testing.T) channel.Project {
	t.Helper()
	gittest.Identity(t, "Olive Owner", "olive@example.com")
	t.Setenv("FLAI_CONFIG", filepath.Join(t.TempDir(), "config.json"))
	root := t.TempDir()
	unrun := strings.Replace(strings.Replace(releaseFormula, "name: release-check", "name: unrunnable", 1), "run: {flai: release --evaluate}", "run: {role: nobody, prompt: Evaluate.}", 1)
	for _, file := range [][2]string{
		{"system-flow.yaml", "version: 1\nname: Harbour\nkey: harbour\nowner: olive\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"},
		{".gitignore", ".flai-cache/\n"},
		{"scripts/test.sh", "#!/bin/sh\n"},
		{"design/workflows/formulas/release-check.md", releaseFormula},
		{"design/workflows/formulas/unrunnable.md", unrun},
		{"design/workflows/formulas/broken.md", "no front matter\n"},
		{"wip/kanban/epics/.gitkeep", ""},
		{"wip/kanban/stories/.gitkeep", ""},
		{"wip/kanban/tasks/.gitkeep", ""},
		{"wip/agents/.gitkeep", ""},
		{"wip/archive/.gitkeep", ""},
		{"docs/users/.gitkeep", ""},
	} {
		full := filepath.Join(root, filepath.FromSlash(file[0]))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(file[1]), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return channel.Project{Key: "harbour", Name: "Harbour", Root: root}
}

// S-0984, I-0494: formula.list answers each formula with its inputs, each
// required or with its default, its steps with what each runs, and what flai
// check finds in its file, so that the dashboard can say why one cannot run;
// a formula file that does not load is answered apart, with why.
func TestFormulaListAnswersEachFormulaWithItsInputsStepsAndFindings(t *testing.T) {
	p := formulaFixture(t)
	var got FormulaList
	if e := call(t, p, "formula.list", `{}`, &got); e != nil {
		t.Fatalf("formula.list: %+v", e)
	}
	if len(got.Formulas) != 2 || got.Formulas[0].Name != "release-check" || got.Formulas[1].Name != "unrunnable" {
		t.Fatalf("formula.list answered %+v", got.Formulas)
	}
	f := got.Formulas[0]
	if f.Title != "Release check for {{version}}" || f.Nature != "remediation" || f.Path != "design/workflows/formulas/release-check.md" || !strings.Contains(f.Description, "publish as {{version}}") {
		t.Errorf("release-check is %+v", f)
	}
	if len(f.Inputs) != 2 || f.Inputs[0].Name != "version" || !f.Inputs[0].Required || f.Inputs[0].Default != nil || f.Inputs[0].Description == "" ||
		f.Inputs[1].Name != "area" || f.Inputs[1].Required || f.Inputs[1].Default == nil || *f.Inputs[1].Default != "the changes since the last release" {
		t.Errorf("release-check's inputs: %+v", f.Inputs)
	}
	if len(f.Steps) != 2 || f.Steps[0] != (ListedStep{ID: "test", Title: "The tests pass", Kind: "script"}) || f.Steps[1].ID != "evaluate" || f.Steps[1].Kind != "flai" {
		t.Errorf("release-check's steps: %+v", f.Steps)
	}
	if len(f.Findings) != 0 {
		t.Errorf("release-check has no finding, got %+v", f.Findings)
	}
	if u := got.Formulas[1]; len(u.Findings) != 1 || u.Findings[0].Code != "formulas.file" || !strings.Contains(u.Findings[0].Message, "nobody") || u.Steps[1].Kind != "role" {
		t.Errorf("unrunnable's role step names no role a file defines, as flai check finds: %+v", u)
	}
	if len(got.Unloaded) != 1 || got.Unloaded[0].Path != "design/workflows/formulas/broken.md" {
		t.Errorf("the file that does not load: %+v", got.Unloaded)
	}
	var none FormulaList
	if e := call(t, withDocs(t), "formula.list", `{}`, &none); e != nil || none.Formulas == nil || len(none.Formulas) != 0 || none.Unloaded == nil {
		t.Errorf("a project with no formulas folder answers empty lists: %+v %+v", none, e)
	}
	if e := call(t, p, "formula.list", `[]`, &none); e == nil || e.Code != channel.CodeInvalidParams {
		t.Errorf("formula.list takes no params but an object: %+v", e)
	}
}

// S-0984, I-0494, end to end with a real flai built from this tree:
// formula.run makes the formula's instance from the inputs given, its story
// and one task per step, committed with the dashboard's trailer; a run with
// a required input missing, or of a formula flai check finds a problem in,
// is refused and writes nothing; and ready moves the story to ready.
func TestFormulaRunMakesTheInstanceAndCommitsIt(t *testing.T) {
	if testing.Short() {
		t.Skip("builds flai and runs it on a project in git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	exe := filepath.Join(t.TempDir(), "flai")
	if out, err := exec.Command("go", "build", "-o", exe, "github.com/bytepunx/system-flow/flai").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	p := formulaFixture(t)
	gitIn(t, p.Root, "init", "-q", "-b", "main")
	gitIn(t, p.Root, "add", "-A")
	gitIn(t, p.Root, "commit", "-q", "-m", "formulas")
	run := writeMethods(func(ctx context.Context, r Run) (Ran, error) { return runFlai(ctx, exe, r) }, time.Now, Host{})["formula.run"]
	type made struct {
		Story  string `json:"story"`
		Status string `json:"status"`
		Tasks  []struct {
			ID   string `json:"id"`
			Step string `json:"step"`
		} `json:"tasks"`
		Commit string `json:"commit"`
	}
	runIt := func(params string) (made, *channel.Error) {
		t.Helper()
		res, e := run(context.Background(), p, json.RawMessage(params))
		if e != nil {
			return made{}, e
		}
		var m made
		if err := json.Unmarshal(res.(Written).Data, &m); err != nil {
			t.Fatalf("formula.run answered %s: %v", res.(Written).Data, err)
		}
		return m, nil
	}
	clean := func(when string) {
		t.Helper()
		if st := gitIn(t, p.Root, "status", "--porcelain"); st != "" {
			t.Errorf("%s, the checkout is not clean:\n%s", when, st)
		}
	}

	m, e := runIt(`{"name":"release-check","inputs":[{"name":"version","value":"1.4.0"}],"request_id":"req-00000001"}`)
	if e != nil {
		t.Fatalf("formula.run: %+v", e)
	}
	if m.Story != "S-0001" || m.Status != "backlog" || len(m.Tasks) != 2 || m.Tasks[0].Step != "test" || m.Tasks[1].Step != "evaluate" || m.Commit == "" {
		t.Fatalf("formula.run answered %+v", m)
	}
	if msg := gitIn(t, p.Root, "log", "-1", "--format=%B"); !strings.Contains(msg, "create story: Release check for 1.4.0, from formula release-check") || !strings.Contains(msg, Trailer) {
		t.Errorf("commit message %q", msg)
	}
	files := gitIn(t, p.Root, "show", "--name-only", "--format=", "HEAD")
	for _, id := range []string{m.Story, m.Tasks[0].ID, m.Tasks[1].ID} {
		if !strings.Contains(files, "/"+id+"-") {
			t.Errorf("the commit does not hold %s:\n%s", id, files)
		}
	}
	clean("after a run")

	head := gitIn(t, p.Root, "rev-parse", "HEAD")
	for _, c := range [][2]string{
		{`{"name":"release-check","inputs":[{"name":"area","value":"docs"}],"request_id":"req-00000002"}`, "needs input version, which has no default"},
		{`{"name":"unrunnable","inputs":[{"name":"version","value":"1.4.0"}],"request_id":"req-00000003"}`, "formula unrunnable has 1 problem, so nothing was made"},
	} {
		if _, e := runIt(c[0]); e == nil || e.Code != Rule || !strings.Contains(e.Message, c[1]) {
			t.Errorf("%s: %+v, want a refusal saying %q", c[0], e, c[1])
		}
		if now := gitIn(t, p.Root, "rev-parse", "HEAD"); now != head {
			t.Errorf("%s committed", c[0])
		}
		clean("after a refused run")
	}

	m, e = runIt(`{"name":"release-check","inputs":[{"name":"version","value":"2.0.0"}],"ready":true,"request_id":"req-00000004"}`)
	if e != nil {
		t.Fatalf("formula.run with ready: %+v", e)
	}
	if m.Story != "S-0002" || m.Status != "ready" || m.Commit == "" {
		t.Errorf("formula.run with ready answered %+v", m)
	}
	story := gitIn(t, p.Root, "show", "HEAD:wip/kanban/stories/"+filepath.Base(storyFile(t, p.Root, m.Story)))
	if !strings.Contains(story, "\nstatus: ready\n") {
		t.Errorf("the story committed is not ready:\n%s", story)
	}
	clean("after a run to ready")
}

// storyFile is the file of the story id under root's kanban.
func storyFile(t *testing.T, root, id string) string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(root, "wip", "kanban", "stories", id+"-*.md"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("the story %s's file: %v %v", id, matches, err)
	}
	return matches[0]
}
