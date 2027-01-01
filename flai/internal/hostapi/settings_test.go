package hostapi

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytepunx/system-flow/flai/internal/channel"
	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// scheduledReviewer is reviewerRole on no item, started on its own schedule
// too, and declaring the publish permission, its own, and one of the
// orchestrator's, which is not its to name.
var scheduledReviewer = strings.NewReplacer(
	"  - asked\n", "  - asked\n  - {schedule: roles.reviewer.schedule}\n",
	"item: [story]", "item: none",
	"permissions: []", "permissions:\n  - setting: roles.reviewer.permissions.publish\n    tools: [release_publish]\n    commands: [{call: flai release, when: own-thread}]\n  - setting: orchestration.permissions.accept_reviews\n    tools: [verify]",
).Replace(reviewerRole)

// S-0420: a defined role's settings are its agent, the schedule its trigger
// names, and the permissions its file declares as its own, each with its
// value in the manifest and, for a permission, the calls its file lists
// under it; the built-in roles have none here, since their keys are their
// own blocks'.
func TestDefinedRoleSettingsListARolesAgentScheduleAndPermissions(t *testing.T) {
	p := harbour(t)
	dir := filepath.Join(p.Root, "design", "workflows", "roles")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "reviewer.md"), []byte(scheduledReviewer), 0o644); err != nil {
		t.Fatal(err)
	}
	m := manifest.Manifest{Roles: map[string]manifest.RoleSettings{"reviewer": {Schedule: "daily", Permissions: manifest.Permissions{Publish: true}}}}
	got := DefinedRoleSettings(p.Root, m)
	if len(got) != 3 || got[0].Name != roles.Delegate || got[1].Name != roles.Merger || got[2].Name != "reviewer" {
		t.Fatalf("want the baseline delegate and merger, whose agents are roles.<name>.agent, and the reviewer, got %+v", got)
	}
	r := got[2]
	if r.Name != "reviewer" || r.Title != "Reviewer" || r.Action != "review" || r.Path != "design/workflows/roles/reviewer.md" || !strings.HasPrefix(r.Description, "Reviews a story") {
		t.Errorf("the role: %+v", r)
	}
	var keys []string
	for _, s := range r.Settings {
		keys = append(keys, s.Key)
	}
	if want := []string{"roles.reviewer.agent", "roles.reviewer.schedule", "roles.reviewer.permissions.publish"}; !slices.Equal(keys, want) {
		t.Fatalf("keys %v, want %v", keys, want)
	}
	if s := r.Settings[1]; s.Kind != manifest.KindCron || s.Value != "daily" || !s.Set {
		t.Errorf("the schedule: %+v", s)
	}
	pub := r.Settings[2]
	if pub.Kind != manifest.KindBoolean || pub.Value != true || !pub.Set || pub.Default != "false" || pub.Meaning == "" ||
		!slices.Equal(pub.Allows, []string{"release_publish", "flai release when own-thread"}) {
		t.Errorf("the permission: %+v", pub)
	}
	if r.Settings[0].Allows != nil {
		t.Errorf("the agent allows nothing: %+v", r.Settings[0])
	}
	out, err := json.Marshal(pub)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"key":"roles.reviewer.permissions.publish"`, `"kind":"boolean"`, `"value":true`, `"set":true`, `"allows":["release_publish","flai release when own-thread"]`} {
		if !strings.Contains(string(out), want) {
			t.Errorf("JSON %s lacks %s", out, want)
		}
	}
	// the delegate and the merger are the built-in roles whose agent is
	// roles.<name>.agent (ADR-0398 §4, ADR-0433 §1)
	builtin := map[string][]string{}
	for _, r := range DefinedRoleSettings(harbour(t).Root, manifest.Manifest{}) {
		for _, s := range r.Settings {
			builtin[r.Name] = append(builtin[r.Name], s.Key)
		}
	}
	delegates := []string{"roles.delegate.agent", "roles.delegate.schedule", "roles.delegate.after"}
	for _, class := range manifest.DelegateClassNames() {
		delegates = append(delegates, manifest.DelegateClassKey(class))
	}
	if want := map[string][]string{roles.Delegate: delegates, roles.Merger: {"roles.merger.agent"}}; !reflect.DeepEqual(builtin, want) {
		t.Errorf("with only the built-in roles: %v, want %v", builtin, want)
	}
}

// S-0420: settings.manifest writes a defined role's agent, schedule, and
// permissions with flai manifest set, as it writes the strategic agents'
// keys, and refuses a key flai manifest set does not write, naming it.
// S-0586: the dashboard writes the kluster: block's commands as JSON
// argument lists, which flai manifest set reads as they are, and [] unsets
// one; anything else is refused naming the key.
func TestSettingsManifestWritesTheKlusterBlocksCommands(t *testing.T) {
	args, _, e := manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"kluster.deploy":["scripts/kluster-deploy.sh","--wait"],"kluster.build":[],"kluster.config":"kluster.yaml"}}`))
	if e != nil {
		t.Fatal(e)
	}
	want := []string{"manifest", "set", "--autocommit", "--trailer=" + Trailer, "--",
		"kluster.build=[]", "kluster.config=kluster.yaml", `kluster.deploy=["scripts/kluster-deploy.sh","--wait"]`}
	if !slices.Equal(args, want) {
		t.Errorf("args %q\nwant %q", args, want)
	}
	for _, bad := range []string{`"scripts/kluster-deploy.sh"`, `[1,2]`, `{"program":"x"}`, `true`} {
		_, _, e := manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"kluster.teardown":`+bad+`}}`))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "kluster.teardown") || !strings.Contains(e.Message, "argument list") {
			t.Errorf("%s is not a command: %+v", bad, e)
		}
	}
}

// S-0595: the dashboard writes kluster.components as a JSON list of
// {name, build}, which flai manifest set reads as it is, and [] unsets it;
// anything else is refused naming the key (ADR-0263).
func TestSettingsManifestWritesTheKlusterBlocksComponents(t *testing.T) {
	args, _, e := manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"kluster.components":[{"name":"api","build":["scripts/build.sh","api"]}]}}`))
	if e != nil {
		t.Fatal(e)
	}
	want := []string{"manifest", "set", "--autocommit", "--trailer=" + Trailer, "--",
		`kluster.components=[{"name":"api","build":["scripts/build.sh","api"]}]`}
	if !slices.Equal(args, want) {
		t.Errorf("args %q\nwant %q", args, want)
	}
	args, _, e = manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"kluster.components":[]}}`))
	if e != nil || !slices.Contains(args, "kluster.components=[]") {
		t.Errorf("[] unsets it: %q %+v", args, e)
	}
	for _, bad := range []string{`"api"`, `[1]`, `[{"name":"api","image":"x"}]`, `{"name":"api"}`} {
		_, _, e := manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"kluster.components":`+bad+`}}`))
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "kluster.components") || !strings.Contains(e.Message, "list of components") {
			t.Errorf("%s is not a list of components: %+v", bad, e)
		}
	}
}

