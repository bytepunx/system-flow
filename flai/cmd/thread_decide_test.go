package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/bytepunx/system-flow/flai/internal/config"
	"github.com/bytepunx/system-flow/flai/internal/guard"
	"github.com/bytepunx/system-flow/flai/internal/mcpserver"
	"github.com/bytepunx/system-flow/flai/internal/preferences"
	"github.com/bytepunx/system-flow/flai/internal/threads"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// decideManifest is the manifest of a decideProject, whose operator is alex,
// for a case to add to.
const decideManifest = "version: 1\nname: t\nkey: t\nowner: alex\nlayout:\n  design: design\n  docs: docs\n  wip: wip\n"

// decideProject is a project with a story in progress whose agent asked on
// TH-0001, where the orchestrator recommended an answer, and on TH-0002,
// where nobody answered yet. Every one is the same, so that what the command
// writes in one can be compared with what the tool writes in another. The
// delegate host action is on.
func decideProject(t *testing.T) *workitem.Repo {
	t.Helper()
	actionsOn(t, config.AllProjects, "delegate")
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
	return threadTool(t, repo, m, "thread_decide", args)
}

// threadTool calls the tool name as decideTool does thread_decide.
func threadTool(t *testing.T, repo *workitem.Repo, m int, name string, args map[string]any) (out map[string]any, failed string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	ct, st := mcp.NewInMemoryTransports()
	opt := mcpserver.Options{Repo: repo, Agent: mcpAgent(""), Version: "test", Now: func() time.Time { return answerAt(m) }, HostAction: (&app{configPath: configOf(t)}).hostActionOn}.WithSession(mcpserver.SessionFromEnv())
	if _, err := mcpserver.New(opt).Connect(ctx, st, nil); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "delegate", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cs.Close() }()
	got := mcpAnswer(ctx, t, cs, mcp.CallToolParams{Name: name, Arguments: args})
	if why, refused := strings.CutPrefix(got, "error: "); refused {
		return nil, why
	}
	if err := json.Unmarshal([]byte(got), &out); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, got)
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

// ADR-0433 § 11: a decision that breaks the rules for a summary is refused with
// every rule it breaks, in the same words by flai thread decide and by
// thread_decide, and nothing is written. The same call with the text shortened
// is taken.
func TestThreadDecideRefusesASummaryThatBreaksARule(t *testing.T) {
	sessionOf(t, theDelegate)
	words := func(n int) string { return strings.TrimSuffix(strings.Repeat("word ", n), " ") }
	const long, named, reason = "the verdict has 26 words, 1 over the limit of 25", "the verdict names S-0001: say in words what it is, and leave the ID to the reason or the source", "the reason has 121 words, 1 over the limit of 120"
	for _, form := range []struct {
		name string
		in   map[string]any
	}{
		{"an answer", map[string]any{"id": "TH-0001", "answer": "The CLI.", "classes": []string{"scope"}}},
		{"a confirmation", map[string]any{"id": "TH-0001", "confirm": true, "classes": []string{"scope"}}},
		{"an act", map[string]any{"id": "TH-0002", "answer": "Buy it.", "classes": []string{"spend"}, "act": "Order it."}},
	} {
		for _, c := range []struct {
			name            string
			verdict, reason string
			source          string
			want            []string
		}{
			{"no verdict", "", "It fits.", "", []string{"it has no verdict"}},
			{"a long verdict", words(26), "It fits.", "", []string{long}},
			{"an ID", "Build S-0001 first.", "It fits.", "", []string{named}},
			{"a long reason", "The CLI first.", words(121), "", []string{reason}},
			{"no reason", "The CLI first.", "", "", []string{"it has no reason"}},
			{"two rules", "Build S-0001 first.", words(121), "", []string{"it breaks 2 of the rules for a summary:", named, reason}},
			{"no source either", words(26), "It fits.", "design/system/nope.md", []string{long}},
		} {
			t.Run(form.name+", "+c.name, func(t *testing.T) {
				repo := decideProject(t)
				before := wipOf(t, repo)
				in := maps.Clone(form.in)
				in["verdict"], in["reason"] = c.verdict, c.reason
				if c.source != "" {
					in["source"] = c.source
				}
				out, errOut, code := runInAt(t, repo.Root, answerAt(2), decideArgs(in)...)
				_, failed := decideTool(t, repo, 2, in)
				if code != 1 || out != "" || failed == "" {
					t.Fatalf("it is taken: %d %q, and by the tool %q", code, out, failed)
				}
				for _, want := range c.want {
					if !strings.Contains(errOut, want) || !strings.Contains(failed, want) {
						t.Errorf("refused with %q and by the tool with %q, want %q", errOut, failed, want)
					}
				}
				if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
					t.Errorf("a refused decision wrote:\n%v\n%v", before, after)
				}

				in["verdict"], in["reason"] = "The CLI first.", "It fits."
				delete(in, "source")
				if out, errOut, code := runInAt(t, repo.Root, answerAt(3), decideArgs(in)...); code != 0 {
					t.Errorf("the shortened decision is refused: %d %s%s", code, out, errOut)
				}
				if _, failed := decideTool(t, decideProject(t), 3, in); failed != "" {
					t.Errorf("the shortened decision is refused by the tool: %s", failed)
				}
			})
		}
	}
}

