package mcpserver

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/execx"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/hostapi"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/release"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// stories reads the ids, in order, of a list of ranked stories in a tool's
// answer.
func stories(v any) (ids []string) {
	list, _ := v.([]any)
	for _, s := range list {
		m, _ := s.(map[string]any)
		id, _ := m["id"].(string)
		ids = append(ids, id)
	}
	return ids
}

// S-0217: order_by_policy computes the ready column's order by a policy, the
// project's when none is given, and writes nothing.
func TestOrderByPolicyOrdersTheReadyColumn(t *testing.T) {
	t.Parallel()
	f := setup(t)
	bare := f.readyStory(t, "Bare", t0)
	valued := f.readyStory(t, "Valued", t0)
	if _, failed := f.call(t, "item_edit", map[string]any{"id": valued.ID, "cost_of_delay": map[string]any{"value": 300}, "forecast": map[string]any{"duration": "3h"}}); failed != "" {
		t.Fatal(failed)
	}
	board := filepath.Join(f.repo.KanbanDir(), workitem.BoardFile)
	before, _ := os.ReadFile(board)

	out, failed := f.call(t, "order_by_policy", map[string]any{"policy": "wsjf"})
	if failed != "" {
		t.Fatal(failed)
	}
	got := stories(out["stories"])
	if out["policy"] != "wsjf" || out["applied"] != false || strings.Join(got, " ") != valued.ID+" "+bare.ID {
		t.Fatalf("by wsjf, the valued story first and the bare one after: %v", out)
	}
	list := out["stories"].([]any)
	if first := list[0].(map[string]any); first["figure"] != 100.0 || first["unit"] != "per hour" {
		t.Errorf("wsjf is 300 over 3 hours: %v", first)
	}
	if second := list[1].(map[string]any); second["missing"] != "cost of delay value and forecast duration" {
		t.Errorf("the bare story names what it lacks: %v", second)
	}
	if out, _ := f.call(t, "order_by_policy", map[string]any{}); out["policy"] != "fifo" || strings.Join(stories(out["stories"]), " ") != bare.ID+" "+valued.ID {
		t.Errorf("no policy is the project's, fifo when it sets none: %v", out)
	}
	if _, failed := f.call(t, "order_by_policy", map[string]any{"policy": "random"}); !strings.Contains(failed, `unknown order policy "random"`) {
		t.Errorf("an unknown policy is refused: %q", failed)
	}
	if after, _ := os.ReadFile(board); string(after) != string(before) {
		t.Error("order_by_policy wrote board.md")
	}
}

// S-0217: promote_candidates lists the backlog stories that could go to
// ready and why each other one cannot, capped by limit.
func TestPromoteCandidatesListsTheBacklog(t *testing.T) {
	t.Parallel()
	f := setup(t)
	backlog := func(title string, ready bool) *workitem.Item {
		t.Helper()
		s, err := f.repo.Create(workitem.NewOptions{Type: workitem.Story, Title: title, Parent: f.story.Parent, Owner: "alex", Touches: []string{"docs/" + strings.ToLower(title)}, Now: t0})
		if err != nil {
			t.Fatal(err)
		}
		if ready {
			data, _ := os.ReadFile(s.Path)
			body := strings.Replace(string(data), "## Goal\n", "## Goal\n\nDo it.\n", 1)
			body = strings.Replace(body, "## Acceptance criteria\n", "## Acceptance criteria\n- [ ] works\n", 1)
			_ = os.WriteFile(s.Path, []byte(body), 0o644)
			if _, failed := f.call(t, "item_edit", map[string]any{"id": s.ID, "cost_of_delay": map[string]any{"value": 50}, "forecast": map[string]any{"duration": "1h"}}); failed != "" {
				t.Fatal(failed)
			}
		}
		return s
	}
	one, two, bare := backlog("One", true), backlog("Two", true), backlog("Bare", false)

	out, failed := f.call(t, "promote_candidates", map[string]any{})
	if failed != "" {
		t.Fatal(failed)
	}
	if out["policy"] != "fifo" || strings.Join(stories(out["candidates"]), " ") != one.ID+" "+two.ID {
		t.Errorf("the candidates by fifo: %v", out)
	}
	others, _ := out["others"].([]any)
	if len(others) != 1 || others[0].(map[string]any)["id"] != bare.ID || !strings.Contains(strings.Join(toStrings(others[0].(map[string]any)["reasons"]), "; "), "no goal") {
		t.Errorf("the bare story with its reasons: %v", out["others"])
	}
	if out, _ := f.call(t, "promote_candidates", map[string]any{"limit": 1}); strings.Join(stories(out["candidates"]), " ") != one.ID {
		t.Errorf("limit 1 lists one candidate: %v", out)
	}
	if _, failed := f.call(t, "promote_candidates", map[string]any{"limit": -1}); !strings.Contains(failed, "limit is a number of candidates") {
		t.Errorf("a negative limit is refused: %q", failed)
	}
}