// S-0586: enabling kluster from the Features page commits the block it
// writes with the dashboard's trailer; other actions commit nothing, and
// keep their command as it was.
func TestEnablingKlusterFromTheDashboardCarriesItsTrailer(t *testing.T) {
	p := channel.Project{Root: t.TempDir()}
	args, _, e := toggleAction(p, json.RawMessage(`{"action":"kluster","on":true}`))
	if e != nil || !slices.Equal(args, []string{"serve", "enable", "kluster", "--trailer=" + Trailer}) {
		t.Errorf("enable kluster: %q %+v", args, e)
	}
	args, _, e = toggleAction(p, json.RawMessage(`{"action":"kluster","on":false}`))
	if e != nil || !slices.Equal(args, []string{"serve", "disable", "kluster"}) {
		t.Errorf("disable kluster: %q %+v", args, e)
	}
	args, _, e = toggleAction(p, json.RawMessage(`{"action":"push","on":true}`))
	if e != nil || !slices.Equal(args, []string{"serve", "enable", "push"}) {
		t.Errorf("enable push: %q %+v", args, e)
	}
	if say := sayToggle(json.RawMessage(`{"action":"kluster","on":true}`)); say != "flai serve enable kluster" {
		t.Errorf("the journal names the command without its trailer: %q", say)
	}
}