// A project whose own role file says nothing of summaries still has its
// delegate, and a summary that breaks a rule is refused there all the same.
func TestThreadDecideHoldsARoleFileWithoutTheSummaryRulesToThem(t *testing.T) {
	sessionOf(t, theDelegate)
	repo := decideProject(t)
	before, after, _ := strings.Cut(baselineDelegate(t), "### Summing up a decision\n")
	_, after, found := strings.Cut(after, "\n## ")
	if !found {
		t.Fatal("the baseline has no section on summing up a decision")
	}
	writeIn(t, repo.Root, "design/workflows/roles/delegate.md", before+"## "+after)
	out, errOut, code := runIn(t, repo.Root, "role", "definition", "delegate")
	if code != 0 || strings.Contains(out, "Leave out how you got there") || !strings.Contains(out, "thread_decide") {
		t.Errorf("the project's own file gives no definition: %d %s%s", code, out, errOut)
	}
	_, errOut, code = runInAt(t, repo.Root, answerAt(2), "thread", "decide", "TH-0001", "--confirm", "--class", "scope", "--verdict", "As S-0001 says.", "--reason", "It fits.")
	if code != 1 || !strings.Contains(errOut, "the verdict names S-0001") {
		t.Errorf("a summary that breaks a rule is taken: %d %s", code, errOut)
	}
}

// The limits are in the help of the two flags, as the threads package has them.
func TestThreadDecideHelpGivesTheSummaryLimits(t *testing.T) {
	out, _, _ := runIn(t, t.TempDir(), "thread", "decide", "--help")
	out = strings.Join(strings.Fields(out), " ")
	for _, want := range []string{
		fmt.Sprintf("in one line of at most %d words and with no ID in it", threads.VerdictWords),
		fmt.Sprintf("why this and not another option, in at most %d words", threads.ReasonWords),
		threads.RuleSummary,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("the help lacks %q:\n%s", want, out)
		}
	}
}

// leaveManifest is decideManifest with the classes off whose threads the
// delegate leaves in these tests.
const leaveManifest = decideManifest + "roles:\n  delegate:\n    permissions:\n      host: false\n      waivers: false\n      protected_paths: false\n"

