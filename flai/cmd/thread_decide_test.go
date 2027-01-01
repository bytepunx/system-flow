package cmd

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// decideManifest is the manifest of a decideProject, whose operator is alex,
// for a case to add to.
const decideManifest = "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"

// decideProject is a project with a story in progress whose agent asked on
// TH-0001, where the orchestrator recommended an answer, and on TH-0002,
// where nobody answered yet. Every one is the same, so that what the command
// writes in one can be compared with what the tool writes in another.
func decideProject(t *testing.T) *workitem.Repo {
	t.Helper()
	root := tempProject(t)
	writeIn(t, root, "system-flow.yaml", decideManifest)
	writeIn(t, root, "design/system/plan.md", "---\ntitle: Plan\n---\n\n# Plan\n\n## Shape\n\nThe CLI first.\n")
	repo, err := workitem.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	story, err := repo.Create(workitem.NewOptions{Type: workitem.Story, Title: "Slice", Owner: "alex", Now: answerAt(0)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.OpenStream(story, workitem.StreamOptions{Agent: "agent-S-0001", Now: answerAt(0)}); err != nil {
		t.Fatal(err)
	}
	for _, title := range []string{"Which first", "How often"} {
		if _, err := threads.New(repo, threads.NewOptions{Title: title, On: story.ID, Author: "agent-S-0001", Text: title + "?", Now: answerAt(0)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := threads.ReplyWith(repo, "TH-0001", "orchestrator", "The CLI.", answerAt(1), threads.Marks{Recommendation: true}); err != nil {
		t.Fatal(err)
	}
	if err := threads.MirrorNarrative(repo, story.ID); err != nil {
		t.Fatal(err)
	}
	return repo
}

// sessionOf sets the environment to that of a session with env, and nothing
// of the one the tests run in.
func sessionOf(t *testing.T, env map[string]string) {
	t.Helper()
	noAgentEnv(t)
	t.Setenv("FLAI_AGENT", "")
	for k, v := range env {
		t.Setenv(k, v)
	}
}

// theDelegate is the environment flai serve starts the delegate with.
var theDelegate = map[string]string{"FLAI_ROLE": guard.RoleDecide, guard.StartedByEnv: guard.StartedByServe, "FLAI_AGENT": "delegate"}

// decideTool calls thread_decide at minute m on a server over stdio's
// options, whose session is the environment's, as flai mcp makes it.
func decideTool(t *testing.T, repo *workitem.Repo, m int, args map[string]any) (out map[string]any, failed string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	ct, st := mcp.NewInMemoryTransports()
	opt := mcpserver.Options{Repo: repo, Agent: mcpAgent(""), Version: "test", Now: func() time.Time { return answerAt(m) }}.WithSession(mcpserver.SessionFromEnv())
	if _, err := mcpserver.New(opt).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "delegate", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	got := mcpAnswer(ctx, t, cs, mcp.CallToolParams{Name: "thread_decide", Arguments: args})
	if why, refused := strings.CutPrefix(got, "error: "); refused {
		return nil, why
	}
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("thread_decide: %v\n%s", err, got)
	}
	return out, ""
}

// wipOf is every file below the project's wip folder, by its path there.
func wipOf(t *testing.T, repo *workitem.Repo) map[string]string {
	t.Helper()
	files := map[string]string{}
	dir := filepath.Join(repo.Root, "wip")
	if err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = read(t, path)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return files
}

// S-1136 criteria 1 to 3, ADR-0433 §5: the delegate confirms a
// recommendation, overrules one, and answers with none pending, by flai
// thread decide and by thread_decide. Both write the same entry in the same
// files and answer with the same entries, the thread is answered, the story's
// narrative shows it so, and no digest entry is written.
func TestThreadDecideAndItsToolWriteTheSameDecision(t *testing.T) {
	sessionOf(t, theDelegate)
	for _, c := range []struct {
		name, id string
		args     []string
		in       map[string]any
		entry    []string
	}{
		{"confirms", "TH-0001",
			[]string{"--confirm", "--verdict", "The CLI first.", "--class", "scope", "--class", "design", "--passed-over", "The dashboard, later", "--passed-over", "Both", "--reason", "The plan says so.", "--source", "design/system/plan.md#Shape"},
			map[string]any{"confirm": true, "verdict": "The CLI first.", "classes": []string{"scope", "design"}, "passed_over": []string{"The dashboard, later", "Both"}, "reason": "The plan says so.", "source": "design/system/plan.md#Shape"},
			[]string{"Verdict: The CLI first.", "Class: design, scope", "Choice: the recommendation of 2026-09-15T21:01:00Z orchestrator, confirmed.", "- The dashboard, later\n- Both", "Reason: The plan says so.", "Source: design/system/plan.md § Shape"}},
		{"overrules", "TH-0001",
			[]string{"--answer", "The dashboard.", "--verdict", "The dashboard first.", "--class", "scope", "--reason", "Alex asked to see it."},
			map[string]any{"answer": "The dashboard.", "verdict": "The dashboard first.", "classes": []string{"scope"}, "reason": "Alex asked to see it."},
			[]string{"Choice: The dashboard.", "Overrules: the recommendation of 2026-09-15T21:01:00Z orchestrator.", "Passed over: there was no other option.", "No source: this decision rests on none."}},
		{"answers", "TH-0002",
			[]string{"--answer", "Daily.", "--verdict", "Once a day.", "--class", "routine", "--reason", "It costs nothing."},
			map[string]any{"answer": "Daily.", "verdict": "Once a day.", "classes": []string{"routine"}, "reason": "It costs nothing."},
			[]string{"Choice: Daily."}},
	} {
		t.Run(c.name, func(t *testing.T) {
			byCommand, byTool := decideProject(t), decideProject(t)
			_, view := answer(t, byCommand.Root, 2, append([]string{"thread", "decide", c.id}, c.args...)...)
			c.in["id"] = c.id
			out, failed := decideTool(t, byTool, 2, c.in)
			if failed != "" {
				t.Fatalf("thread_decide: %s", failed)
			}
			if a, b := wipOf(t, byCommand), wipOf(t, byTool); !reflect.DeepEqual(a, b) {
				t.Errorf("the command and the tool write other files:\n%v\n%v", a, b)
			}
			if !reflect.DeepEqual(view["entries"], out["entry_list"]) || view["status"] != "answered" || out["status"] != "answered" {
				t.Errorf("the command and the tool answer otherwise:\n%v\n%v", view, out)
			}
			for _, v := range []map[string]any{view, out} {
				if _, ok := v["digest"]; ok || v["pending_recommendation"] != nil {
					t.Errorf("a decision names a digest entry or leaves a recommendation pending: %v", v)
				}
			}
			entries := view["entries"].([]any)
			last := entries[len(entries)-1].(map[string]any)
			if last["author"] != "delegate" || last["decision"] == nil {
				t.Errorf("the entry is no decision of the delegate's: %v", last)
			}
			shown, _, _ := runIn(t, byCommand.Root, "thread", "show", c.id)
			for _, want := range append(c.entry, "2026-09-15T21:02:00Z delegate (decision)\nVerdict: ") {
				if !strings.Contains(shown, want) {
					t.Errorf("flai thread show lacks %q:\n%s", want, shown)
				}
			}
			if n := read(t, byCommand.NarrativePath("S-0001")); !strings.Contains(n, c.id) || !strings.Contains(n, "answered") {
				t.Errorf("the narrative does not show %s answered:\n%s", c.id, n)
			}
			if _, err := os.Stat(filepath.Join(byCommand.Root, "design", "digest")); !os.IsNotExist(err) {
				t.Errorf("a decision wrote a digest entry: %v", err)
			}
		})
	}
	t.Run("says so in words", func(t *testing.T) {
		out, errOut, code := runIn(t, decideProject(t).Root, "thread", "decide", "TH-0002", "--answer", "Daily.", "--verdict", "Once a day.", "--class", "routine", "--reason", "It costs nothing.")
		if code != 0 || out != "TH-0002 is answered (2 entries)\n" {
			t.Errorf("%d %q %s", code, out, errOut)
		}
	})
}

// S-1136 criterion 4: flai thread decide and thread_decide refuse every
// session but the one flai serve started as the delegate, whatever it names
// itself, before they read the thread, and write nothing. The operator's own
// is told how the operator answers, and an agent's to ask or recommend.
func TestThreadDecideRefusesEverySessionButTheDelegates(t *testing.T) {
	const operators, agents = "flai thread confirm TH-0001", "recommend an answer with flai thread reply TH-0001 --recommend"
	served := func(more ...string) map[string]string {
		env := map[string]string{guard.StartedByEnv: guard.StartedByServe}
		for i := 0; i < len(more); i += 2 {
			env[more[i]] = more[i+1]
		}
		return env
	}
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{"the operator's own", nil, operators},
		{"one by hand that names itself delegate", map[string]string{"FLAI_AGENT": "delegate"}, operators},
		{"a story's agent", served("FLAI_STORY", "S-0001", "FLAI_AGENT", "agent-S-0001"), agents},
		{"a story's agent's sub-agent that names itself delegate", served("FLAI_STORY", "S-0001", "FLAI_AGENT", "delegate"), agents},
		{"flai serve's mark alone", served("FLAI_AGENT", "delegate"), agents},
		{"the delegate's role alone", map[string]string{"FLAI_ROLE": guard.RoleDecide, "FLAI_AGENT": "delegate"}, agents},
		{"the delegate's role and another mark", map[string]string{"FLAI_ROLE": guard.RoleDecide, guard.StartedByEnv: "me"}, agents},
	}
	for _, role := range []string{guard.RolePlan, guard.RoleOrchestrate, guard.RoleAnalyze, guard.RoleCurate, guard.RoleMerge, guard.RoleAssist, "triage"} {
		cases = append(cases, struct {
			name string
			env  map[string]string
			want string
		}{"the role " + role, served("FLAI_ROLE", role, "FLAI_AGENT", "delegate"), agents})
	}
	repo := decideProject(t)
	before := wipOf(t, repo)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sessionOf(t, c.env)
			for _, id := range []string{"TH-0001", "TH-0099"} {
				want := strings.ReplaceAll(c.want, "TH-0001", id)
				_, errOut, code := runIn(t, repo.Root, "thread", "decide", id, "--confirm", "--verdict", "Yes.", "--class", "routine", "--reason", "It fits.")
				_, failed := decideTool(t, repo, 2, map[string]any{"id": id, "confirm": true, "verdict": "Yes.", "classes": []string{"routine"}, "reason": "It fits."})
				if code != 1 || !strings.Contains(errOut, "only the delegate, in a session flai serve started as it") || !strings.Contains(errOut, want) {
					t.Errorf("flai thread decide %s: %d %s", id, code, errOut)
				}
				if !strings.Contains(failed, "only the delegate, in a session flai serve started as it") || !strings.Contains(failed, want) {
					t.Errorf("thread_decide %s: %s", id, failed)
				}
			}
			// what the command needs is not asked of a session that may not decide
			if _, errOut, code := runIn(t, repo.Root, "thread", "decide", "TH-0001"); code != 1 || !strings.Contains(errOut, c.want) {
				t.Errorf("flai thread decide with no flags: %d %s", code, errOut)
			}
		})
	}
	if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused session wrote:\n%v\n%v", before, after)
	}
}