// S-0217: release_evaluate says whether the release policy is met, reading
// git for what is released, and says so when it cannot read git.
func TestReleaseEvaluateWeighsWhatIsPending(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	if _, failed := setup(t).call(t, "release_evaluate", map[string]any{}); !strings.Contains(failed, "on the host run flai release --evaluate") {
		t.Errorf("without a runner it says how to on the host: %q", failed)
	}

	f := setupWith(t, func(o *Options) { o.Runner = execx.System{} })
	root := f.repo.Root
	for _, args := range [][]string{{"init", "-q", "-b", "main"}, {"add", "-A"}, {"commit", "-q", "-m", "init"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	out, failed := f.call(t, "release_evaluate", map[string]any{})
	if failed != "" {
		t.Fatal(failed)
	}
	if out["policy"] != "judgement" || out["met"] != false || out["count"] != 0.0 || out["reason"] == "" {
		t.Errorf("judgement, with nothing pending, is not met: %v", out)
	}
	count := 1
	f.repo.Manifest.Orchestration.Release.Policy, f.repo.Manifest.Orchestration.Release.Count = "threshold", &count
	if out, failed := f.call(t, "release_evaluate", map[string]any{}); failed != "" || out["policy"] != "threshold" || out["met"] != false || out["count_threshold"] != 1.0 ||
		!strings.Contains(out["reason"].(string), "no accepted story is waiting for a release") {
		t.Errorf("a threshold is not met by nothing pending: %v %s", out, failed)
	}
}

// S-0221: item_move refuses the orchestrator a move of a story to done, as it
// refuses every agent, and names the way it accepts one: flai accept with
// --by orchestrator, while accept_reviews is on (ADR-0093). An epic's
// refusal, and the story's agent's, are as before.
func TestItemMoveToDoneNamesTheOrchestratorsWay(t *testing.T) {
	t.Parallel()
	f := setupWith(t, func(o *Options) { o.Agent, o.Role = workitem.ActivityOrchestrator, guard.RoleOrchestrate })
	_, failed := f.call(t, "item_move", map[string]any{"id": f.story.ID, "to": workitem.Done})
	want := "flai accept " + f.story.ID + " --by orchestrator --verified <commit> --evidence <file>, while orchestration.permissions.accept_reviews is on (ADR-0093)"
	if !strings.Contains(failed, want) || !strings.Contains(failed, "item_move never makes") {
		t.Errorf("orchestrator: %q, want it to name %q", failed, want)
	}
	if story, _ := f.repo.Get(f.story.ID); story.Status != workitem.InProgress {
		t.Errorf("the refused move must change nothing: %s", story.Status)
	}
	if _, failed := f.call(t, "item_move", map[string]any{"id": f.story.Parent, "to": workitem.Done}); !strings.Contains(failed, "only the operator") {
		t.Errorf("orchestrator, epic: %q", failed)
	}
	agent := setup(t)
	if _, failed := agent.call(t, "item_move", map[string]any{"id": agent.story.ID, "to": workitem.Done}); !strings.Contains(failed, "only the operator") || strings.Contains(failed, "flai accept "+agent.story.ID) {
		t.Errorf("story's agent: %q", failed)
	}
}

// publishing is a project whose cli component was released at 1.0.0 and
// pushed to a bare remote, with S-0001 (tagged batch, worth 300 a week) and
// S-0002 (tagged batch, no value) of E-0001, in progress, accepted since,
// and S-0003 of E-0001 in the backlog. The orchestrator's flai mcp serves
// it with orchestration.permissions.publish on, publishing through a
// hostapi.Publisher whose flai release --pending is flaiPending, and running
// git through gitLog, which records each command.
type publishing struct {
	*fixture
	root, remote string
	push         bool            // the push host action
	journal      []hostapi.Entry // the host's journal
	ran          int             // runs of flai release --pending
	// meanwhile, when set, runs as flai release --pending starts: another
	// publish that outruns it
	meanwhile func()
	mu        sync.Mutex
	git       []string // the git commands the server ran, each "<dir>: <args>"
}

// gitLog is the server's runner in a publishing project: the system's,
// recording each git command it runs.
type gitLog struct {
	execx.System
	pf *publishing
}

func (g gitLog) Run(dir, name string, args ...string) (string, error) {
	if name == "git" {
		g.pf.mu.Lock()
		g.pf.git = append(g.pf.git, dir+": "+strings.Join(args, " "))
		g.pf.mu.Unlock()
	}
	return g.System.Run(dir, name, args...)
}

// ranGit is the git commands the server ran, in order.
func (pf *publishing) ranGit() []string {
	pf.mu.Lock()
	defer pf.mu.Unlock()
	return slices.Clone(pf.git)
}

func publishProject(t *testing.T, accepted bool) *publishing {
	t.Helper()
	return publishProjectAs(t, accepted, guard.RoleOrchestrate, "claude")
}

// publishProjectAs is publishProject served to agent in role.
func publishProjectAs(t *testing.T, accepted bool, role, agent string) *publishing {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	pf := &publishing{root: t.TempDir(), remote: filepath.Join(t.TempDir(), "remote.git"), push: true}
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(pf.root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []string{"wip/kanban/tasks", "wip/agents", "wip/archive"} {
		write(filepath.Join(d, ".gitkeep"), "")
	}
	write("system-flow.yaml", "version: 1\nname: t\nkey: t\nlayout:\n  design: design\n  docs: docs\n  wip: wip\nprojects:\n  - name: cli\n    path: cli\n    kind: go\norchestration:\n  permissions:\n    publish: true\n")
	write(".gitignore", ".flai-cache/\n")
	write("cli/main.go", "package main\n")
	write("wip/kanban/epics/E-0001-cli.md", "---\nid: E-0001\ntype: epic\nnature: feature\ntitle: CLI\nstatus: in-progress\n---\n# E-0001 CLI\n")
	write("wip/kanban/stories/S-0003-three.md", "---\nid: S-0003\ntype: story\nnature: feature\ntitle: Three\nstatus: backlog\nparent: E-0001\n---\n# S-0003 Three\n")
	gitIn(t, pf.root, "init", "-q", "-b", "main")
	gitIn(t, pf.root, "add", "-A")
	gitIn(t, pf.root, "commit", "-q", "-m", "init")
	gitIn(t, pf.root, "tag", "-a", "cli/v1.0.0", "-m", "cli 1.0.0")
	gitIn(t, filepath.Dir(pf.remote), "init", "-q", "--bare", "-b", "main", pf.remote)
	gitIn(t, pf.root, "remote", "add", "origin", pf.remote)
	gitIn(t, pf.root, "push", "-q", "-u", "origin", "main", "--tags")
	if accepted {
		// accepted as flai accept leaves a story: archived, done, committed
		for _, s := range []struct{ id, slug, value string }{{"S-0001", "one", "cost_of_delay:\n  value: 300\n  by: t\n  at: 2026-10-01T09:00:00Z\n"}, {"S-0002", "two", ""}} {
			write("wip/archive/kanban/stories/"+s.id+"-"+s.slug+".md", "---\nid: "+s.id+"\ntype: story\nnature: feature\ntitle: "+s.slug+"\nstatus: done\nparent: E-0001\ntags: [batch]\n"+s.value+"---\n# "+s.id+" "+s.slug+"\n")
			write("cli/"+s.slug+".go", "package main\n")
			gitIn(t, pf.root, "add", "-A")
			gitIn(t, pf.root, "commit", "-q", "-m", "chore: ["+s.id+"] accept and archive")
		}
	}
	repo, err := workitem.Open(pf.root)
	if err != nil {
		t.Fatal(err)
	}
	pb := &hostapi.Publisher{Run: pf.flaiPending(repo), Now: func() time.Time { return t0 }, Host: hostapi.Host{
		Enabled: func(action, root string) bool { return pf.push && action == hostapi.ActionPush && root == pf.root },
		Record:  func(e hostapi.Entry) { pf.journal = append(pf.journal, e) },
	}}
	// flai serve sets the orchestrator's role in its session (S-0219)
	srv := New(Options{Repo: repo, Agent: agent, Role: role, Version: "test", Now: func() time.Time { return t0 }, Runner: gitLog{pf: pf}, Publish: pb})
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	ct, st := mcp.NewInMemoryTransports()
	if _, err := srv.Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "orchestrator", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	pf.fixture = &fixture{repo: repo, cs: cs}
	return pf
}

// flaiPending stands in for the flai release --pending that publish.run
// runs, which is flai's command and tested there (cmd's
// TestReleasePendingFromACloneMissingTheRemotesTags and
// TestReleasePendingFromACloneBehindItsRemoteBranch): it refuses with exit
// 3 and flai's own words, from release.CheckRemote, while the remote is
// ahead of the clone, and otherwise answers with the batch release.Pending
// finds, tagged and pushed, changing nothing. With nothing pending it exits
// 2, as --require-pending does, naming each component's newest release in
// covered_by (S-0643).
func (pf *publishing) flaiPending(repo *workitem.Repo) hostapi.Runner {
	return func(_ context.Context, r hostapi.Run) (hostapi.Ran, error) {
		pf.ran++
		if pf.meanwhile != nil {
			pf.meanwhile()
		}
		if got := strings.Join(r.Args, " "); got != "release --pending --require-pending --json" || r.Dir != pf.root {
			return hostapi.Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": "ran " + got + " in " + r.Dir}}}, nil
		}
		if refusal := release.CheckRemoteAfresh(execx.System{}, pf.root, repo.Manifest).Refusal(); refusal != "" {
			return hostapi.Ran{Exit: 3, Events: []map[string]any{{"level": "FATAL", "err": refusal}}}, nil
		}
		b, err := release.PendingBatch(execx.System{}, pf.root, repo.Manifest, repo)
		if err != nil {
			return hostapi.Ran{}, err
		}
		if len(b.Plans) == 0 {
			covered, err := release.LastReleases(execx.System{}, pf.root, repo.Manifest)
			if err != nil {
				return hostapi.Ran{}, err
			}
			out, _ := json.Marshal(map[string]any{"plans": []any{}, "tags": []string{}, "pushed": false, "reason": "nothing pending", "covered_by": covered})
			return hostapi.Ran{Exit: 2, Stdout: out, Events: []map[string]any{{"level": "FATAL", "err": "nothing pending: another publish released it, " + covered[0].String()}}}, nil
		}
		tags := []string{}
		for _, p := range b.Plans {
			tags = append(tags, p.Tag)
		}
		out, _ := json.Marshal(map[string]any{"plans": b.Plans, "tags": tags, "pushed": true, "published": []string{}})
		return hostapi.Ran{Stdout: out}, nil
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// state is what a refused publish leaves alone: the tags, the files, the
// head, and the remote.
func (pf *publishing) state(t *testing.T) string {
	t.Helper()
	return strings.Join([]string{gitIn(t, pf.root, "tag", "--list"), gitIn(t, pf.root, "status", "--porcelain"), gitIn(t, pf.root, "rev-parse", "HEAD"), gitIn(t, pf.remote, "show-ref")}, "\n--\n")
}

func (pf *publishing) policy(rel manifest.Release) { pf.repo.Manifest.Orchestration.Release = rel }

// S-0222: release_publish publishes the batch under threshold met, theme met,
// and judgement with a reason, through publish.run's flai release --pending,
// and returns the policy and its figures, the versions and tags, and the
// items bundled; the host's journal names the orchestrator and its reason.
func TestReleasePublishPublishesWhenThePolicyIsMet(t *testing.T) {
	t.Parallel()
	value := 300.0
	for _, c := range []struct {
		name, reason, want string
		rel                manifest.Release
	}{
		{"threshold", "", "at or over the threshold of 300 USD/week", manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value}},
		{"theme", "every story tagged batch is accepted", "every story tagged batch is accepted", manifest.Release{Policy: manifest.ReleaseTheme, Tag: "batch"}},
		{"judgement", "S-0001 and S-0002 make the batch command whole", "S-0001 and S-0002 make the batch command whole", manifest.Release{Policy: manifest.ReleaseJudgement}},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			pf := publishProject(t, true)
			pf.policy(c.rel)
			out, failed := pf.call(t, "release_publish", map[string]any{"reason": c.reason})
			if failed != "" {
				t.Fatal(failed)
			}
			if out["policy"] != c.name || !strings.Contains(out["reason"].(string), c.want) || pf.ran != 1 || out["released"] != true || out["covered_by"] != nil {
				t.Errorf("the policy and the reason it published by: %v, ran %d", out, pf.ran)
			}
			if ev := out["evaluation"].(map[string]any); ev["count"] != 2.0 || ev["value"] != 300.0 || ev["policy"] != c.name {
				t.Errorf("the evaluation's figures: %v", ev)
			}
			versions, _ := out["versions"].([]any)
			if len(versions) != 1 {
				t.Fatalf("one component released: %v", out)
			}
			if v := versions[0].(map[string]any); v["component"] != "cli" || v["from"] != "1.0.0" || v["to"] != "1.1.0" || v["level"] != "minor" || strings.Join(stories(v["items"]), " ") != "S-0001 S-0002" {
				t.Errorf("cli 1.0.0 to 1.1.0 with both stories: %v", v)
			}
			if strings.Join(toStrings(out["tags"]), " ") != "cli/v1.1.0" || strings.Join(toStrings(out["items"]), " ") != "S-0001 S-0002" || out["pushed"] != true {
				t.Errorf("the tags and the items bundled: %v", out)
			}
			if len(pf.journal) != 1 {
				t.Fatalf("one run journalled: %+v", pf.journal)
			}
			if e := pf.journal[0]; e.Action != hostapi.ActionPush || e.Method != "mcp.release_publish" || e.By != "orchestrator (claude)" || e.Outcome != "done" ||
				!strings.HasPrefix(e.Detail, c.name+": ") || !strings.Contains(e.Detail, c.want) || !strings.HasSuffix(e.Detail, "pushed with tags cli/v1.1.0") {
				t.Errorf("the journal tells the orchestrator's release from the operator's: %+v", e)
			}
		})
	}
}

// S-0222: release_publish refuses, saying why and what would allow it, and
// changing no file, tag, or remote, under threshold and theme not met, a
// batch held under whole_epics, judgement with no reason, the push action
// off, and nothing accepted and unreleased; and to anyone but the
// orchestrator, and while publish is off.
func TestReleasePublishRefusesWhenThePolicyIsNotMet(t *testing.T) {
	t.Parallel()
	value, count := 300.0, 3
	for _, c := range []struct {
		name     string
		rel      manifest.Release
		push     bool
		reason   string
		want     []string
		journals bool
	}{
		{"threshold not met", manifest.Release{Policy: manifest.ReleaseThreshold, Count: &count}, true, "", []string{"the release policy threshold is not met", "their count, 2, is under the threshold of 3", "It publishes once it is"}, false},
		{"theme not met", manifest.Release{Policy: manifest.ReleaseTheme, Epic: "E-0001"}, true, "E-0001 is done", []string{"the release policy theme is not met", "not yet accepted: S-0003"}, false},
		{"held by whole_epics", manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value, WholeEpics: true}, true, "", []string{"whole_epics holds the batch back", "S-0001, whose epic E-0001 is in-progress; S-0002, whose epic E-0001 is in-progress", "once each of those epics is in review or done"}, false},
		{"held under judgement", manifest.Release{Policy: manifest.ReleaseJudgement, WholeEpics: true}, true, "coherent", []string{"whole_epics holds the batch back", "S-0001, whose epic E-0001"}, false},
		{"judgement with no reason", manifest.Release{Policy: manifest.ReleaseJudgement}, true, "  ", []string{"the release policy is judgement", "give reason, one sentence"}, false},
		{"push off", manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value}, false, "", []string{"needs the push host action", `the host action "push" is not enabled`, "flai serve enable push"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			pf := publishProject(t, true)
			pf.policy(c.rel)
			pf.push = c.push
			before := pf.state(t)
			_, failed := pf.call(t, "release_publish", map[string]any{"reason": c.reason})
			for _, w := range c.want {
				if !strings.Contains(failed, w) {
					t.Errorf("the refusal says %q: %q", w, failed)
				}
			}
			if pf.ran != 0 {
				t.Errorf("a refusal runs no flai release --pending: ran %d", pf.ran)
			}
			if after := pf.state(t); after != before {
				t.Errorf("a refusal changes no file, tag, or remote:\n%s\nvs\n%s", before, after)
			}
			if journalled := len(pf.journal) == 1 && pf.journal[0].Outcome == "disabled" && pf.journal[0].By == "orchestrator (claude)"; journalled != c.journals || (!c.journals && len(pf.journal) != 0) {
				t.Errorf("only the push action's refusal is journalled, as publish.run's is: %+v", pf.journal)
			}
		})
	}

	t.Run("nothing pending", func(t *testing.T) {
		t.Parallel()
		pf := publishProject(t, false)
		pf.policy(manifest.Release{Policy: manifest.ReleaseJudgement})
		before := pf.state(t)
		if _, failed := pf.call(t, "release_publish", map[string]any{"reason": "ready"}); !strings.Contains(failed, "nothing is accepted and not yet released") || pf.ran != 0 || pf.state(t) != before {
			t.Errorf("nothing to publish: %q, ran %d", failed, pf.ran)
		}
	})
	t.Run("publish off and not the orchestrator", func(t *testing.T) {
		t.Parallel()
		pf := publishProject(t, true)
		pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
		pf.repo.Manifest.Orchestration.Permissions.Publish = false
		if _, failed := pf.call(t, "release_publish", map[string]any{}); !strings.Contains(failed, "orchestration.permissions.publish, which is off") || pf.ran != 0 {
			t.Errorf("publish off: %q, ran %d", failed, pf.ran)
		}
		if _, failed := setup(t).call(t, "release_publish", map[string]any{}); !strings.Contains(failed, "release_publish is the orchestrator's") || !strings.Contains(failed, "ADR-0067") {
			t.Errorf("a story's agent: %q", failed)
		}
	})
}