// leaveProject is a decideProject with classes off, and three threads more:
// TH-0003, marked for the operator alone, TH-0004, a permission prompt, and
// TH-0005, which asks for a waiver.
func leaveProject(t *testing.T) *workitem.Repo {
	t.Helper()
	repo := decideProject(t)
	writeIn(t, repo.Root, "system-flow.yaml", leaveManifest)
	story, err := repo.Get("S-0001")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(story.Path, []byte(strings.Replace(read(t, story.Path), "## Acceptance criteria\n", "## Acceptance criteria\n\n- [ ] it is small\n", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, opt := range []threads.NewOptions{
		{Title: "A second host", Text: "Buy a second host?", OperatorOnly: true},
		{Title: "Allow Write .mcp.json?", Text: "agent-S-0001 asks to Write `.mcp.json`"},
		{Title: "Waive it", Text: "No button can carry it.", AskWaiver: []int{1}},
	} {
		opt.On, opt.Author, opt.Now = "S-0001", "agent-S-0001", answerAt(1)
		if _, err := threads.New(repo, opt); err != nil {
			t.Fatal(err)
		}
	}
	if err := threads.MirrorNarrative(repo, "S-0001"); err != nil {
		t.Fatal(err)
	}
	return repo
}

// decideArgs is the command line that gives flai thread decide what in gives
// thread_decide.
func decideArgs(in map[string]any) []string {
	args := []string{"thread", "decide", in["id"].(string)}
	for _, name := range []string{"confirm", "answer", "verdict", "classes", "passed_over", "reason", "source", "act", "no_act", "needs_credential", "leave", "allow", "deny", "waive", "accept", "commit"} {
		flag := "--" + strings.ReplaceAll(name, "_", "-")
		switch v := in[name].(type) {
		case bool:
			args = append(args, flag)
		case string:
			args = append(args, flag, v)
		case []int:
			for _, one := range v {
				args = append(args, flag, strconv.Itoa(one))
			}
		case []string:
			if name == "classes" {
				flag = "--class"
			}
			for _, one := range v {
				args = append(args, flag, one)
			}
		}
	}
	return args
}

// decideAlike gives in to flai thread decide and to thread_decide, each in a
// project of its own, checks that both write the same files and answer with the
// same entries and marks and with no digest entry, and answers the command's
// project, its view, and what flai thread show prints there.
func decideAlike(t *testing.T, in map[string]any) (repo *workitem.Repo, view map[string]any, shown string) {
	t.Helper()
	repo, byTool := leaveProject(t), leaveProject(t)
	_, view = answer(t, repo.Root, 2, decideArgs(in)...)
	out, failed := decideTool(t, byTool, 2, in)
	if failed != "" {
		t.Fatalf("thread_decide: %s", failed)
	}
	if a, b := wipOf(t, repo), wipOf(t, byTool); !reflect.DeepEqual(a, b) {
		t.Errorf("the command and the tool write other files:\n%v\n%v", a, b)
	}
	if !reflect.DeepEqual(view["entries"], out["entry_list"]) {
		t.Errorf("the command and the tool answer with other entries:\n%v\n%v", view, out)
	}
	for _, key := range []string{"status", "left", "needs_credential", "waiting_act"} {
		if !reflect.DeepEqual(view[key], out[key]) {
			t.Errorf("%s is %v by the command and %v by the tool", key, view[key], out[key])
		}
	}
	if _, ok := view["digest"]; ok {
		t.Errorf("the view names a digest entry: %v", view)
	}
	if _, err := os.Stat(filepath.Join(repo.Root, "design", "digest")); !os.IsNotExist(err) {
		t.Errorf("a digest entry is written: %v", err)
	}
	shown, _, _ = runIn(t, repo.Root, "thread", "show", in["id"].(string))
	return repo, view, shown
}

// ADR-0433 §§ 6, 7: the delegate leaves a thread for each reason, by flai
// thread decide and by thread_decide. Both write the same entry and answer
// alike, the thread stays as it was, the narrative lists it as open, and the
// command says that it is left and not that it is answered.
func TestThreadDecideAndItsToolLeaveAThreadAlike(t *testing.T) {
	sessionOf(t, theDelegate)
	for _, c := range []struct {
		name  string
		in    map[string]any
		leave map[string]any
	}{
		{"one that needs a credential", map[string]any{"id": "TH-0002", "needs_credential": "A token that may push images."},
			map[string]any{"kind": "credential", "credential": "A token that may push images."}},
		{"one whose class is off, with a recommendation pending", map[string]any{"id": "TH-0001", "leave": true, "classes": []string{"routine", "host"}, "reason": "It installs a package."},
			map[string]any{"kind": "class", "classes": []any{"host", "routine"}, "reason": "It installs a package."}},
		{"one about the delegate itself", map[string]any{"id": "TH-0002", "leave": true, "reason": "It asks to widen my role file."},
			map[string]any{"kind": "delegate", "reason": "It asks to widen my role file."}},
		{"a permission prompt", map[string]any{"id": "TH-0004", "leave": true},
			map[string]any{"kind": "class", "classes": []any{"protected_paths"}}},
		{"a waiver ask", map[string]any{"id": "TH-0005", "leave": true},
			map[string]any{"kind": "class", "classes": []any{"waivers"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			id := c.in["id"].(string)
			repo, view, shown := decideAlike(t, c.in)
			entries := view["entries"].([]any)
			last := entries[len(entries)-1].(map[string]any)
			if last["author"] != "delegate" || last["decision"] != nil || !reflect.DeepEqual(last["leave"], c.leave) {
				t.Errorf("the entry is %v, want the leave %v", last, c.leave)
			}
			if view["status"] != "open" || !reflect.DeepEqual(view["left"], any(last)) || (view["needs_credential"] == true) != (c.leave["kind"] == "credential") || (view["pending_recommendation"] != nil) != (id == "TH-0001") {
				t.Errorf("the thread does not stand as it was, and left: %v", view)
			}
			if !strings.Contains(shown, "\n2026-09-15T21:02:00Z delegate (left)\nLeft to the operator: ") {
				t.Errorf("flai thread show does not mark the leave:\n%s", shown)
			}
			if n := read(t, repo.NarrativePath("S-0001")); !strings.Contains(n, "- "+id+" (open, ") {
				t.Errorf("the narrative does not list %s as open:\n%s", id, n)
			}
			out, errOut, code := runIn(t, leaveProject(t).Root, decideArgs(c.in)...)
			if want := fmt.Sprintf("%s is left to the operator and stays open (%d entries)\n", id, len(entries)); code != 0 || out != want {
				t.Errorf("%d %q %s, want %q", code, out, errOut, want)
			}
		})
	}
}

// ADR-0433 § 7: a decision names the act it leaves the operator, or says that
// it leaves none, by the command and by the tool alike. One with an act leaves
// the thread open, which flai thread show says beside it until they write.
func TestThreadDecideAndItsToolNameTheOperatorsActAlike(t *testing.T) {
	sessionOf(t, theDelegate)
	const waits = "2026-09-15T21:02:00Z delegate (decision), whose act waits for the operator\nVerdict: Yes.\n"
	given := func(id string, more map[string]any) map[string]any {
		in := map[string]any{"id": id, "verdict": "Yes.", "classes": []string{"spend"}, "reason": "One host is full."}
		for k, v := range more {
			in[k] = v
		}
		return in
	}
	for _, c := range []struct {
		name   string
		in     map[string]any
		status string
		para   string
	}{
		{"an act, on a marked thread", given("TH-0003", map[string]any{"answer": "Buy it.", "act": "Order it in the shop."}), "open", "Act: Order it in the shop."},
		{"an act, beside a confirmation", given("TH-0001", map[string]any{"confirm": true, "act": "Log in once."}), "open", "Act: Log in once."},
		{"no act, on a marked thread", given("TH-0003", map[string]any{"answer": "No.", "no_act": true}), "answered", "No act: nothing is left for the operator to carry out."},
	} {
		t.Run(c.name, func(t *testing.T) {
			id, open := c.in["id"].(string), c.status == "open"
			repo, view, shown := decideAlike(t, c.in)
			if view["status"] != c.status || (view["waiting_act"] != nil) != open {
				t.Errorf("the thread is %v, its act %v, want it %s", view["status"], view["waiting_act"], c.status)
			}
			if !strings.Contains(shown, c.para) || strings.Contains(shown, waits) != open {
				t.Errorf("flai thread show:\n%s", shown)
			}
			out, _, _ := runIn(t, leaveProject(t).Root, decideArgs(c.in)...)
			want := fmt.Sprintf("%s is %s (%d entries)\n", id, c.status, len(view["entries"].([]any)))
			if open {
				want += "  its act waits for the operator, and the agent that asked is not answered until they write on the thread\n"
			}
			if out != want {
				t.Errorf("the command prints %q, want %q", out, want)
			}
			if _, errOut, code := runInAt(t, repo.Root, answerAt(3), "thread", "reply", id, "--by", "alex", "Done."); code != 0 {
				t.Fatal(errOut)
			}
			if shown, _, _ := runIn(t, repo.Root, "thread", "show", id); strings.Contains(shown, "waits for the operator") || !strings.Contains(shown, "delegate (decision)\n") {
				t.Errorf("the act waits after the operator wrote:\n%s", shown)
			}
		})
	}
}

// One call takes one form, and a form says all it needs. The command and the
// tool refuse what does not go together in the same words, each with its own
// names, and nothing is written.
func TestThreadDecideRefusesFormsThatDoNotGoTogether(t *testing.T) {
	sessionOf(t, theDelegate)
	type given = map[string]any
	token := "ghp_" + strings.Repeat("a1B2", 9)
	cases := []struct {
		name string
		in   given
		want string
	}{
		{"both leaves", given{"leave": true, "needs_credential": "A token."}, "--leave and --needs-credential do not go together: give --needs-credential alone when"},
		{"an act and none", given{"answer": "Yes.", "act": "Buy it.", "no_act": true}, "--act and --no-act do not go together: give --act when"},
		{"an act and no decision", given{"act": "Buy it."}, "--act goes with a decision, and this call makes none: give --confirm or --answer with it"},
		{"no act and no decision", given{"no_act": true, "verdict": "Yes."}, "--no-act goes with a decision, and this call makes none: give --confirm or --answer with it"},
		{"an act and an allow", given{"act": "Buy it.", "allow": true}, "--act and --allow do not go together, since an act goes with --confirm or --answer alone: on this thread, say what is the operator's to do in --reason"},
		{"no act and a waiver", given{"no_act": true, "waive": []int{2}}, "--no-act and --waive do not go together"},
		{"a blank act", given{"answer": "Yes.", "act": " "}, "--act is blank: say what only the operator can carry out, or give --no-act when"},
		{"a blank credential", given{"needs_credential": " "}, "--needs-credential is blank: say in words what is needed"},
		{"an empty credential", given{"needs_credential": ""}, "--needs-credential is blank: say in words what is needed"},
		{"an empty credential and a decision", given{"needs_credential": "", "confirm": true}, "--needs-credential and --confirm do not go together"},
		{"a credential and a reason", given{"needs_credential": "A token.", "reason": "It fits."}, "what credential is needed is the whole reason: give it alone"},
		{"a leave that says nothing", given{"leave": true}, "say what credential it needs, name the classes it is of when one is off, or say why it is about the delegate itself"},
		{"a class and no reason", given{"leave": true, "classes": []string{"host"}}, "it has no reason: say why it is of the classes named"},
		{"an unknown class", given{"leave": true, "classes": []string{"money"}, "reason": "It fits."}, "\"money\" is no class of decision: name every one that fits of design, "},
		{"every class on", given{"leave": true, "classes": []string{"scope"}, "reason": "It fits."}, "whose classes, scope, are all on in system-flow.yaml: decide it"},
		{"no such thread", given{"id": "TH-0099", "leave": true, "reason": "It fits."}, "TH-0099"},
		{"a marked thread and no word of an act", given{"id": "TH-0003", "answer": "Buy it.", "verdict": "Yes.", "classes": []string{"spend"}, "reason": "It fits."}, "name the act the decision leaves them, or say that it leaves none"},
		{"a credential itself", given{"needs_credential": token}, threads.RuleSecret},
		{"a credential itself in an act", given{"id": "TH-0003", "answer": "Yes.", "verdict": "Yes.", "classes": []string{"spend"}, "reason": "It fits.", "act": "Set " + token}, threads.RuleSecret},
	}
	for form, value := range map[string]any{"leave": true, "needs_credential": "A token."} {
		for name, v := range map[string]any{"confirm": true, "answer": "Yes.", "verdict": "Yes.", "passed_over": []string{"No."}, "source": "design/system/plan.md", "act": "Buy it.", "no_act": true, "allow": true, "deny": true, "waive": []int{2}, "accept": true, "commit": "4f1c2d9"} {
			a, b := "--"+strings.ReplaceAll(form, "_", "-"), "--"+strings.ReplaceAll(name, "_", "-")
			cases = append(cases, struct {
				name string
				in   given
				want string
			}{form + " and " + name, given{form: value, name: v}, a + " and " + b + " do not go together, since a thread that is left is not decided: give " + a + " without " + b + " to leave it, or decide it without " + a})
		}
	}
	tools := strings.NewReplacer("--needs-credential", "needs_credential", "--passed-over", "passed_over", "--no-act", "no_act", "--", "")
	repo := leaveProject(t)
	before := wipOf(t, repo)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.in["id"] == nil {
				c.in["id"] = "TH-0002"
			}
			out, errOut, code := runInAt(t, repo.Root, answerAt(3), append([]string{"--json"}, decideArgs(c.in)...)...)
			errOut = strings.ReplaceAll(errOut, `\"`, `"`) // the log line is JSON
			_, failed := decideTool(t, repo, 3, c.in)
			if code != 1 || out != "" || !strings.Contains(errOut, c.want) {
				t.Errorf("flai thread decide: %d %q %s, want it refused with %q", code, out, errOut, c.want)
			}
			if want := tools.Replace(c.want); !strings.Contains(failed, want) {
				t.Errorf("thread_decide: %q, want it refused with %q", failed, want)
			}
			if failed == "" || !strings.Contains(tools.Replace(errOut), failed) {
				t.Errorf("the two refuse in other words:\n%s\n%s", errOut, failed)
			}
			if strings.Contains(errOut+failed, token) {
				t.Error("a refusal quotes the credential")
			}
		})
	}
	if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused call wrote:\n%v\n%v", before, after)
	}
}