// S-1136 criteria 1 and 5 to 7: what the delegate itself may not write is
// refused alike by the command and the tool, and nothing is written.
func TestThreadDecideRefusesWhatItCannotRecord(t *testing.T) {
	sessionOf(t, theDelegate)
	given := func(change map[string]any) map[string]any {
		in := map[string]any{"id": "TH-0001", "answer": "The CLI.", "verdict": "The CLI first.", "classes": []string{"scope"}, "reason": "The plan says so."}
		for k, v := range change {
			in[k] = v
		}
		return in
	}
	for _, c := range []struct {
		name     string
		in       map[string]any
		manifest string
		want     string
	}{
		{"neither form", given(map[string]any{"answer": ""}), "", "it has no choice"},
		{"both forms", given(map[string]any{"confirm": true}), "", "do one of the two"},
		{"no such thread", given(map[string]any{"id": "TH-0099"}), "", "TH-0099"},
		{"nothing to confirm", given(map[string]any{"id": "TH-0002", "confirm": true, "answer": ""}), "", "no recommendation to confirm"},
		{"no verdict", given(map[string]any{"verdict": " "}), "", "it has no verdict"},
		{"no reason", given(map[string]any{"reason": " "}), "", "it has no reason"},
		{"no class", given(map[string]any{"classes": []string{}}), "", "names no class"},
		{"a class that is none", given(map[string]any{"classes": []string{"money"}}), "", "is no class of decision"},
		{"a source that is not there", given(map[string]any{"source": "design/system/nope.md"}), "", "design/system/nope.md does not exist"},
		{"a heading that is not there", given(map[string]any{"source": "design/system/plan.md#Nope"}), "", "is not in design/system/plan.md"},
		{"a source with no file", given(map[string]any{"source": "#Shape"}), "", "names no file"},
		{"a source with a secret and no file", given(map[string]any{"source": "#AKIA" + "IOSFODNN7EXAMPLE"}), "", "names no file"},
		{"a secret", given(map[string]any{"reason": "The key is AKIA" + "IOSFODNN7EXAMPLE."}), "", threads.RuleSecret},
		{"a class that is off", given(nil), decideManifest + "roles:\n  delegate:\n    permissions:\n      scope: false\n", "roles.delegate.permissions.scope is not on"},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := decideProject(t)
			if c.manifest != "" {
				writeIn(t, repo.Root, "system-flow.yaml", c.manifest)
			}
			before := wipOf(t, repo)
			args := []string{"thread", "decide", c.in["id"].(string)}
			for _, flag := range []string{"answer", "verdict", "reason", "source"} {
				if v, ok := c.in[flag].(string); ok && v != "" {
					args = append(args, "--"+flag, v)
				}
			}
			for _, class := range c.in["classes"].([]string) {
				args = append(args, "--class", class)
			}
			if c.in["confirm"] == true {
				args = append(args, "--confirm")
			}
			if out, errOut, code := runInAt(t, repo.Root, answerAt(2), append([]string{"--json"}, args...)...); code != 1 || out != "" || !strings.Contains(errOut, c.want) {
				t.Errorf("flai %v: %d %q %s, want it refused with %q", args, code, out, errOut, c.want)
			}
			if _, failed := decideTool(t, repo, 2, c.in); !strings.Contains(failed, c.want) {
				t.Errorf("thread_decide: %q, want it refused with %q", failed, c.want)
			}
			if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
				t.Errorf("a refused decision wrote:\n%v\n%v", before, after)
			}
		})
	}
}