func TestSettingsManifestWritesARolesKeys(t *testing.T) {
	args, _, e := manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"roles.reviewer.agent":{"model":"claude-sonnet-5"},"roles.reviewer.schedule":"daily","roles.reviewer.permissions.publish":true},"unset":["roles.reviewer.permissions.answer_threads"]}`))
	if e != nil {
		t.Fatal(e)
	}
	want := []string{"manifest", "set", "--autocommit", "--trailer=" + Trailer, "--unset=roles.reviewer.permissions.answer_threads", "--",
		`roles.reviewer.agent={"model":"claude-sonnet-5"}`, "roles.reviewer.permissions.publish=true", "roles.reviewer.schedule=daily"}
	if !slices.Equal(args, want) {
		t.Errorf("args %q\nwant %q", args, want)
	}
	_, _, e = manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"roles.reviewer.permissions.fly":true}}`))
	if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "roles.reviewer.permissions.fly") {
		t.Errorf("an unknown permission: %+v", e)
	}
}

// S-0587, ADR-0261: settings.agent and settings.harness write the project's
// own agent settings, running flai serve agent in its directory with no scope
// flag, and every project's, the host-wide fallback, only when the request
// says everywhere, with --all-projects.
func TestSettingsAgentAndHarnessWriteTheProjectsOwnUnlessEverywhere(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, Host{Enabled: func(a, _ string) bool { return a == ActionSettings }})
	for i, c := range []struct{ method, params, want string }{
		{"settings.agent", `{"name":"builder","command":["run-agent","{story}"]`, "serve agent set --name=builder --json -- run-agent {story}"},
		{"settings.agent", `{"name":"builder","everywhere":true`, "serve agent set --all-projects --name=builder --json"},
		{"settings.agent", `{"command":null`, "serve agent clear --json"},
		{"settings.agent", `{"command":null,"everywhere":true`, "serve agent clear --all-projects --json"},
		{"settings.harness", `{"name":"claude-code","program":"/opt/claude"`, "serve agent harness claude-code --program=/opt/claude --json"},
		{"settings.harness", `{"name":"claude-code","program":"/opt/claude","everywhere":true`, "serve agent harness claude-code --all-projects --program=/opt/claude --json"},
		{"settings.harness", `{"name":"claude-code","reset":true,"everywhere":false`, "serve agent harness claude-code --reset --json"},
	} {
		n := len(rec.runs)
		if _, e := m[c.method](context.Background(), p, json.RawMessage(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 701+i))); e != nil {
			t.Errorf("%s %s: %+v", c.method, c.params, e)
			continue
		}
		if len(rec.runs) != n+1 {
			t.Errorf("%s %s ran nothing", c.method, c.params)
			continue
		}
		if got := strings.Join(rec.runs[n].Args, " "); got != c.want {
			t.Errorf("%s %s ran %q, want %q", c.method, c.params, got, c.want)
		}
		if rec.runs[n].Dir != p.Root {
			t.Errorf("%s %s ran in %q, not the project's directory %q", c.method, c.params, rec.runs[n].Dir, p.Root)
		}
	}
	for i, c := range []struct{ method, params string }{
		{"settings.agent", `{"everywhere":true`},
		{"settings.harness", `{"name":"claude-code","everywhere":true`},
	} {
		n := len(rec.runs)
		if _, e := m[c.method](context.Background(), p, json.RawMessage(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 741+i))); e == nil || !strings.Contains(e.Message, "nothing to set") || len(rec.runs) != n {
			t.Errorf("%s %s: everywhere alone sets nothing, so it is refused and nothing runs: %+v", c.method, c.params, e)
		}
	}
}