// S-0974: release_publish publishes for the operator's assistant as for the
// orchestrator, by the release policy and under the push host action, though
// the orchestrator's publish permission is off, and the host's journal names
// the assistant's turn.
func TestReleasePublishPublishesForTheAssistant(t *testing.T) {
	t.Parallel()
	value := 300.0
	pf := publishProjectAs(t, true, guard.RoleAssist, "assistant-c1")
	pf.repo.Manifest.Orchestration.Permissions.Publish = false
	pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
	pf.push = false
	if _, failed := pf.call(t, "release_publish", map[string]any{}); !strings.Contains(failed, "needs the push host action") || pf.ran != 0 {
		t.Errorf("the push host action off: %q, ran %d", failed, pf.ran)
	}
	pf.push, pf.journal = true, nil
	out, failed := pf.call(t, "release_publish", map[string]any{"reason": "the operator asked for it"})
	if failed != "" || out["released"] != true || out["reason"] != "the operator asked for it" || pf.ran != 1 {
		t.Fatalf("published: %v, %q, ran %d", out, failed, pf.ran)
	}
	if len(pf.journal) != 1 || pf.journal[0].By != "assistant-c1" || pf.journal[0].Action != hostapi.ActionPush {
		t.Errorf("the journal names the assistant: %+v", pf.journal)
	}
	pf = publishProjectAs(t, true, guard.RoleAssist, "assistant-c1")
	high := 1000.0
	pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &high})
	if _, failed := pf.call(t, "release_publish", map[string]any{"reason": "the operator asked for it"}); !strings.Contains(failed, "the release policy threshold is not met") || pf.ran != 0 {
		t.Errorf("the policy not met: %q, ran %d", failed, pf.ran)
	}
}

