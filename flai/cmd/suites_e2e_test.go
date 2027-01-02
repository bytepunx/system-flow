package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/mergequeue"
	"github.com/bytepunx/system-flow/flai/internal/verify"
	"github.com/bytepunx/system-flow/flai/internal/workflow"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// suitesE2EBoard is the template's workflow file with the move to review
// needing only static and behavior, and a state integration between review
// and done that runs the integration and smoke suites and the cluster's
// steps, from which the acceptance leaves needing the fast suites, and
// verify_at.publish naming the slow suites (S-0815, ADR-0312).
const suitesE2EBoard = "testdata/e2e-suites-board.md"

// suitesE2EStub is the script each of the project's tiers runs in place of
// the template's: it appends its first argument, the tier's suite, to the
// file ran beside it, and fails when the file fail-<suite> is there.
const suitesE2EStub = `#!/bin/sh
dir=$(dirname "$0")
echo "$1" >> "$dir/ran"
if [ -e "$dir/fail-$1" ]; then
  echo "suite $1 failed: $dir/fail-$1 is there"
  exit 1
fi
echo "suite $1 passed"
`

// suitesE2ECases is the file only the integration and smoke tiers select, as
// main holds it before the story: ten lines, so that the story's change to
// its first and main's change to its last merge without a conflict.
const suitesE2ECases = "case 1\ncase 2\ncase 3\ncase 4\ncase 5\ncase 6\ncase 7\ncase 8\ncase 9\ncase 10\n"

// suitesE2ERan is the suites the stub tiers in dir ran since the last call,
// in the order they ran, and empties the record.
func suitesE2ERan(t *testing.T, dir string) []string {
	t.Helper()
	file := filepath.Join(dir, "ran")
	b, err := os.ReadFile(file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatalf("read the suites the stub tiers ran: %v", err)
	}
	if err := os.Remove(file); err != nil {
		t.Fatalf("empty the suites the stub tiers ran: %v", err)
	}
	return strings.Fields(string(b))
}

// suitesE2EReplace is s with old replaced by new once, failing the test
// when s does not hold old exactly once, so that a template change the test
// no longer matches is seen rather than edited past.
func suitesE2EReplace(t *testing.T, what, s, old, new string) string {
	t.Helper()
	if n := strings.Count(s, old); n != 1 {
		t.Fatalf("%s holds %q %d times, want once", what, old, n)
	}
	return strings.Replace(s, old, new, 1)
}

// suitesE2EStepNames are the names of the tier steps of rep, in its order.
func suitesE2EStepNames(rep verify.Report) []string {
	var names []string
	for _, s := range rep.Steps {
		if s.Tier {
			names = append(names, s.Name)
		}
	}
	return names
}