// S-0885, ADR-0341 §1, §2: settings.check and settings.checks_timeout write
// the checks of the project the request arrives through alone, naming its
// main checkout to flai serve checks with --project and running there; a
// write for one project names no other's root; and each needs the settings
// action on for its own project only, not for every project.
func TestSettingsChecksWriteTheProjectsOwnAlone(t *testing.T) {
	p, other := harbour(t), harbour(t)
	var journal []Entry
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, Host{
		Enabled: func(a, _ string) bool { return a == ActionSettings },
		Record:  func(e Entry) { journal = append(journal, e) },
	})
	for i, c := range []struct{ method, params, want string }{
		{"settings.check", `{"name":"unit","command":["go","test","./..."]`, "serve checks set --name=unit --project=" + p.Root + " --json -- go test ./..."},
		{"settings.check", `{"name":"unit","command":null`, "serve checks clear --project=" + p.Root + " unit --json"},
		{"settings.checks_timeout", `{"minutes":30`, "serve checks timeout --project=" + p.Root + " 30 --json"},
	} {
		n := len(rec.runs)
		if _, e := m[c.method](context.Background(), p, json.RawMessage(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 801+i))); e != nil {
			t.Fatalf("%s %s, with settings on for every project: %+v", c.method, c.params, e)
		}
		if len(rec.runs) != n+1 {
			t.Fatalf("%s %s ran nothing", c.method, c.params)
		}
		got := strings.Join(rec.runs[n].Args, " ")
		if got != c.want || rec.runs[n].Dir != p.Root || strings.Contains(got, other.Root) {
			t.Errorf("%s %s ran %q in %s, want %q in %s", c.method, c.params, got, rec.runs[n].Dir, c.want, p.Root)
		}
	}
	if len(journal) != 3 || journal[0].Root != p.Root || journal[0].Outcome != "done" || journal[0].Detail != "flai serve checks set --name=unit -- go test ./..." {
		t.Errorf("journal: %+v", journal)
	}
	// a check is a program run on the host: with the settings action on for
	// this project alone, not every project, the write is refused, naming
	// the command that enables it everywhere, and nothing runs
	n := len(rec.runs)
	here := writeMethods(rec.run, time.Now, Host{
		Enabled: func(a, root string) bool { return a == ActionSettings && root == p.Root },
	})
	for i, c := range []struct{ method, params string }{
		{"settings.check", `{"name":"unit","command":["true"]`},
		{"settings.checks_timeout", `{"minutes":30`},
	} {
		_, e := here[c.method](context.Background(), p, json.RawMessage(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, c.params, 811+i)))
		if e == nil || e.Code != Disabled || !strings.Contains(e.Message, "--all-projects") {
			t.Errorf("%s with settings on for this project alone: %+v", c.method, e)
		}
	}
	if len(rec.runs) != n {
		t.Errorf("a refused write ran %v", rec.runs[n:])
	}
	// the host API refuses the names flai serve checks set refuses, one rule
	for i, name := range []string{strings.Repeat("a", 33), "-x", ".x", "a b"} {
		if _, e := m["settings.check"](context.Background(), p, json.RawMessage(fmt.Sprintf(`{"name":%q,"command":["true"],"request_id":"req-%08d"}`, name, 821+i))); e == nil || !strings.Contains(e.Message, "is not a check's name") {
			t.Errorf("%q: %+v", name, e)
		}
	}
	if len(rec.runs) != n {
		t.Errorf("a refused name ran %v", rec.runs[n:])
	}
}