// ADR-0433 § 5: each form is the delegate's alone. A story's agent, the
// orchestrator, and the operator's own session are refused it before the
// thread or the form is read, and nothing is written.
func TestThreadDecideRefusesEveryFormToOtherSessions(t *testing.T) {
	repo := leaveProject(t)
	before := wipOf(t, repo)
	for who, env := range map[string]map[string]string{
		"a story's agent":  {guard.StartedByEnv: guard.StartedByServe, "FLAI_STORY": "S-0001", "FLAI_AGENT": "agent-S-0001"},
		"the orchestrator": {guard.StartedByEnv: guard.StartedByServe, "FLAI_ROLE": guard.RoleOrchestrate, "FLAI_AGENT": "orchestrator"},
		"the operator":     nil,
	} {
		for form, in := range map[string]map[string]any{
			"needs_credential":       {"id": "TH-0002", "needs_credential": "A token."},
			"a blank credential":     {"id": "TH-0002", "needs_credential": ""},
			"leave with a class":     {"id": "TH-0002", "leave": true, "classes": []string{"host"}, "reason": "It fits."},
			"leave with a reason":    {"id": "TH-0002", "leave": true, "reason": "It is about the delegate."},
			"leave alone":            {"id": "TH-0004", "leave": true},
			"leave on no thread":     {"id": "TH-0099", "leave": true, "reason": "It fits."},
			"a decision with an act": {"id": "TH-0003", "answer": "Yes.", "verdict": "Yes.", "classes": []string{"spend"}, "reason": "It fits.", "act": "Buy it."},
			"a decision with none":   {"id": "TH-0003", "answer": "Yes.", "verdict": "Yes.", "classes": []string{"spend"}, "reason": "It fits.", "no_act": true},
		} {
			t.Run(who+", "+form, func(t *testing.T) {
				sessionOf(t, env)
				const want = "only the delegate, in a session flai serve started as it"
				if _, errOut, code := runIn(t, repo.Root, decideArgs(in)...); code != 1 || !strings.Contains(errOut, want) {
					t.Errorf("flai thread decide: %d %s", code, errOut)
				}
				if _, failed := decideTool(t, repo, 2, in); !strings.Contains(failed, want) {
					t.Errorf("thread_decide: %q", failed)
				}
			})
		}
	}
	if after := wipOf(t, repo); !reflect.DeepEqual(before, after) {
		t.Errorf("a refused session wrote:\n%v\n%v", before, after)
	}
}

