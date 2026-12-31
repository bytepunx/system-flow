package actions

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestAnActionRoundTripsThroughJSON(t *testing.T) {
	for _, a := range append(Examples(), Action{Method: "item.move", Params: map[string]any{"id": "S-0002", "to": "review"}, Label: "Move to review", Follow: Follow{Kind: FollowAnswer}, Confirm: "Move S-0002 to review?"}) {
		raw, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		var back Action
		if err := json.Unmarshal(raw, &back); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(a, back) {
			t.Errorf("%s came back as %+v, want %+v", raw, back, a)
		}
	}
}

func TestAnActionHasTheKeysADR0402Names(t *testing.T) {
	raw, err := json.Marshal(RebaseAndResolve("S-0123"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"method":"accept.resolve","params":{"id":"S-0123"},"label":"Rebase and resolve","follow":{"kind":"resolve","story":"S-0123"}}`
	if string(raw) != want {
		t.Errorf("Rebase and resolve is\n%s\nwant\n%s", raw, want)
	}
	if strings.Contains(string(raw), "confirm") {
		t.Errorf("an action with no question carries confirm: %s", raw)
	}
	with, _ := json.Marshal(Action{Method: "accept.run", Label: "Accept", Follow: Follow{Kind: FollowRun}, Confirm: "Accept S-0123?"})
	var keys map[string]any
	_ = json.Unmarshal(with, &keys)
	for _, k := range []string{"method", "params", "label", "follow", "confirm"} {
		if _, ok := keys[k]; !ok {
			t.Errorf("%s lacks %s", with, k)
		}
	}
	if _, ok := keys["host_action"]; ok {
		t.Errorf("a written action names its host action, which the host API adds when it serves it: %s", with)
	}
}

func TestEveryExampleFollowsAKindOfTheVocabulary(t *testing.T) {
	if len(FollowKinds) != 12 {
		t.Errorf("ADR-0402 § 5 names 12 follow kinds, the package %d", len(FollowKinds))
	}
	for _, a := range Examples() {
		if !slices.Contains(FollowKinds, a.Follow.Kind) {
			t.Errorf("%s follows %q, not a kind of ADR-0402 § 5", a.Method, a.Follow.Kind)
		}
		if a.Label == "" || a.Method == "" {
			t.Errorf("%+v has no label or no method", a)
		}
		if _, ok := a.Params["request_id"]; ok {
			t.Errorf("%s carries request_id, which the dashboard adds", a.Method)
		}
		if _, ok := a.Params["project"]; ok {
			t.Errorf("%s carries project, which the dashboard adds", a.Method)
		}
	}
}

// gives fails t when a constructor's action got is not want. Each constructor
// is held to its method, params, label, follow, and question in a test of its
// own, so that a new one changes no line another story's is on (ADR-0422).
func gives(t *testing.T, got, want Action) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestRebaseAndResolve(t *testing.T) {
	gives(t, RebaseAndResolve("S-0123"), Action{Method: "accept.resolve", Params: map[string]any{"id": "S-0123"}, Label: "Rebase and resolve", Follow: Follow{Kind: FollowResolve, Story: "S-0123"}})
}

func TestDeploy(t *testing.T) {
	gives(t, Deploy("S-0123"), Action{Method: "kluster.deploy", Params: map[string]any{"story": "S-0123"}, Label: "Deploy S-0123", Follow: Follow{Kind: FollowKluster, Story: "S-0123"}})
}

func TestRunChecks(t *testing.T) {
	gives(t, RunChecks("S-0123"), Action{Method: "checks.run", Params: map[string]any{"id": "S-0123"}, Label: "Run the checks", Follow: Follow{Kind: FollowChecks, Story: "S-0123"}})
}

func TestStartCluster(t *testing.T) {
	gives(t, StartCluster(), Action{Method: "kluster.up", Params: map[string]any{}, Label: "Start the cluster", Follow: Follow{Kind: FollowKluster}})
}

func TestTearDown(t *testing.T) {
	gives(t, TearDown("S-0123"), Action{Method: "kluster.teardown", Params: map[string]any{"story": "S-0123"}, Label: "Tear down S-0123's namespace", Follow: Follow{Kind: FollowKluster, Story: "S-0123"}, Confirm: "Tear down S-0123's namespace and the deployment in it?"})
}

func TestPromote(t *testing.T) {
	gives(t, Promote(), Action{Method: "kluster.promote", Params: map[string]any{}, Label: "Promote main", Follow: Follow{Kind: FollowKluster}, Confirm: "Deploy main's head into the default namespace, replacing what runs there?"})
}

func TestRunTier(t *testing.T) {
	gives(t, RunTier("gateway"), Action{Method: "test.run", Params: map[string]any{"tier": "gateway"}, Label: "Run the tier", Follow: Follow{Kind: FollowRun}})
}

func TestMakeImages(t *testing.T) {
	gives(t, MakeImages(), Action{Method: "images.ensure", Params: map[string]any{}, Label: "Make the image", Follow: Follow{Kind: FollowImage}})
}

func TestUpgradeFlai(t *testing.T) {
	gives(t, UpgradeFlai("1.2.3"), Action{Method: "host.upgrade", Params: map[string]any{"version": "1.2.3"}, Label: "Upgrade flai", Follow: Follow{Kind: FollowUpgrade}, Confirm: "Upgrade flai on the host to 1.2.3? flai restarts, and the dashboard reconnects once it is back."})
	gives(t, UpgradeFlai("v1.2.3"), Action{Method: "host.upgrade", Params: map[string]any{"version": "1.2.3"}, Label: "Upgrade flai", Follow: Follow{Kind: FollowUpgrade}, Confirm: "Upgrade flai on the host to 1.2.3? flai restarts, and the dashboard reconnects once it is back."})
}

func TestTurnOn(t *testing.T) {
	gives(t, TurnOn("kluster"), Action{Method: "settings.action", Params: map[string]any{"action": "kluster", "on": true}, Label: "Turn on kluster", Follow: Follow{Kind: FollowAnswer}})
}

func TestClearHold(t *testing.T) {
	gives(t, ClearHold("claude-code meclod"), Action{Method: "budget.clear", Params: map[string]any{"provider": "claude-code meclod"}, Label: "Clear the hold", Follow: Follow{Kind: FollowAnswer}})
}

func TestResumeQueue(t *testing.T) {
	gives(t, ResumeQueue(), Action{Method: "queue.hold", Params: map[string]any{"held": false}, Label: "Resume the queue", Follow: Follow{Kind: FollowQueue}})
}

func TestEnqueue(t *testing.T) {
	gives(t, Enqueue("S-0123"), Action{Method: "queue.add", Params: map[string]any{"id": "S-0123"}, Label: "Enqueue S-0123", Follow: Follow{Kind: FollowQueue, Story: "S-0123"}})
}

func TestPublish(t *testing.T) {
	gives(t, Publish(), Action{Method: "publish.run", Params: map[string]any{}, Label: "Publish", Follow: Follow{Kind: FollowRun}, Confirm: "Publish everything accepted and not yet released? flai tags the release and pushes it to the remote."})
}

func TestAccept(t *testing.T) {
	gives(t, Accept("S-0123"), Action{Method: "accept.run", Params: map[string]any{"id": "S-0123"}, Label: "Accept", Follow: Follow{Kind: FollowRun}, Confirm: "Accept S-0123? Its work merges into main and the story is archived."})
}

func TestStartStory(t *testing.T) {
	gives(t, StartStory("S-0123"), Action{Method: "story.start", Params: map[string]any{"story": "S-0123"}, Label: "Start the story", Follow: Follow{Kind: FollowAgent, Story: "S-0123"}})
}

func TestCloseOut(t *testing.T) {
	gives(t, CloseOut("S-0123"), Action{Method: "verify.run", Params: map[string]any{"id": "S-0123"}, Label: "Close out again", Follow: Follow{Kind: FollowCloseOut, Story: "S-0123"}})
}

func TestOpenNarrative(t *testing.T) {
	gives(t, OpenNarrative("S-0123"), Action{Method: "stream.open", Params: map[string]any{"id": "S-0123"}, Label: "Open the narrative", Follow: Follow{Kind: FollowAnswer}})
}

func TestStartTemplateUpgrade(t *testing.T) {
	gives(t, StartTemplateUpgrade(), Action{Method: "upgrade.start", Params: map[string]any{}, Label: "Start the template upgrade", Follow: Follow{Kind: FollowTemplateUpgrade}})
}

func TestStartMCP(t *testing.T) {
	gives(t, StartMCP(), Action{Method: "host.process", Params: map[string]any{"process": "mcp", "action": "start"}, Label: "Start the MCP server", Follow: Follow{Kind: FollowRun}})
}

func TestCurate(t *testing.T) {
	gives(t, Curate(), Action{Method: "curate.run", Params: map[string]any{}, Label: "Curate now", Follow: Follow{Kind: FollowAgent}})
}

func TestPlan(t *testing.T) {
	gives(t, Plan("E-0042"), Action{Method: "plan.run", Params: map[string]any{"id": "E-0042"}, Label: "Plan E-0042", Follow: Follow{Kind: FollowAgent}})
}

func TestAnalyze(t *testing.T) {
	gives(t, Analyze("risk"), Action{Method: "analyze.run", Params: map[string]any{"focus": "risk"}, Label: "Analyze now", Follow: Follow{Kind: FollowAgent}})
	gives(t, Analyze(""), Action{Method: "analyze.run", Params: map[string]any{}, Label: "Analyze now", Follow: Follow{Kind: FollowAgent}})
}

func TestStartOrchestrator(t *testing.T) {
	gives(t, StartOrchestrator(), Action{Method: "orchestrate.start", Params: map[string]any{}, Label: "Start the orchestrator", Follow: Follow{Kind: FollowAgent}})
}

func TestChecksMove(t *testing.T) {
	gives(t, ChecksMove("/home/me/git/blog"), Action{Method: "settings.checks_move", Params: map[string]any{"to": []any{"/home/me/git/blog"}}, Label: "Move the checks", Follow: Follow{Kind: FollowAnswer}})
}

func TestSetChangesAside(t *testing.T) {
	gives(t, SetChangesAside(HoldDirtyMain, "S-0123", []string{"cli/feature.go", "docs/it's here.md"}), Action{Method: "main.stash", Params: map[string]any{"paths": []any{"cli/feature.go", "docs/it's here.md"}, "hold": "dirty_main", "story": "S-0123"}, Label: "Set the changes aside", Follow: Follow{Kind: FollowRun}, Confirm: "Set aside the main checkout's uncommitted changes to cli/feature.go, docs/it's here.md in a stash named for this hold? They stay in the stash until you restore them."})
	gives(t, SetChangesAside(HoldPreflight, "", []string{"design/a.md"}), Action{Method: "main.stash", Params: map[string]any{"paths": []any{"design/a.md"}, "hold": "preflight"}, Label: "Set the changes aside", Follow: Follow{Kind: FollowRun}, Confirm: "Set aside the main checkout's uncommitted changes to design/a.md in a stash named for this hold? They stay in the stash until you restore them."})
}

func TestTakeRemote(t *testing.T) {
	gives(t, TakeRemote(), Action{Method: "main.update", Params: map[string]any{}, Label: "Take the remote's commits", Follow: Follow{Kind: FollowRun}, Confirm: "Take the remote's commits and release tags into main? flai merges them, and changes nothing when they conflict or would overwrite uncommitted files."})
}

func TestRestoreStash(t *testing.T) {
	gives(t, RestoreStash("flai: preflight hold at 2026-12-25T00:20:00Z", "0a1b2c3d"), Action{Method: "main.restore", Params: map[string]any{"commit": "0a1b2c3d"}, Label: "Restore the changes", Follow: Follow{Kind: FollowRun}, Confirm: "Restore the changes of the stash flai: preflight hold at 2026-12-25T00:20:00Z into the main checkout? The stash is kept, and nothing is changed when they conflict with what is there."})
}

func TestBackOnMain(t *testing.T) {
	gives(t, BackOnMain(TakeCommits, "template-upgrade", "main", 1, true), Action{Method: "main.switch", Params: map[string]any{"commits": "take"}, Label: "Take them to main", Follow: Follow{Kind: FollowRun}, Confirm: "Bring main to the commit of template-upgrade that it lacks, and put the main checkout on main? The branch is kept, and so are uncommitted files."})
	gives(t, BackOnMain(LeaveCommits, "template-upgrade", "main", 2, true), Action{Method: "main.switch", Params: map[string]any{"commits": "leave"}, Label: "Leave them on the branch", Follow: Follow{Kind: FollowRun}, Confirm: "Put the main checkout on main without the 2 commits of template-upgrade that it lacks? They stay on the branch, and uncommitted files are kept. They change files under wip, so the board goes back to what main holds."})
	gives(t, BackOnMain(LeaveCommits, "spike", "trunk", 2, false), Action{Method: "main.switch", Params: map[string]any{"commits": "leave"}, Label: "Leave them on the branch", Follow: Follow{Kind: FollowRun}, Confirm: "Put the main checkout on trunk without the 2 commits of spike that it lacks? They stay on the branch, and uncommitted files are kept."})
	gives(t, BackOnMain(TakeCommits, "", "main", 2, false), Action{Method: "main.switch", Params: map[string]any{"commits": "take"}, Label: "Take them to main", Follow: Follow{Kind: FollowRun}, Confirm: "Bring main to the 2 commits checked out on no branch that it lacks, and put the main checkout on main? Uncommitted files are kept."})
	gives(t, BackOnMain(LeaveCommits, "", "main", 1, false), Action{Method: "main.switch", Params: map[string]any{"commits": "leave"}, Label: "Leave them where they are", Follow: Follow{Kind: FollowRun}, Confirm: "Put the main checkout on main without the commit checked out on no branch that it lacks? A branch or a tag holds them, and uncommitted files are kept."})
	gives(t, BackOnMain("", "", "main", 0, false), Action{Method: "main.switch", Params: map[string]any{}, Label: "Go back on main", Follow: Follow{Kind: FollowRun}, Confirm: "Put the main checkout, on no branch, back on main? main has all its commits, and uncommitted files are kept."})
}

func TestDeleteOriginBranch(t *testing.T) {
	gives(t, DeleteOriginBranch("S-0123", "0a1b2c3d"), Action{Method: "forge.branch_delete", Params: map[string]any{"id": "S-0123", "commit": "0a1b2c3d"}, Label: "Delete the branch on origin", Follow: Follow{Kind: FollowRun}, Confirm: "Delete story/S-0123 on origin, at the commit 0a1b2c3d? Commits that no other branch has go with it. A branch that someone pushed to since is kept."})
}

func TestChecksClear(t *testing.T) {
	gives(t, ChecksClear(), Action{Method: "settings.checks_clear", Params: map[string]any{}, Label: "Clear the checks", Follow: Follow{Kind: FollowAnswer}, Confirm: "Clear the host-wide checks? The list and its timeout are removed for good and moved into no project."})
}

func TestPushStory(t *testing.T) {
	gives(t, PushStory("S-0123"), Action{Method: "forge.push", Params: map[string]any{"id": "S-0123"}, Label: "Push to the forge", Follow: Follow{Kind: FollowRun}})
}

// exampleFaults names each constructor of files, an exported function that
// returns an Action, that gives no example or more than one: in a call of
// example, or, for an action only a refusal carries, in a function whose name
// ends in RefusalExamples.
func exampleFaults(files []*ast.File) []string {
	var constructors []string
	given := map[string]int{}
	count := func(n ast.Node) {
		ast.Inspect(n, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok {
				if name, ok := call.Fun.(*ast.Ident); ok {
					given[name.Name]++
				}
			}
			return true
		})
	}
	for _, f := range files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			if r := fn.Type.Results; fn.Name.IsExported() && r != nil && len(r.List) == 1 {
				if result, ok := r.List[0].Type.(*ast.Ident); ok && result.Name == "Action" {
					constructors = append(constructors, fn.Name.Name)
				}
			}
			if strings.HasSuffix(fn.Name.Name, "RefusalExamples") {
				count(fn.Body)
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				if name, ok := call.Fun.(*ast.Ident); !ok || name.Name != "example" {
					return true
				}
				for _, arg := range call.Args {
					count(arg)
				}
				return false
			})
		}
	}
	var faults []string
	for _, name := range constructors {
		switch n := given[name]; {
		case n == 0:
			faults = append(faults, name+" gives no example: call example with one of its actions in an init beside it")
		case n > 1:
			faults = append(faults, fmt.Sprintf("%s gives %d examples, not one", name, n))
		}
	}
	return faults
}

func parsed(t *testing.T, name string, src any) *ast.File {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func TestExamplesHoldOneActionOfEachConstructor(t *testing.T) {
	paths, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, path := range paths {
		if !strings.HasSuffix(path, "_test.go") {
			files = append(files, parsed(t, path, nil))
		}
	}
	if len(files) == 0 {
		t.Fatal("no source of the package was found")
	}
	for _, fault := range exampleFaults(files) {
		t.Error(fault)
	}
}

func TestExampleFaultsNameTheConstructor(t *testing.T) {
	const src = `package actions

func Once() Action { return Action{} }

func init() { example(Once()) }

func Refused() Action { return Action{} }

func madeRefusalExamples() []Action { return []Action{Refused()} }

func Never() Action { return Action{} }

func Twice(story string) Action { return Action{} }

func init() { example(Twice("S-0001")) }

func init() { example(Twice("S-0002")) }

func Several() []Action { return []Action{Never()} }

func helper() Action { return Never() }
`
	want := []string{
		"Never gives no example: call example with one of its actions in an init beside it",
		"Twice gives 2 examples, not one",
	}
	if got := exampleFaults([]*ast.File{parsed(t, "made.go", src)}); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