// S-0943, ADR-0367: settings.harness takes any name a harness may have, and
// add with type, clone, enabled, and remove build flai serve agent harness's
// --add --type, --clone, --enable or --disable, and --remove, a name with
// spaces passed as one argument and arguments after -- still last; it
// refuses, before anything runs, what the command refuses.
func TestSettingsHarnessAddsClonesTogglesAndRemoves(t *testing.T) {
	p := withDocs(t)
	rec := &recorder{ran: Ran{Stdout: []byte(`{}`)}}
	m := writeMethods(rec.run, time.Now, Host{Enabled: func(a, _ string) bool { return a == ActionSettings }})["settings.harness"]
	call := func(params string, i int) *channel.Error {
		_, e := m(context.Background(), p, json.RawMessage(fmt.Sprintf(`%s,"request_id":"req-%08d"}`, params, i)))
		return e
	}
	head := []string{"serve", "agent", "harness"}
	for i, c := range []struct {
		params string
		want   []string
	}{
		{`{"name":"Claude Code (fast)","add":true,"type":"claude-code"`, []string{"Claude Code (fast)", "--add", "--type=claude-code", "--json"}},
		{`{"name":"Claude Code (fast)","add":true,"type":"claude-code","program":"/opt/claude","args":["--permission-mode","default"]`,
			[]string{"Claude Code (fast)", "--add", "--type=claude-code", "--program=/opt/claude", "--json", "--", "--permission-mode", "default"}},
		{`{"name":"Sandbox","add":true,"type":"container","guard":"none"`, []string{"Sandbox", "--add", "--type=container", "--guard=none", "--json"}},
		{`{"name":"Claude Code (Default)","clone":"Claude Code (careful)"`, []string{"Claude Code (Default)", "--clone=Claude Code (careful)", "--json"}},
		{`{"name":"Claude Code (careful)","enabled":false`, []string{"Claude Code (careful)", "--disable", "--json"}},
		{`{"name":"Claude Code (careful)","enabled":true`, []string{"Claude Code (careful)", "--enable", "--json"}},
		{`{"name":"Claude Code (careful)","remove":true,"everywhere":false`, []string{"Claude Code (careful)", "--remove", "--json"}},
		{`{"name":"Claude Code (careful)","args":["--permission-mode","default"]`, []string{"Claude Code (careful)", "--json", "--", "--permission-mode", "default"}},
		{`{"name":"Claude Code (Default)","program":"/usr/local/bin/claude","everywhere":true`, []string{"Claude Code (Default)", "--all-projects", "--program=/usr/local/bin/claude", "--json"}},
	} {
		n := len(rec.runs)
		if e := call(c.params, 901+i); e != nil {
			t.Errorf("%s: %+v", c.params, e)
			continue
		}
		if len(rec.runs) != n+1 {
			t.Errorf("%s ran nothing", c.params)
			continue
		}
		if got, want := rec.runs[n].Args, append(slices.Clone(head), c.want...); !slices.Equal(got, want) {
			t.Errorf("%s ran %q, want %q", c.params, got, want)
		}
	}
	n := len(rec.runs)
	for i, c := range []struct{ params, want string }{
		{`{"name":" padded","add":true,"type":"claude-code"`, "starts or ends with a space"},
		{`{"name":"","enabled":true`, "is empty"},
		{`{"name":"a\u0007b","remove":true`, "control character"},
		{`{"name":"fast","add":true,"type":"gemini"`, `type "gemini" is no adapter's`},
		{`{"name":"fast","add":true`, "add needs type"},
		{`{"name":"fast","type":"claude-code","program":"/opt/claude"`, "give add with it"},
		{`{"name":"fast","clone":"-x"`, `clone: harness name "-x"`},
		{`{"name":"fast","clone":"copy","remove":true`, "clone and remove exclude each other"},
		{`{"name":"fast","add":true,"type":"claude-code","enabled":false`, "add and enabled exclude each other"},
		{`{"name":"fast","enabled":true,"reset":true`, "enabled and reset exclude each other"},
		{`{"name":"fast","add":true,"type":"claude-code","everywhere":true`, "add is the project's own, so everywhere is refused"},
		{`{"name":"fast","remove":true,"everywhere":true`, "remove is the project's own"},
		{`{"name":"fast","clone":"copy","program":"/opt/claude"`, "clone takes no program, args, guard, deny_protected, or provider field"},
		{`{"name":"fast","remove":true,"args":[]`, "remove takes no program"},
		{`{"name":"fast","enabled":false,"guard":"none"`, "enabled takes no program"},
		{`{"name":"fast","enabled":true,"deny_protected":true`, "enabled takes no program"},
		{`{"name":"Runner","add":true,"type":"command","program":"run-agent"`, "set with settings.agent"},
		{`{"name":"fast"`, "nothing to set"},
	} {
		e := call(c.params, 951+i)
		if e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, c.want) {
			t.Errorf("%s: %+v, want a refusal saying %q", c.params, e, c.want)
		}
	}
	if len(rec.runs) != n {
		t.Errorf("a refused call ran: %d commands", len(rec.runs)-n)
	}
}