// S-0815 criteria 1 and 2, all but the serve job: in a project rendered from
// the template whose workflow file has the move to review need static and
// behavior, an integration state between review and done that runs the
// integration and smoke suites and the cluster's steps, and the publish run
// the slow suites, a story's close-out runs only the fast suites, its
// acceptance from integration is not held by a change to main that only the
// slow suites select, and flai release --pending runs the slow suites at
// main's head before it tags, tagging nothing when one fails. It needs real
// git and the template, so it skips under -short and runs in the integration
// tier.
func TestSuitesE2EReviewNeedsTheFastSuitesAndTheSlowOnesRunInIntegrationAndAtThePublish(t *testing.T) {
	if testing.Short() {
		t.Skip("integration: renders the template into a project with real git")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not installed")
	}
	tpl := filepath.Join("..", "..", "template")
	if _, err := os.Stat(filepath.Join(tpl, "template.yaml")); err != nil {
		t.Skip("template not present")
	}
	tpl, _ = filepath.Abs(tpl)
	board, err := os.ReadFile(suitesE2EBoard)
	if err != nil {
		t.Fatal(err)
	}
	useConfig(t, filepath.Join(t.TempDir(), "cfg.json"))
	asOperator(t)
	t.Setenv("FLAI_AGENT", "olive")
	p := &e2eProject{root: filepath.Join(t.TempDir(), "suites"), now: time.Date(2026, 11, 28, 8, 0, 0, 0, time.UTC)}
	stubs := t.TempDir()
	stub := filepath.Join(stubs, "stub.sh")
	if err := os.WriteFile(stub, []byte(suitesE2EStub), 0o755); err != nil {
		t.Fatal(err)
	}
	remote := filepath.Join(t.TempDir(), "origin.git")
	cases := filepath.Join("tests", "integration", "cases.txt")
	wt := filepath.Join(p.root, ".flai-cache", "worktrees", "S-0001")

	ok := t.Run("1 the template renders and its workflow file takes integration between review and done", func(t *testing.T) {
		if _, errOut, code := runCLI(t, "new", p.root, "--template", tpl, "--defaults", "--no-git", "--var", "description=Suites end to end", "--var", "owner=olive"); code != 0 {
			t.Fatalf("render the template: %s", errOut)
		}
		file := filepath.Join(p.root, "design", "workflows", "board.md")
		rendered, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("the template renders no workflow file: %v", err)
		}
		// the fixture is the template's board without its validating lane,
		// the baseline, with integration added: the same states otherwise,
		// in the same order, with the same kinds (S-1013)
		base, prob := workflow.Parse("design/workflows/board.md", string(rendered))
		if prob != nil {
			t.Fatalf("the template's workflow file: %s", prob)
		}
		added, prob := workflow.Parse("design/workflows/board.md", string(board))
		if prob != nil {
			t.Fatalf("the fixture: %s", prob)
		}
		var rest, want []string
		for _, s := range added.States {
			if s.Name != "integration" {
				rest = append(rest, s.Name+"/"+s.Kind)
			}
		}
		for _, s := range base.States {
			if s.Name != e2eTemplateLane {
				want = append(want, s.Name+"/"+s.Kind)
			}
		}
		if !slices.Equal(rest, want) {
			t.Errorf("the fixture's states but integration are %v; the template's but its lane are %v", rest, want)
		}
		if err := os.WriteFile(file, board, 0o644); err != nil {
			t.Fatal(err)
		}
		e2eDropTheTemplatesLaneLimit(t, p.root)

		// the project's tiers are the template's, each running the stub with
		// its suite, and the behaviour tier leaves tests/ to the slow suites,
		// so that a change there is one only integration and smoke select
		mpath := filepath.Join(p.root, "system-flow.yaml")
		m, err := os.ReadFile(mpath)
		if err != nil {
			t.Fatal(err)
		}
		ms := string(m)
		for script, suite := range map[string]string{"lint-md": "static", "test": "behavior", "integration": "integration", "smoke": "smoke"} {
			ms = suitesE2EReplace(t, "the template's manifest", ms, "command: [scripts/"+script+".sh]", fmt.Sprintf("command: [sh, %q, %s]", stub, suite))
		}
		ms = suitesE2EReplace(t, "the template's manifest", ms, `paths: ["**"]`, `paths: ["**", "!tests/**"]`)
		ms = suitesE2EReplace(t, "the template's manifest", ms, "projects: []\n", "projects:\n  - name: app\n    path: app\n    kind: go\n")
		if err := os.WriteFile(mpath, []byte(ms), 0o644); err != nil {
			t.Fatal(err)
		}
		for rel, content := range map[string]string{filepath.Join("app", "README.md"): "# App\n", cases: suitesE2ECases} {
			if err := os.MkdirAll(filepath.Join(p.root, filepath.Dir(rel)), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(p.root, rel), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}

		repo, err := workitem.Open(p.root)
		if err != nil {
			t.Fatalf("the project does not open on the file: %v", err)
		}
		wf := repo.Flow()
		if got := wf.Names(); !slices.Equal(got, []string{"backlog", "ready", "in-progress", "review", "integration", "done", "cancelled"}) {
			t.Errorf("the project runs the states %v", got)
		}
		st, ok := wf.State("integration")
		if !ok || st.Runs == nil || st.Runs.Suites == nil || !slices.Equal(st.Runs.Suites.Names, []string{"integration", "smoke"}) || !slices.Equal(st.Runs.Kluster, []string{"deploy", "checks"}) {
			t.Errorf("integration: %+v %v, want runs of the suites integration and smoke and the cluster's deploy and checks", st, ok)
		}
		if review, _ := wf.State("review"); review.Runs != nil {
			t.Errorf("review runs %+v, want nothing: the cluster's steps moved to integration", review.Runs)
		}
		if tr, ok := wf.Find(workitem.Story, "integration", "done"); !ok || !tr.HasEffect(workflow.EffectAccept) || tr.Verify == nil || !slices.Equal(tr.Verify.Suites.Names, []string{"static", "behavior"}) {
			t.Errorf("the acceptance from integration: %+v %v, want the accept effect needing static and behavior", tr, ok)
		}
		if _, ok := wf.Find(workitem.Story, "review", "done"); ok {
			t.Error("a story is accepted only from integration")
		}
		if pub := wf.SuitesAt(workflow.VerifyAtPublish); pub == nil || !slices.Equal(pub.Names, []string{"integration", "smoke"}) {
			t.Errorf("verify_at.publish is %+v, want integration and smoke", pub)
		}

		p.must(t, "config", "set", "author", "olive")
		gitIn(t, filepath.Dir(remote), "init", "-q", "--bare", "-b", "main", remote)
		gitIn(t, p.root, "init", "-q", "-b", "main")
		gitIn(t, p.root, "config", "user.email", "t@t")
		gitIn(t, p.root, "config", "user.name", "t")
		gitIn(t, p.root, "remote", "add", "origin", remote)
		gitIn(t, p.root, "add", "-A")
		gitIn(t, p.root, "commit", "-q", "-m", "chore: render the template with integration added")
		gitIn(t, p.root, "tag", "-a", "app/v1.0.0", "-m", "app 1.0.0")
		gitIn(t, p.root, "push", "-q", "origin", "main", "app/v1.0.0")
	})
	if !ok {
		return
	}

	ok = t.Run("2 flai check --strict passes on the project", func(t *testing.T) {
		if out, errOut, code := p.run(t, "check", "--strict"); code != 0 {
			t.Fatalf("flai check --strict on the project: exit %d\n%s%s", code, out, errOut)
		}
	})
	if !ok {
		return
	}

	ok = t.Run("3 a story's close-out runs the static and behavior tiers and no integration or smoke tier", func(t *testing.T) {
		p.must(t, "story", "new", "Suites", "--nature", "feature")
		p.writeCriterion(t, "S-0001")
		p.must(t, "move", "S-0001", "ready")
		p.must(t, "move", "S-0001", "in-progress")
		p.must(t, "stream", "open", "S-0001")
		p.must(t, "task", "new", "--story", "S-0001", "Step")
		for _, to := range []string{"ready", "in-progress", "done"} {
			p.must(t, "move", "T-0001", to)
		}
		// the close-out's narrative step reads these
		p.must(t, "stream", "state", "S-0001", "--current", "T-0001 is done.", "--next", "1. Move S-0001 to review.")
		gitIn(t, p.root, "add", "-A")
		gitIn(t, p.root, "commit", "-q", "-m", "chore: S-0001 in progress")

		// the story changes a file every tier selects, but for the slow ones'
		// only by their having no paths, and one only the slow tiers select
		if err := os.WriteFile(filepath.Join(wt, "app", "feature.md"), []byte("# Feature\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(wt, cases), []byte(strings.Replace(suitesE2ECases, "case 1\n", "case 1, by the story\n", 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		gitIn(t, wt, "add", "-A")
		gitIn(t, wt, "commit", "-q", "-m", "feat: [S-0001] the feature and its case")
		suitesE2ERan(t, stubs)

		out, errOut, code := p.run(t, "verify", "S-0001", "--json")
		if code != 0 {
			t.Fatalf("flai verify S-0001: exit %d\n%s%s", code, out, errOut)
		}
		var rep verify.Report
		if err := json.Unmarshal([]byte(out), &rep); err != nil {
			t.Fatalf("flai verify --json: %v\n%s", err, out)
		}
		if !slices.Equal(rep.Suites, []string{"static", "behavior"}) {
			t.Errorf("the close-out's suites are %v, want static and behavior, those the move to review needs", rep.Suites)
		}
		if got := suitesE2EStepNames(rep); !slices.Equal(got, []string{"markdown", "test"}) {
			t.Errorf("the close-out ran the tiers %v, want markdown and test alone", got)
		}
		if got := suitesE2ERan(t, stubs); !slices.Equal(got, []string{"static", "behavior"}) {
			t.Errorf("the close-out ran the suites %v, want static and behavior and no integration or smoke", got)
		}

		// the move to review needs the fast suites the close-out passed
		p.must(t, "move", "S-0001", "review")
		if got := p.status(t, "S-0001"); got != "review" {
			t.Errorf("S-0001 is %s, want review", got)
		}
	})
	if !ok {
		return
	}

	ok = t.Run("4 a story enters integration, the move runs no suite, and its flai verify --all passes there", func(t *testing.T) {
		suitesE2ERan(t, stubs)
		p.must(t, "move", "S-0001", "integration")
		if got := p.status(t, "S-0001"); got != "integration" {
			t.Errorf("S-0001 is %s, want integration", got)
		}
		if got := suitesE2ERan(t, stubs); got != nil {
			t.Errorf("the move ran the suites %v; only flai serve's state job runs integration's", got)
		}
		if st := gitIn(t, p.root, "status", "--porcelain"); st != "" {
			gitIn(t, p.root, "add", "-A")
			gitIn(t, p.root, "commit", "-q", "-m", "chore: S-0001 in integration")
		}
		// a record that passed every suite at the head, the slow ones too, as
		// the state job's suites pass them in integration, so that only the
		// acceptance's verify keeps their tiers out of its gate; its check
		// step takes a story in the state the file adds (I-0422)
		out, errOut, code := p.run(t, "verify", "S-0001", "--all", "--json")
		if code != 0 {
			t.Fatalf("flai verify S-0001 --all: exit %d\n%s%s", code, out, errOut)
		}
		var rep verify.Report
		if err := json.Unmarshal([]byte(out), &rep); err != nil {
			t.Fatalf("flai verify --all --json: %v\n%s", err, out)
		}
		for _, tier := range []string{"integration", "smoke"} {
			i := slices.IndexFunc(rep.Steps, func(s verify.Step) bool { return s.Tier && s.Name == tier })
			if i < 0 || (rep.Steps[i].State != verify.Passed && rep.Steps[i].State != verify.Reused) {
				t.Fatalf("flai verify --all must pass the tier %s: %+v", tier, rep.Steps)
			}
		}
		suitesE2ERan(t, stubs)
	})
	if !ok {
		return
	}

	ok = t.Run("5 flai check --strict passes with a story in integration", func(t *testing.T) {
		if out, errOut, code := p.run(t, "check", "--strict"); code != 0 {
			t.Errorf("flai check --strict with S-0001 in integration, a state the workflow file adds: exit %d\n%s%s", code, out, errOut)
		}
	})
	if !ok {
		return
	}

	ok = t.Run("6 a story in integration is accepted while main gains a commit only the integration and smoke tiers select", func(t *testing.T) {
		commitOnMain(t, p.root, cases, strings.Replace(suitesE2ECases, "case 10\n", "case 10, by main\n", 1), "test: a case only the slow suites select")
		tiers, err := verify.CheckoutTiers(p.root)
		if err != nil {
			t.Fatal(err)
		}
		var selected []string
		for _, s := range verify.SelectStory(os.DirFS(p.root), tiers, []string{filepath.ToSlash(cases)}) {
			selected = append(selected, s.Tier.Name)
		}
		if !slices.Equal(selected, []string{"integration", "smoke"}) {
			t.Fatalf("main's commit to %s is selected by the tiers %v, want integration and smoke alone", cases, selected)
		}

		out, errOut, _ := p.run(t, "accept", "S-0001", "--dry-run", "--json")
		var pre struct {
			Blockers                []string        `json:"blockers"`
			StaleTiers              []string        `json:"stale_tiers"`
			VerifyBehindMainBlocker json.RawMessage `json:"verify_behind_main_blocker"`
		}
		if err := json.Unmarshal([]byte(out), &pre); err != nil {
			t.Fatalf("flai accept --dry-run --json: %v\n%s%s", err, out, errOut)
		}
		if len(pre.Blockers) > 0 || len(pre.StaleTiers) > 0 || len(pre.VerifyBehindMainBlocker) > 0 {
			t.Errorf("the acceptance from integration must not be held for a path only the slow suites select: blockers %v, stale tiers %v, verify_behind_main %s", pre.Blockers, pre.StaleTiers, pre.VerifyBehindMainBlocker)
		}

		out, errOut, code := p.run(t, "accept", "S-0001", "--by", "olive", "--trailer", "Co-Authored-By: t <t@t>")
		if code != 0 {
			t.Fatalf("flai accept S-0001 from integration: exit %d\n%s%s", code, out, errOut)
		}
		if !strings.Contains(out, "accepted S-0001: done") {
			t.Errorf("the acceptance's summary:\n%s", out)
		}
		if got := p.status(t, "S-0001"); got != "done" {
			t.Errorf("S-0001 is %s after its acceptance, want done", got)
		}
		if got := gitIn(t, p.root, "show", "main:"+filepath.ToSlash(cases)); !strings.Contains(got, "case 1, by the story") || !strings.Contains(got, "case 10, by main") {
			t.Errorf("main must carry the story's change and its own: %q", got)
		}
		if got := suitesE2ERan(t, stubs); got != nil {
			t.Errorf("the acceptance ran the suites %v", got)
		}
		if st := gitIn(t, p.root, "status", "--porcelain"); st != "" {
			t.Errorf("the working tree is dirty after the acceptance:\n%s", st)
		}
	})
	if !ok {
		return
	}

	t.Run("7 flai release --pending runs the integration and smoke tiers at main's head before it tags, and tags nothing when one fails", func(t *testing.T) {
		head := gitIn(t, p.root, "rev-parse", "main")
		remoteHead := gitIn(t, remote, "rev-parse", "main")
		suitesE2ERan(t, stubs)

		fail := filepath.Join(stubs, "fail-integration")
		if err := os.WriteFile(fail, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		out, errOut, code := p.run(t, "release", "--pending", "--json")
		if code != exitReleaseSuiteFailed {
			t.Fatalf("a failing integration tier must refuse the publish with exit %d: exit %d\n%s%s", exitReleaseSuiteFailed, code, out, errOut)
		}
		if !strings.Contains(errOut, "tier integration of suite integration failed at "+short(head)) {
			t.Errorf("the refusal names the tier, its suite, and main's head: %s", errOut)
		}
		var res struct {
			PublishSuites struct {
				Suites []string `json:"suites"`
				Head   string   `json:"head"`
				Passed bool     `json:"passed"`
			} `json:"publish_suites"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil {
			t.Fatalf("flai release --pending --json: %v\n%s", err, out)
		}
		if ps := res.PublishSuites; !slices.Equal(ps.Suites, []string{"integration", "smoke"}) || ps.Head != head || ps.Passed {
			t.Errorf("publish_suites must give integration and smoke, failed, at main's head %s: %+v", head, ps)
		}
		if got := suitesE2ERan(t, stubs); !slices.Equal(got, []string{"integration"}) {
			t.Errorf("the failed publish ran the suites %v, want integration alone, which failed", got)
		}
		if now := gitIn(t, p.root, "rev-parse", "main"); now != head {
			t.Errorf("a refused publish commits nothing: main is at %s, was %s", now, head)
		}
		for where, dir := range map[string]string{"here": p.root, "on the remote": remote} {
			if tags := gitIn(t, dir, "tag", "--list", "app/*"); strings.Contains(tags, "app/v1.1.0") {
				t.Errorf("a refused publish tags nothing %s: %s", where, tags)
			}
		}
		if now := gitIn(t, remote, "rev-parse", "main"); now != remoteHead {
			t.Errorf("a refused publish pushes nothing: the remote's main is at %s, was %s", now, remoteHead)
		}
		if st := gitIn(t, p.root, "status", "--porcelain"); st != "" {
			t.Errorf("a refused publish writes no version file or changelog:\n%s", st)
		}

		if err := os.Remove(fail); err != nil {
			t.Fatal(err)
		}
		out, errOut, code = p.run(t, "release", "--pending")
		if code != 0 {
			t.Fatalf("flai release --pending with the slow suites passing: exit %d\n%s%s", code, out, errOut)
		}
		if !strings.Contains(out, "verify_at.publish: the suites integration, smoke passed at "+short(head)) {
			t.Errorf("the publish says the slow suites passed at main's head %s:\n%s", short(head), out)
		}
		if got := suitesE2ERan(t, stubs); !slices.Equal(got, []string{"integration", "smoke"}) {
			t.Errorf("the publish ran the suites %v, want integration then smoke and no fast suite", got)
		}
		if tags := gitIn(t, remote, "tag", "--list", "app/*"); !strings.Contains(tags, "app/v1.1.0") {
			t.Errorf("the publish tags app/v1.1.0 on the remote: %s", tags)
		}
	})
}

// repositoryTierCommands match, in this repository's manifest, the line of a
// tier's command, and those of the commands it runs in its place.
var (
	repositoryTierCommand  = regexp.MustCompile(`(?m)^    command: \[.*\]$`)
	repositoryTierOtherRun = regexp.MustCompile(`(?m)^    (all_command|fix_command): \[.*\]\n`)
)

// repositoryFixture is queueFixture, in a project whose merge queue can
// batch, with S-004's worktree holding a copy of this repository's manifest,
// each tier's command a stub that passes, and the project and the worktree a
// copy of its workflow file, each as change gives it. It answers the main
// checkout.
func repositoryFixture(t *testing.T, change func(manifest, board string) (string, string)) string {
	t.Helper()
	var copies [2]string
	for i, file := range []string{"system-flow.yaml", "design/workflows/board.md"} {
		b, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(file)))
		if err != nil {
			t.Skip("monorepo not present")
		}
		copies[i] = string(b)
	}
	m := repositoryTierCommand.ReplaceAllString(copies[0], `    command: ["true"]`)
	m, board := change(repositoryTierOtherRun.ReplaceAllString(m, ""), copies[1])
	root := queueFixture(t, true, func(root string) []string { return []string{root} })
	worktree := filepath.Join(root, ".flai-cache", "worktrees", "S-004")
	for file, text := range map[string]string{
		filepath.Join(worktree, "system-flow.yaml"):                m,
		filepath.Join(worktree, "design", "workflows", "board.md"): board,
		filepath.Join(root, "design", "workflows", "board.md"):     board,
	} {
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, dir := range []string{"flai", "flaiover"} {
		if err := os.MkdirAll(filepath.Join(worktree, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// repositoryTiers are the tier steps of rep, each as "<name> <state>" and
// then, for one its when chose, why it ran.
func repositoryTiers(rep verify.Report) []string {
	var out []string
	for _, s := range rep.Steps {
		if !s.Tier {
			continue
		}
		line := s.Name + " " + string(s.State)
		if s.RanFor != "" {
			line += ": " + s.RanFor
		}
		out = append(out, line)
	}
	return out
}

// repositoryCloseOutSuites are the suites this repository's workflow file
// gives the moves of a story into review and into the validating lane.
var repositoryCloseOutSuites = []string{"static", "behavior"}

// S-1078, S-1085: a close-out by this repository's manifest and workflow file,
// each tier a stub that passes, runs go-test for a story that changes flai/, a
// file that is no Go file included, and no integration tier, the scoped
// integration-changed among them, nor smoke for any story: integration and
// smoke run in the validating lane. It leaves nothing to a batch, which the
// lane never builds (ADR-0394 choice 5), and --all, as a close-out asked for in
// the lane runs, still runs both.
func TestRepositoryCloseOutRunsTheShortGoTestsAndNoIntegrationTier(t *testing.T) {
	t.Parallel()
	closeOut := func(t *testing.T, changed string, args ...string) verify.Report {
		t.Helper()
		root := repositoryFixture(t, func(m, board string) (string, string) { return m, board })
		out, errOut, code := runVerify(t, root, changedGit{changed: changed + "\n"}, append([]string{"verify", "S-004", "--json"}, args...)...)
		if code != 0 {
			t.Fatalf("flai verify %v: exit %d\n%s%s", args, code, out, errOut)
		}
		return decodeReport(t, out)
	}
	for changed, want := range map[string][]string{
		"flai/x.go":              {"gofmt passed", "vet passed", "golangci-lint passed", "source-size passed", "settings-index passed", "go-test passed"},
		"flai/cmd/x.go":          {"gofmt passed", "vet passed", "golangci-lint passed", "source-size passed", "settings-index passed", "operator-text passed", "go-test passed"},
		"flai/x.txt":             {"go-test passed"},
		"template/x.md":          {"markdown passed", "template passed"},
		"scripts/integration.sh": {"shellcheck passed"},
		"docs/x.md":              {"markdown passed"},
		// the shell list: the two guards that read it, and neither go-test nor
		// the whole flaiover tier (I-0555)
		"docs/operators/index.md": {"operator-text passed", "no-host-commands passed", "markdown passed"},
	} {
		t.Run(changed, func(t *testing.T) {
			t.Parallel()
			rep := closeOut(t, changed)
			if got := repositoryTiers(rep); !slices.Equal(got, want) || !slices.Equal(rep.Suites, repositoryCloseOutSuites) {
				t.Errorf("the close-out runs %q of the suites %q, want %q of %q", got, rep.Suites, want, repositoryCloseOutSuites)
			}
		})
	}
	t.Run("--all", func(t *testing.T) {
		t.Parallel()
		got := repositoryTiers(closeOut(t, "flai/x.go", "--all"))
		for _, want := range []string{"go-test skipped", "integration-changed skipped", "integration passed", "smoke passed"} {
			if !slices.Contains(got, want) {
				t.Errorf("--all runs %q, want %q among them", got, want)
			}
		}
	})
}

// repositoryFailure is a shell command that prints, as go test -json does, that
// the test failing failed, and exits 1.
func repositoryFailure(failing string) string {
	const pkg = `"Package":"example.com/flai/taskdone"`
	return "printf '%s\\n' '" + strings.Join([]string{
		`{"Action":"run",` + pkg + `,"Test":"` + failing + `"}`,
		`{"Action":"output",` + pkg + `,"Test":"` + failing + `","Output":"    x_test.go:12: the merge left no commit\n"}`,
		`{"Action":"fail",` + pkg + `,"Test":"` + failing + `"}`,
		`{"Action":"fail",` + pkg + `}`,
	}, "\n") + "'; exit 1"
}

// repositoryFailed checks that rep stopped at tier, whose findings name the
// test failing.
func repositoryFailed(t *testing.T, rep verify.Report, tier, failing string) {
	t.Helper()
	if got := repositoryTiers(rep); rep.Passed || rep.StoppedAt != tier || !slices.Contains(got, tier+" failed") {
		t.Errorf("flai verify stopped at %q, passed %v, with %q; want it stopped at %s", rep.StoppedAt, rep.Passed, got, tier)
	}
	for _, s := range rep.Steps {
		if s.Name == tier && !slices.ContainsFunc(s.Findings, func(f verify.Finding) bool { return strings.Contains(f.Name, failing) }) {
			t.Errorf("the findings of %s are %+v, want one naming %s", tier, s.Findings, failing)
		}
	}
}

// S-1085: a test that fails under -short in go-test stops the close-out
// there, which fails naming it.
func TestRepositoryCloseOutStopsAtAFailingShortGoTest(t *testing.T) {
	t.Parallel()
	root := repositoryFixture(t, func(m, board string) (string, string) {
		script, err := json.Marshal(repositoryFailure("TestShort"))
		if err != nil {
			t.Fatal(err)
		}
		return suitesE2EReplace(t, "the manifest", m, "  - name: go-test\n    command: [\"true\"]\n", "  - name: go-test\n    command: [sh, \"-c\", "+string(script)+"]\n"), board
	})
	out, errOut, code := runVerify(t, root, changedGit{changed: "flai/x.go\n"}, "verify", "S-004", "--json")
	if code == 0 {
		t.Fatalf("flai verify must fail with go-test failing:\n%s%s", out, errOut)
	}
	repositoryFailed(t, decodeReport(t, out), "go-test", "TestShort")
}

// I-0598, I-0555: a guard of a package the story did not change stops the
// close-out at its own small tier, which names it, before the longer Go tests,
// rather than the validating lane after the review: a file over the lines a
// source file may hold at source-size, and a command in the operator's text
// with no action and no row at operator-text.
func TestRepositoryCloseOutStopsAtAFailingGuard(t *testing.T) {
	t.Parallel()
	for tier, tc := range map[string]struct{ changed, guard string }{
		"source-size":   {"flai/x.go", "TestNoSourceFileIsOver2000Lines"},
		"operator-text": {"flai/cmd/x.go", "TestOperatorTextNamesNoCommandWithoutActionOrShellRow"},
	} {
		t.Run(tier, func(t *testing.T) {
			t.Parallel()
			root := repositoryFixture(t, func(m, board string) (string, string) {
				script, err := json.Marshal(repositoryFailure(tc.guard))
				if err != nil {
					t.Fatal(err)
				}
				return suitesE2EReplace(t, "the manifest", m, "  - name: "+tier+"\n    command: [\"true\"]\n", "  - name: "+tier+"\n    command: [sh, \"-c\", "+string(script)+"]\n"), board
			})
			out, errOut, code := runVerify(t, root, changedGit{changed: tc.changed + "\n"}, "verify", "S-004", "--json")
			if code == 0 {
				t.Fatalf("flai verify must fail with %s failing:\n%s%s", tier, out, errOut)
			}
			rep := decodeReport(t, out)
			repositoryFailed(t, rep, tier, tc.guard)
			if got := repositoryTiers(rep); !slices.Contains(got, "go-test not-reached") {
				t.Errorf("the close-out ran %q, want go-test not reached", got)
			}
		})
	}
}

// S-1085: the two kinds of test a story can break that its close-out does not
// run: one in a package that only imports a changed one, and one that needs
// real git, which skips under -short. Each passes the close-out by this
// repository's go-test command, and fails the integration suite as the lane's
// job runs it, which names the test. The state job quotes what that run
// printed in the thread that sends the story back
// (TestAStateJobWhoseSuiteFailsSendsTheStoryBack in flai/internal/serve).
func TestRepositoryTestsTheCloseOutLeavesOutFailTheLanesSuite(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		failing string
		// found is a shell test of a go test command's arguments, which holds
		// when that command runs the failing test
		found string
	}{
		"a package that only imports a changed one": {"TestCaller", `case " $0 $* " in *" ./caller "*|*integration.sh*) true;; *) false;; esac`},
		"real git in a changed package":             {"TestRealGit", `case " $0 $* " in *" -short "*) false;; *) true;; esac`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			root := repositoryFixture(t, func(m, board string) (string, string) {
				original, err := os.ReadFile(filepath.Join("..", "..", "system-flow.yaml"))
				if err != nil {
					t.Fatal(err)
				}
				for _, tier := range []string{"go-test", "integration"} {
					// the repository's own command, given to a stub that fails when it
					// would run the failing test
					args := regexp.MustCompile(`(?m)^  - name: ` + tier + `\n    command: \[(.*)\]$`).FindSubmatch(original)
					if args == nil {
						t.Fatalf("no command of the tier %s in the manifest", tier)
					}
					script, err := json.Marshal("if " + tc.found + "; then " + repositoryFailure(tc.failing) + "; fi")
					if err != nil {
						t.Fatal(err)
					}
					m = suitesE2EReplace(t, "the manifest", m, "  - name: "+tier+"\n    command: [\"true\"]\n",
						"  - name: "+tier+"\n    command: [sh, \"-c\", "+string(script)+", "+string(args[1])+"]\n")
				}
				return m, board
			})
			flai := filepath.Join(root, ".flai-cache", "worktrees", "S-004", "flai")
			for file, text := range map[string]string{
				"go.mod":           "module example.com/flai\n",
				"changed/x.go":     "package changed\n",
				"caller/caller.go": "package caller\n\nimport _ \"example.com/flai/changed\"\n",
			} {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(flai, file)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(flai, file), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			git := changedGit{changed: "flai/changed/x.go\n"}
			out, errOut, code := runVerify(t, root, git, "verify", "S-004", "--json")
			if code != 0 {
				t.Fatalf("the close-out must pass, since it does not run %s: exit %d\n%s%s", tc.failing, code, out, errOut)
			}
			if rep := decodeReport(t, out); !rep.Passed || !slices.Contains(repositoryTiers(rep), "go-test passed") {
				t.Errorf("the close-out ran %q, want go-test passed among them", repositoryTiers(rep))
			}
			out, errOut, code = runVerify(t, root, git, "verify", "S-004", "--all", "--suite", "integration", "--json")
			if code == 0 {
				t.Fatalf("the lane's run of the integration suite must fail:\n%s%s", out, errOut)
			}
			repositoryFailed(t, decodeReport(t, out), "integration", tc.failing)
			// the lane's job runs it without --json, and its thread quotes this text
			out, errOut, _ = runVerify(t, root, git, "verify", "S-004", "--all", "--suite", "integration")
			if !strings.Contains(out+errOut, tc.failing) {
				t.Errorf("the lane's run must print the failing test's name:\n%s%s", out, errOut)
			}
		})
	}
}

// S-1078: the acceptance in this repository's workflow file keeps every
// suite, so a story in review whose last close-out ran only the suites its
// moves name is eligible for the validating lane, which runs the rest. An
// acceptance that listed integration and smoke would hold every such story as
// verify_suites, and the lane would pull none.
func TestAStoryClosedOutByTheRepositorysSuitesIsEligibleForTheLane(t *testing.T) {
	t.Parallel()
	board, err := os.ReadFile(filepath.Join("..", "..", "design", "workflows", "board.md"))
	if err != nil {
		t.Skip("monorepo not present")
	}
	const verifyAll = `verify: {suites: all, when: {integration: ["flai/**", "template/**"], smoke: ["flai/**", "template/**"]}}`
	for _, tc := range []struct {
		name, board string
		eligible    bool
	}{
		{"as it is", string(board), true},
		{"with the acceptance listing the lane's suites", suitesE2EReplace(t, "the workflow file", string(board), verifyAll, "verify: [integration, smoke]"), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root, _ := acceptSuitesProject(t, false, false)
			base := commitOnMain(t, root, "design/workflows/board.md", tc.board, "chore: this repository's board")
			head := rebaseS0001(t, root)
			storeS0001SuitesVerify(t, root, head, base, repositoryCloseOutSuites)
			out, errOut, code := runIn(t, root, "queue", "--json")
			var q mergequeue.Queue
			if code != 0 || json.Unmarshal([]byte(out), &q) != nil {
				t.Fatalf("flai queue --json: exit %d\n%s%s", code, out, errOut)
			}
			held := slices.ContainsFunc(q.Ineligible, func(e mergequeue.Entry) bool {
				return slices.ContainsFunc(e.Reasons, func(r mergequeue.Reason) bool { return r.Kind == mergequeue.KindVerifySuites })
			})
			if got := len(q.Eligible) == 1 && len(q.Ineligible) == 0; got != tc.eligible || held == tc.eligible {
				t.Errorf("eligible %v, held as verify_suites %v; want %v and %v:\n%s", got, held, tc.eligible, !tc.eligible, out)
			}
		})
	}
}