// S-1136 criterion 4, ADR-0348: over HTTP no name makes a caller the
// delegate. One that holds the project's token and names itself delegate, and
// a story's agent with its run's credential, are refused, and nothing is
// written.
func TestThreadDecideOverHTTPTakesNoNameForTheDelegate(t *testing.T) {
	t.Parallel()
	lab := newJudgedLab(t)
	before := lab.wip()
	for who, bearer := range map[string]string{"the project token's caller": "token", "a story's agent": "flai-run-agent-S-0001"} {
		cs, err := mcpHTTPClient(lab.ctx, lab.url, bearer, "delegate")
		if err != nil {
			t.Fatalf("connect as %s: %v", who, err)
		}
		got := mcpAnswer(lab.ctx, t, cs, mcp.CallToolParams{Name: "thread_decide", Arguments: map[string]any{"id": lab.thread, "answer": "This one.", "verdict": "This one.", "classes": []string{"routine"}, "reason": "It fits."}})
		_ = cs.Close()
		// a run is judged by flai guard's rule before the tool refuses it
		if !strings.Contains(got, "error: only the delegate, in a session flai serve started as it") && !strings.Contains(got, "error: the story's agent cannot call thread_decide: only the delegate decides a thread") {
			t.Errorf("%s that names itself delegate: %s", who, got)
		}
	}
	if after := lab.wip(); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused caller wrote:\n%v\n%v", before, after)
	}
}

// ADR-0433 §5: a server over HTTP that was itself started in the delegate's
// environment makes no caller the delegate by it: the role comes from the
// run's credential alone.
func TestThreadDecideOverHTTPTakesNoRoleFromTheServer(t *testing.T) {
	t.Setenv("FLAI_ROLE", "decide")
	t.Setenv("FLAI_STARTED_BY", "flai-serve")
	lab := newJudgedLab(t)
	before := lab.wip()
	for _, who := range []string{"operator", "agent-S-0001", "triager"} {
		got := lab.call(who, "thread_decide", map[string]any{"id": lab.thread, "answer": "This one.", "verdict": "This one.", "classes": []string{"routine"}, "reason": "It fits."})
		if !strings.HasPrefix(got, "error: ") || strings.Contains(got, "the operator wrote on") {
			t.Errorf("%s: %s", who, got)
		}
	}
	if after := lab.wip(); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused caller wrote:\n%v\n%v", before, after)
	}
}