// ADR-0368: settings.manifest writes and unsets agent.auto_restarts with
// flai manifest set, as the dashboard's Story agent page asks; a value that
// is not a whole number is flai manifest set's to refuse.
func TestSettingsManifestWritesAgentAutoRestarts(t *testing.T) {
	args, _, e := manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"agent.auto_restarts":3}}`))
	if e != nil {
		t.Fatal(e)
	}
	if want := []string{"manifest", "set", "--autocommit", "--trailer=" + Trailer, "--", "agent.auto_restarts=3"}; !slices.Equal(args, want) {
		t.Errorf("args %q\nwant %q", args, want)
	}
	args, _, e = manifestEdit(channel.Project{}, json.RawMessage(`{"unset":["agent.auto_restarts"]}`))
	if e != nil || !slices.Equal(args, []string{"manifest", "set", "--autocommit", "--trailer=" + Trailer, "--unset=agent.auto_restarts"}) {
		t.Errorf("unset: %q %+v", args, e)
	}
	// a value of the wrong shape is flai manifest set's to refuse, naming the key
	if _, _, e := manifestEdit(channel.Project{}, json.RawMessage(`{"set":{"agent.auto_restarts":[3]}}`)); e == nil || e.Code != channel.CodeInvalidParams || !strings.Contains(e.Message, "agent.auto_restarts") {
		t.Errorf("a list: %+v", e)
	}
}

// S-0946: settings.harness_test answers what flai serve agent harness test
// --json answers for a harness of the project, passed or not: a probe with
// a failed check exits 1 with the same object, which is answered as the
// result, not as an error. An exit 1 with no object is flai's refusal, such
// as a harness the project does not list, answered as a rule with its
// reason. It is a read under no host action: no request ID, no journal.
func TestSettingsHarnessTestAsksFlaiServeAgentHarnessTest(t *testing.T) {
	p := withDocs(t)
	var journal []Entry
	rec := &recorder{}
	m := writeMethods(rec.run, time.Now, Host{Record: func(e Entry) { journal = append(journal, e) }})["settings.harness_test"]
	const params = `{"name":"Claude Code (fast)"}`
	const args = "serve agent harness test Claude Code (fast) --json"
	passed := `{"harness":"Claude Code (fast)","type":"claude-code","passed":true,"checks":[{"name":"program","state":"passed","detail":"claude 2.1.0"}]}`
	failed := `{"harness":"Claude Code (fast)","type":"claude-code","passed":false,"checks":[{"name":"program","state":"failed","detail":"claude is not on PATH","fix":"install Claude Code"}]}`
	for _, ran := range []Ran{{Stdout: []byte(passed)}, {Exit: 1, Stdout: []byte(failed)}} {
		rec.runs, rec.ran = nil, ran
		res, e := m(context.Background(), p, json.RawMessage(params))
		w, ok := res.(Written)
		if e != nil || !ok || len(rec.runs) != 1 || strings.Join(rec.runs[0].Args, " ") != args || string(w.Data) != string(ran.Stdout) {
			t.Errorf("exit %d: ran %+v, answered %+v %+v; want %q answered with its object", ran.Exit, rec.runs, res, e, args)
		}
		if len(rec.runs) == 1 && rec.runs[0].Dir != p.Root {
			t.Errorf("exit %d: ran in %q, want the project's main checkout %q", ran.Exit, rec.runs[0].Dir, p.Root)
		}
	}
	rec.runs, rec.ran = nil, Ran{Exit: 1, Events: []map[string]any{{"level": "FATAL", "err": `the project lists no harness "nope"`}}}
	if res, e := m(context.Background(), p, json.RawMessage(`{"name":"nope"}`)); res != nil || e == nil || e.Code != Rule || !strings.Contains(e.Message, `no harness "nope"`) {
		t.Errorf("a refused probe: answered %+v %+v, want a rule with flai's reason", res, e)
	}
	if len(journal) != 0 {
		t.Errorf("a probe is journalled: %+v", journal)
	}
	if sp := specs()["settings.harness_test"]; !sp.reads || sp.action != "" || sp.needs != nil || sp.actionOf != nil {
		t.Errorf("settings.harness_test is a read under no host action: %+v", sp)
	}
}

// I-0507: settings.harness_test decodes its params strictly, name alone, and
// the dashboard sends every call through the channel with the project's key
// as project in its params, so the probe was refused until the channel
// removed the key after checking it. Called through the channel as the
// dashboard calls it, it runs the probe for the harness named.
func TestSettingsHarnessTestAnswersThroughTheChannelWithTheProjectKeyInItsParams(t *testing.T) {
	p := harbour(t)
	passed := `{"harness":"claude-code","type":"claude-code","passed":true,"checks":[]}`
	// stub answers as flai serve agent harness test --json would, keeping
	// nothing, since the channel runs each call on a goroutine of its own
	stub := func(context.Context, Run) (Ran, error) { return Ran{Stdout: []byte(passed)}, nil }
	conn := serveChannel(t, p, writeMethods(stub, time.Now, Host{Record: func(Entry) {}}))
	res, e := conn.Ask(t, "settings.harness_test", `{"name":"claude-code","project":"harbour"}`)
	if e != nil {
		t.Fatalf("settings.harness_test through the channel: %+v", e)
	}
	var w Written
	if err := json.Unmarshal(res, &w); err != nil || string(w.Data) != passed {
		t.Errorf("settings.harness_test answered %s (%v), want the probe's object %s", res, err, passed)
	}
}