// S-0222: when flai release --pending refuses with exit 3, because the
// remote's branch moved, release_publish returns flai's message unchanged as
// a conflict, and nothing changes but the fetch. Release tags the remote has
// and the clone lacks (S-0174) no longer reach it: the fetch brings them
// first (TestReleasePublishFetchesBeforeItWeighsTheBatch).
func TestReleasePublishReturnsTheRemotesRefusalAsAConflict(t *testing.T) {
	t.Parallel()
	// each case asks its own remote afresh, with CheckRemoteAfresh, after
	// moving it, so the answer kept for RemoteTTL is never one from before
	value := 300.0
	for _, c := range []struct {
		name  string
		ahead func(t *testing.T, pf *publishing)
		want  string
	}{
		{"moved remote", func(t *testing.T, pf *publishing) {
			other := filepath.Join(t.TempDir(), "other")
			gitIn(t, filepath.Dir(other), "clone", "-q", pf.remote, other)
			gitIn(t, other, "commit", "-q", "--allow-empty", "-m", "docs: from elsewhere")
			gitIn(t, other, "push", "-q", "origin", "main")
		}, "origin/main has commits this clone lacks"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			pf := publishProject(t, true)
			pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
			c.ahead(t, pf)
			before := pf.state(t)
			_, failed := pf.call(t, "release_publish", map[string]any{})
			// asked after the call, whose fetch brought the remote's branch
			refusal := release.CheckRemoteAfresh(execx.System{}, pf.root, pf.repo.Manifest).Refusal()
			if refusal == "" || failed != refusal || !strings.HasPrefix(failed, "conflict: refusing to publish: ") || !strings.Contains(failed, c.want) {
				t.Errorf("flai's refusal, unchanged, as a conflict:\n got %q\nwant %q, naming %q", failed, refusal, c.want)
			}
			if pf.ran != 1 || pf.state(t) != before {
				t.Errorf("the refused publish changes nothing: ran %d", pf.ran)
			}
			if len(pf.journal) != 1 || pf.journal[0].Outcome != "failed" || pf.journal[0].By != "orchestrator (claude)" || !strings.Contains(pf.journal[0].Detail, c.want) {
				t.Errorf("the refusal is journalled: %+v", pf.journal)
			}
		})
	}
}