// S-1139 criterion 4: flai thread decide and thread_decide cite a preference
// by its number, in any form, as the path and the heading do, and refuse one
// that is struck or unknown.
func TestThreadDecideCitesAPreferenceByItsNumber(t *testing.T) {
	sessionOf(t, theDelegate)
	given := func(source string) map[string]any {
		return map[string]any{"id": "TH-0002", "answer": "Daily.", "verdict": "Daily.", "classes": []string{"routine"}, "reason": "It is strict.", "source": source}
	}
	byCommand := func(repo *workitem.Repo, source string) (string, string, int) {
		return runInAt(t, repo.Root, answerAt(3), "--json", "thread", "decide", "TH-0002", "--answer", "Daily.", "--verdict", "Daily.", "--class", "routine", "--reason", "It is strict.", "--source", source)
	}
	withRecord := func() *workitem.Repo {
		repo := decideProject(t)
		for _, rule := range []string{"Keep a rule strict", "Avoid spend", "Assume it runs hosted"} {
			if _, err := preferences.Add(repo, preferences.AddOptions{Rule: rule, Applies: "always", Threads: []string{"TH-0001"}, Kind: preferences.Stated, Now: answerAt(1)}); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := preferences.Strike(repo, preferences.StrikeOptions{ID: "P-02", By: "alex", Now: answerAt(1)}); err != nil {
			t.Fatal(err)
		}
		return repo
	}
	want := wipOf(t, func() *workitem.Repo {
		repo := withRecord()
		if out, errOut, code := byCommand(repo, "design/system/operator-preferences.md#P-03"); code != 0 {
			t.Fatalf("by path: %d %q %s", code, out, errOut)
		}
		return repo
	}())
	for _, source := range []string{"P-03", "p-3"} {
		repo := withRecord()
		if out, errOut, code := byCommand(repo, source); code != 0 || !reflect.DeepEqual(wipOf(t, repo), want) {
			t.Errorf("flai thread decide --source %s: %d %q %s", source, code, out, errOut)
		}
		repo = withRecord()
		if out, failed := decideTool(t, repo, 3, given(source)); failed != "" || !reflect.DeepEqual(wipOf(t, repo), want) {
			t.Errorf("thread_decide %s: %v %s", source, out, failed)
		}
	}
	for source, why := range map[string]string{"P-02": "P-02 was struck", "P-09": "have no P-09"} {
		repo := withRecord()
		before := wipOf(t, repo)
		if out, errOut, code := byCommand(repo, source); code != 1 || out != "" || !strings.Contains(errOut, why) {
			t.Errorf("flai thread decide --source %s: %d %q %s, want %q", source, code, out, errOut, why)
		}
		if _, failed := decideTool(t, repo, 3, given(source)); !strings.Contains(failed, why) {
			t.Errorf("thread_decide %s: %q, want %q", source, failed, why)
		}
		if !reflect.DeepEqual(wipOf(t, repo), before) {
			t.Errorf("a refused decision citing %s wrote", source)
		}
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

// S-1137 criterion 5, ADR-0433 §7: a run of the delegate's that is under way
// when the operator turns its host action off decides nothing more, by the
// command and by the tool, and may still leave a thread. What cannot be read
// counts as off.
func TestADelegateTurnedOffDecidesNothing(t *testing.T) {
	sessionOf(t, theDelegate)
	for _, c := range []struct {
		name string
		cfg  string
		want string
	}{
		{"turned off", `{"host_actions": {}}`, "the host action delegate is off, so TH-0003 is the operator's to decide"},
		{"a configuration that does not parse", `{`, "cannot tell whether the host action delegate is on, so TH-0003 is not decided"},
	} {
		t.Run(c.name, func(t *testing.T) {
			repo := formsProject(t)
			if err := os.WriteFile(configOf(t), []byte(c.cfg), 0o644); err != nil {
				t.Fatal(err)
			}
			before := wipOf(t, repo)
			for _, d := range []struct {
				args []string
				in   map[string]any
			}{
				{[]string{"TH-0003", "--allow"}, map[string]any{"id": "TH-0003", "allow": true}},
				{[]string{"TH-0004", "--waive", "2"}, map[string]any{"id": "TH-0004", "waive": []int{2}}},
				{[]string{"TH-0001", "--confirm", "--class", "scope"}, map[string]any{"id": "TH-0001", "confirm": true, "classes": []string{"scope"}}},
			} {
				want := strings.ReplaceAll(c.want, "TH-0003", d.args[0])
				args := append([]string{"thread", "decide"}, append(d.args, "--verdict", "Yes.", "--reason", "It fits.")...)
				if _, errOut, code := runInAt(t, repo.Root, answerAt(2), args...); code == 0 || !strings.Contains(errOut, want) {
					t.Errorf("flai %v: %d %s", args, code, errOut)
				}
				d.in["verdict"], d.in["reason"] = "Yes.", "It fits."
				if _, failed := decideTool(t, repo, 2, d.in); !strings.Contains(failed, want) {
					t.Errorf("thread_decide %v: %q", d.in, failed)
				}
			}
			if after := wipOf(t, repo); !reflect.DeepEqual(after, before) {
				t.Error("a refused decision wrote to wip")
			}
			if out, failed := decideTool(t, repo, 2, map[string]any{"id": "TH-0002", "leave": true, "reason": "It is about my own settings."}); failed != "" || out["status"] != "open" {
				t.Errorf("a leave: %v, %q", out, failed)
			}
		})
	}
}