// made is what a publish must not make (ADR-0316 §1): each work item and its
// status, each file under wip/, board.md and its order among them, the
// branches, and the worktrees.
func (pf *publishing) made(t *testing.T) string {
	t.Helper()
	items, err := pf.repo.List(true)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, it := range items {
		lines = append(lines, it.ID+" "+it.Status)
	}
	err = filepath.WalkDir(filepath.Join(pf.root, "wip"), func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(pf.root, path)
		lines = append(lines, rel+"\n"+string(data))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	lines = append(lines, gitIn(t, pf.root, "branch", "--list"), gitIn(t, pf.root, "worktree", "list", "--porcelain"))
	return strings.Join(lines, "\n--\n")
}

// S-0837: one release_publish call that publishes makes no story, task,
// branch, or worktree (ADR-0316 §1): the board, its items and their order,
// the branches, and the worktrees are as they were before it.
func TestReleasePublishMakesNoStoryTaskBranchOrWorktree(t *testing.T) {
	t.Parallel()
	value := 300.0
	pf := publishProject(t, true)
	pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
	board := filepath.Join(pf.root, "wip", "kanban", workitem.BoardFile)
	if err := os.WriteFile(board, []byte("---\ntitle: Board\nupdated: 2026-10-01\nstatus: active\norder:\n  - S-0003\n---\n\n# Board\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// git names a worktree by its resolved path, and a temporary folder may be
	// under a symbolic link, as macOS's /var is
	worktree, err := filepath.EvalSymlinks(pf.root)
	if err != nil {
		t.Fatal(err)
	}
	before := pf.made(t)
	if !strings.Contains(before, "S-0001 done") || !strings.Contains(before, "wip/kanban/board.md\n") || !strings.Contains(before, "worktree "+worktree+"\n") {
		t.Fatalf("the snapshot reads the items, the board, and the worktrees: %s", before)
	}
	out, failed := pf.call(t, "release_publish", map[string]any{})
	if failed != "" || out["released"] != true || strings.Join(toStrings(out["tags"]), " ") != "cli/v1.1.0" || pf.ran != 1 {
		t.Fatalf("it publishes: %v %q, ran %d", out, failed, pf.ran)
	}
	if after := pf.made(t); after != before {
		t.Errorf("a publish makes no story, task, branch, or worktree, and leaves the board as it was:\n%s\nvs\n%s", before, after)
	}
}

// S-0837: release_publish fetches the remote's branch and tags into the main
// checkout before it weighs the batch (ADR-0316 §2), so that release tags
// published from another clone are here when it evaluates and publishes; a
// fetch that fails refuses, publishing and journalling nothing; and a
// project with no remote has nothing to fetch and publishes here.
func TestReleasePublishFetchesBeforeItWeighsTheBatch(t *testing.T) {
	t.Parallel()
	value := 300.0
	t.Run("before the evaluation", func(t *testing.T) {
		t.Parallel()
		pf := publishProject(t, true)
		pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
		gitIn(t, pf.remote, "tag", "cli/v1.4.0", "main") // published from another clone
		out, failed := pf.call(t, "release_publish", map[string]any{})
		if failed != "" {
			t.Fatal(failed)
		}
		ran := pf.ranGit()
		fetch, evaluated := slices.Index(ran, pf.root+": fetch --quiet --tags origin"), slices.IndexFunc(ran, func(c string) bool { return strings.Contains(c, ": show-ref ") })
		if fetch < 0 || evaluated < 0 || fetch > evaluated {
			t.Errorf("git fetch --tags origin in the main checkout, before the evaluation reads the tags: %q", ran)
		}
		versions, _ := out["versions"].([]any)
		if len(versions) != 1 || versions[0].(map[string]any)["from"] != "1.4.0" || strings.Join(toStrings(out["tags"]), " ") != "cli/v1.5.0" {
			t.Errorf("it publishes from the release the fetch brought: %v", out)
		}
	})
	t.Run("a fetch that fails", func(t *testing.T) {
		t.Parallel()
		pf := publishProject(t, true)
		pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
		gitIn(t, pf.root, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone.git"))
		before := pf.state(t)
		_, failed := pf.call(t, "release_publish", map[string]any{})
		for _, w := range []string{"fetches origin's branch and tags before it weighs the batch", "the fetch failed, so nothing was published", "git fetch --tags origin in " + pf.root, "then call release_publish again"} {
			if !strings.Contains(failed, w) {
				t.Errorf("the refusal says %q: %q", w, failed)
			}
		}
		if pf.ran != 0 || len(pf.journal) != 0 || pf.state(t) != before {
			t.Errorf("a failed fetch runs no flai release --pending, journals nothing, and changes nothing: ran %d, journal %+v", pf.ran, pf.journal)
		}
	})
	t.Run("no remote", func(t *testing.T) {
		t.Parallel()
		pf := publishProject(t, true)
		pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
		gitIn(t, pf.root, "remote", "remove", "origin")
		out, failed := pf.call(t, "release_publish", map[string]any{})
		if failed != "" || pf.ran != 1 || strings.Join(toStrings(out["tags"]), " ") != "cli/v1.1.0" {
			t.Errorf("with no remote there is nothing to fetch, and it publishes: %v %q, ran %d", out, failed, pf.ran)
		}
		if ran := pf.ranGit(); slices.ContainsFunc(ran, func(c string) bool { return strings.Contains(c, ": fetch ") }) {
			t.Errorf("nothing is fetched: %q", ran)
		}
	})
}

// S-0837: when another publish already released what was pending,
// release_publish publishes nothing and changes nothing, and answers, with
// no error, which release covers each component (ADR-0316 §2): when the
// fetch brings that release's tags, before flai release --pending runs; and
// when it ran meanwhile, from flai release --pending --require-pending's
// exit 2 and its covered_by.
func TestReleasePublishNamesTheReleaseThatCoveredIt(t *testing.T) {
	t.Parallel()
	value := 300.0
	covered := func(t *testing.T, out map[string]any, tag string) {
		t.Helper()
		list, _ := out["covered_by"].([]any)
		if out["released"] != false || len(list) != 1 || list[0].(map[string]any)["component"] != "cli" || list[0].(map[string]any)["tag"] != tag {
			t.Errorf("released false, and covered_by names %s for cli: %v", tag, out)
		}
		if len(toStrings(out["tags"])) != 0 || len(out["versions"].([]any)) != 0 || len(out["items"].([]any)) != 0 || out["pushed"] != false {
			t.Errorf("nothing is released, tagged, or pushed: %v", out)
		}
	}
	t.Run("the fetch brings it", func(t *testing.T) {
		t.Parallel()
		pf := publishProject(t, true)
		pf.policy(manifest.Release{Policy: manifest.ReleaseThreshold, Value: &value})
		// another clone takes the accepted commits and publishes them
		gitIn(t, pf.root, "push", "-q", "origin", "main")
		other := filepath.Join(t.TempDir(), "other")
		gitIn(t, filepath.Dir(other), "clone", "-q", pf.remote, other)
		gitIn(t, other, "tag", "-a", "cli/v1.1.0", "-m", "cli 1.1.0")
		gitIn(t, other, "push", "-q", "origin", "cli/v1.1.0")
		out, failed := pf.call(t, "release_publish", map[string]any{})
		if failed != "" {
			t.Fatalf("a publish another one outran is no refusal: %q", failed)
		}
		covered(t, out, "cli/v1.1.0")
		if ev := out["evaluation"].(map[string]any); ev["count"] != 0.0 {
			t.Errorf("weighed after the fetch, nothing is pending: %v", ev)
		}
		if pf.ran != 0 || len(pf.journal) != 0 {
			t.Errorf("flai release --pending does not run, and nothing is journalled: ran %d, journal %+v", pf.ran, pf.journal)
		}
		// all it changed is what a fetch changes
		after := pf.state(t)
		gitIn(t, pf.root, "fetch", "-q", "--tags", "origin")
		if pf.state(t) != after {
			t.Errorf("release_publish changed more than its fetch did")
		}
	})
	t.Run("it ran meanwhile", func(t *testing.T) {
		t.Parallel()
		pf := publishProject(t, true)
		pf.policy(manifest.Release{Policy: manifest.ReleaseJudgement})
		var mid string
		pf.meanwhile = func() {
			// the operator's Publish, in this clone, after the evaluation
			gitIn(t, pf.root, "tag", "-a", "cli/v1.1.0", "-m", "cli 1.1.0")
			mid = pf.state(t)
		}
		out, failed := pf.call(t, "release_publish", map[string]any{"reason": "S-0001 and S-0002 make the batch command whole"})
		if failed != "" {
			t.Fatalf("exit 2, covered, is no refusal: %q", failed)
		}
		covered(t, out, "cli/v1.1.0")
		if out["reason"] != "S-0001 and S-0002 make the batch command whole" || out["policy"] != "judgement" || pf.ran != 1 {
			t.Errorf("the policy and the reason it was asked for: %v, ran %d", out, pf.ran)
		}
		if pf.state(t) != mid {
			t.Errorf("nothing changed after the other publish")
		}
		if len(pf.journal) != 1 || pf.journal[0].Outcome != "done" || !strings.HasSuffix(pf.journal[0].Detail, "nothing pushed: nothing pending; covered by cli/v1.1.0") {
			t.Errorf("the journal names the release that covered it: %+v", pf.journal)
		}
	})
}
