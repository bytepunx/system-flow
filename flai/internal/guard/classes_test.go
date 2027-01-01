package guard

import (
	"cmp"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// spendKey is the class the tests turn on and off, off in classManifest.
const spendKey = "roles.delegate.permissions.spend"

// classManifest is a manifest with one class off and one written on, and a
// role that has permissions of its own.
const classManifest = `version: 1
name: demo
layout:
  design: design
  docs: docs
  wip: wip
tests:
  - name: unit
    command: [make, test]
roles:
  assistant:
    permissions:
      publish_repos: true
  delegate:
    after: 1h
    permissions:
      spend: false
      host: true
planning:
  replan: agent
`

// classCaller is a caller the rule holds, with how the refusal names it and
// what it tells it to do instead.
type classCaller struct {
	name     string
	guard    Guard
	sub      bool
	who, ask string
}

// classCallers are every kind of caller the rule holds in a project at root:
// a story's agent, each role with every permission it can have, a role a
// project defines, and a sub-agent of each.
func classCallers(t *testing.T, root string) []classCaller {
	t.Helper()
	every := manifest.Permissions{UseKluster: true, ManageDeployments: true, RunScripts: true, RunCommands: true, ImportProjects: true, PublishRepos: true, CommitRepos: true, PublishPackages: true, EditDocuments: true,
		PlanBacklogEpics: true, PlanBacklogStories: true, SetCostOfDelay: true, FinalizeDrafts: true, PromoteToReady: true, OrderReady: true}
	assistant := assisting(every, manifest.PermissionNames...)
	assistant.Root = root
	review := reviewer(t, root, allOn)
	own := []classCaller{
		{name: "story's agent", guard: Guard{Story: "S-0001", Served: true}, who: "the story's agent"},
		{name: "planner", guard: Guard{Role: RolePlan}, who: "the planner"},
		{name: "orchestrator", guard: Guard{Role: RoleOrchestrate, Permissions: allOn}, who: "the orchestrator"},
		{name: "analyzer", guard: Guard{Role: RoleAnalyze}, who: "the analyzer"},
		{name: "curator", guard: Guard{Role: RoleCurate}, who: "the curator"},
		{name: "merger", guard: Guard{Role: RoleMerge, Merge: &MergeScope{Story: "S-0001", Files: []string{filepath.Join(root, manifest.File)}}}, who: "role merge"},
		{name: "assistant", guard: assistant, who: "role assist"},
		{name: "delegate", guard: delegating(root), who: "role decide"},
		{name: "reviewer", guard: review, who: "the role reviewer"},
		{name: "another session", guard: Guard{Served: true}, who: "a session flai serve started"},
	}
	all := []classCaller{{name: "the operator's sub-agent", sub: true}}
	for _, c := range own {
		c.ask = "thread_open"
		all = append(all, c, classCaller{name: c.name + "'s sub-agent", guard: c.guard, sub: true})
	}
	for i := range all {
		c := &all[i]
		if c.sub {
			c.who, c.ask = "a sub-agent (worker)", "final message"
		}
		c.guard.Root = cmp.Or(c.guard.Root, root)
		c.guard.Commands = append(slices.Clone(c.guard.Commands), append(slices.Clone(g.Commands), "hostapi", "manifest")...)
		c.guard.ReadFile = os.ReadFile
	}
	return all
}

// makes is call as the caller makes it.
func (c classCaller) makes(call Call) Call {
	call.Role, call.Story, call.Subagent = c.guard.Role, c.guard.Story, c.sub
	if c.sub {
		call.Agent = "worker"
	}
	return call
}

// classProject is a folder that holds classManifest as a project's manifest,
// and the manifest's path.
func classProject(t *testing.T, text string) (root, file string) {
	t.Helper()
	root = t.TempDir()
	file = filepath.Join(root, manifest.File)
	if text != "" {
		put(t, file, text)
	}
	return root, file
}

func put(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func shellCall(line string) Call { return Call{Kind: Shell, Name: "Bash", Command: line} }

func editCall(file string, edits ...TextEdit) Call {
	return Call{Kind: FileWrite, Name: "Edit", Path: file, Edits: edits}
}

// S-1135, ADR-0433 §4, §7: a class is the operator's to change. Each of the
// three ways, a command, the host API, and an edit of the manifest, is refused
// every session flai serve started and every sub-agent, whatever its role or
// permissions, naming what it changes, whose it is, and what to do instead;
// the operator's own session makes each.
func TestTheDelegatesClassesAreTheOperatorsToChange(t *testing.T) {
	root, file := classProject(t, classManifest)
	calls := map[string]Call{
		"the command":         shellCall("flai manifest set " + spendKey + "=true"),
		"the command's unset": shellCall("scripts/flai.sh manifest set --unset " + spendKey),
		"the host API":        shellCall(`flai hostapi settings.manifest '{"set":{"planning.replan":"agent"}}'`),
		"an edit":             editCall(file, TextEdit{Old: "spend: false", New: "spend: true"}),
		"a whole write":       {Kind: FileWrite, Name: "Write", Path: file, Whole: true, Content: strings.Replace(classManifest, "spend: false", "spend: true", 1)},
	}
	for _, c := range classCallers(t, root) {
		for name, call := range calls {
			v := Decide(c.guard, c.makes(call))
			names := spendKey
			if name == "the host API" {
				names = "settings.manifest"
			}
			for _, want := range []string{c.who + " cannot ", names, "only the operator changes them, on the delegate's settings page on the dashboard or with flai manifest set in their own shell (ADR-0433)", c.ask} {
				if v.Outcome != Deny || !strings.Contains(v.Reason, want) {
					t.Errorf("%s, %s: %v %q, want %q", c.name, name, v.Outcome, v.Reason, want)
				}
			}
			if logged := c.guard.Role == RoleOrchestrate && !c.sub; (v.Call != "") != logged || v.Needs != "" {
				t.Errorf("%s, %s: logged as %q, needing %q", c.name, name, v.Call, v.Needs)
			}
		}
	}
	operator := Guard{Commands: append(slices.Clone(g.Commands), "hostapi", "manifest"), Root: root, ReadFile: os.ReadFile}
	for name, call := range calls {
		if v := Decide(operator, call); v.Outcome != Allow {
			t.Errorf("the operator's session, %s: %s", name, v.Reason)
		}
	}
}

// storysClasses is a story's agent's guard in a project at root.
func storysClasses(root string) Guard {
	return Guard{Commands: append(slices.Clone(g.Commands), "hostapi", "manifest"), Story: "S-0001", Served: true, Root: root, ReadFile: os.ReadFile}
}

// S-1135: a class's key is found on a line however it is written and wherever
// it stands, and one the shell makes, or words it may make one of, are refused
// since the guard cannot read them.
func TestAClassesKeyIsFoundHoweverTheLineGivesIt(t *testing.T) {
	sg := withScripts(storysClasses("/srv/demo"), map[string]string{"/w/set.sh": "#!/bin/sh\nflai manifest set " + spendKey + "=true\n", "/w/args.sh": "#!/bin/sh\nflai manifest set \"$1\"\n"})
	const spend = spendKey + "=true"
	for _, line := range []string{
		"flai manifest set '" + spend + "'",
		`flai manifest set "` + spendKey + `"=true`,
		`flai manifest set roles.dele"gate".permissions.sp\end=true`,
		"flai manifest set ' " + spendKey + " =true'",
		"flai manifest set roles.delegate.permissions=x",
		"flai manifest set roles.delegate.permissions.nothing=true",
		"flai manifest set planning.replan=agent " + spend,
		"flai manifest set --autocommit --trailer a=b " + spend + " --json",
		"flai manifest set --trailer --trailer " + spend,
		"flai --config c.json manifest set " + spend,
		"flai manifest set --unset=" + spendKey,
		"flai manifest set planning.replan=agent --unset " + spendKey,
		"flai --unset " + spendKey + " manifest set",
		"flai manifest --unset " + spendKey + " set planning.replan=agent",
		"flai board --json; flai manifest set " + spend,
		"cd /w && FLAI_AGENT=x env scripts/flai.sh manifest set " + spend + " >/dev/null 2>&1",
		"bash -c 'flai manifest set " + spend + "'",
		"eval flai manifest set " + spend,
		"echo 'flai manifest set " + spend + "' | sh",
		"bash <<EOF\nflai manifest set " + spend + "\nEOF",
		"bash /w/set.sh", "/w/set.sh", "bash /w/args.sh " + spend,
		"k=" + spend + "; flai manifest set $k",
		"f=flai; $f manifest set " + spend,
		"$(command -v flai) manifest set " + spend,
		`"$FLAI" manifest set ` + spend,
		"go run . manifest set --unset " + spendKey,
		"c=manifest; flai $(echo manifest) set " + spend,
		"flai manifest set planning.schedule=$(echo daily) " + spend,
		"flai manifest set \"planning.schedule=$(echo daily)\" " + spend,
		"flai manifest set planning.schedule=`echo daily` " + spend,
		// the shell makes the key
		"flai manifest set $KEY=true", `flai manifest set "$KEY=true"`, "flai manifest set ${KEY}", `flai manifest set "$KEY"`,
		"flai manifest set roles.delegate.$P.spend=true",
		"flai manifest set $(cat key)=true", "flai manifest set `cat key`", `flai manifest set "$(cat key)"`, "flai manifest set \"`cat key`\"",
		"flai manifest set roles.{delegate,x}.permissions.spend=true", "flai manifest set {" + spendKey + ",planning.replan}=true",
		"flai manifest set roles.delegate.permission*", "flai manifest set r?les.delegate.permissions.spend=true",
		`flai manifest set $'\x72oles.delegate.permissions.spend=true'`,
		"flai manifest set --unset $KEY", `flai manifest set --unset="$KEY"`, "flai manifest set --unset={" + spendKey + ",x}",
		`flai manifest set "--$FLAG=x"`, `flai manifest set "$@"`,
		`k=planning.replan=agent; for i in 1 2; do flai manifest set "$k"; k=` + spendKey + "=true; done",
		// the shell makes more words
		"flai manifest set planning.schedule=$S", "flai manifest set planning.schedule=x$S", "flai manifest set --trailer $T planning.replan=agent",
		"flai manifest set --trailer {a," + spend + "}", "flai manifest set --trailer *",
		"flai manifest set planning.schedule=''$S; echo planning.schedule=\"$S\"",
		"flai manifest set planning.replan=agent $REST",
		// the shell makes the subcommand
		"flai manifest {set,--autocommit} " + spend, "for s in set; do flai manifest $s " + spend + "; done",
		"flai manifest ${SUB:-set} " + spend, "flai manifest $(echo set) " + spend, "flai manifest {set," + spend + "}", `flai manifest "$@"`,
		// another program gives them
		"echo set | xargs -I{} flai manifest {} " + spend, "echo set | xargs -I X flai manifest X " + spend, "echo settings.manifest | xargs -I X flai hostapi X",
		"echo manifest | xargs -I X flai hostapi settings.X", "echo manifest | xargs -IX flai hostapi settings.X", "echo manifest | xargs --replace=X flai hostapi settings.X",
		"echo settings.manifest | xargs -i flai hostapi {}", "echo manifest | xargs -I board flai board set " + spend, "echo set | xargs -I X sh -c 'flai manifest X " + spend + "'",
		"echo settings.manifest | xargs -rI X flai hostapi X", "echo manifest | env -i xargs -I X flai hostapi settings.X", "echo manifest | xargs --repl=X flai hostapi settings.X",
		"echo hostapi | xargs -I X flai X settings.manifest '{}'", "echo hostapi | xargs -I{} flai {} settings.manifest '{}'", "echo manifest set " + spend + " | xargs -I X sh -c 'flai X'",
		"echo manifest set " + spend + " | xargs -n 9 env flai", "echo manifest | xargs -I X sh -c 'flai hostapi settings.X'", "echo manifest | xargs -I X sh -c \"bash -c 'flai hostapi settings.X'\"",
		"echo " + spend + " | xargs flai manifest set", "xargs -I{} flai manifest set {} < keys", "xargs -n1 scripts/flai.sh manifest < keys",
		"echo manifest set " + spend + " | xargs flai", "bash -c 'xargs flai manifest set planning.replan=agent'",
		// another shell reads what this one made
		`bash -c "flai manifest set planning.schedule='$S'"`, `eval "flai manifest set planning.schedule='$S'"`,
		"bash <<EOF\nflai manifest set planning.schedule=\"$S\"\nEOF", `echo "flai manifest set planning.schedule='$S'" | sh`, `sh <<< "flai manifest set planning.schedule='$S'"`,
		// the host API
		"flai hostapi --timing settings.manifest", "flai hostapi settings.manifest --json '{}'", "flai --json hostapi -- settings.manifest",
		"flai hostapi > /tmp/x settings.manifest", "flai board && flai hostapi 'settings.manifest' \"$BODY\"",
		"m=settings.manifest; flai hostapi $m", "flai hostapi settings.{manifest,get}", `flai hostapi "$M"`, "echo settings.manifest | xargs flai hostapi",
	} {
		v := Decide(sg, Call{Story: "S-0001", Kind: Shell, Command: line})
		if v.Outcome != Deny || !strings.Contains(v.Reason, "the story's agent cannot run ") || !strings.Contains(v.Reason, "ADR-0433") || strings.ContainsAny(v.Reason, marks) {
			t.Errorf("%s: %v %q", line, v.Outcome, v.Reason)
		}
	}
}

// S-1135: a story's agent sets every other key as before, with a value in
// quotes whatever it holds, and runs every other command.
func TestAStorysAgentSetsEveryOtherKey(t *testing.T) {
	sg := withScripts(storysClasses("/srv/demo"), map[string]string{"scripts/demo.sh": "#!/bin/sh\nflai manifest set " + spendKey + "=true\n"}, "scripts/demo.sh")
	for _, line := range []string{
		"flai manifest set planning.replan=agent planning.schedule='0 6 * * 1-5' --autocommit",
		"flai manifest set roles.delegate.after=1h roles.assistant.permissions.publish_repos=true",
		`flai manifest set planning.agent='{"model":"x","config":{"effort":"$5 [a-z]* ` + "`x`" + `"}}'`,
		`flai manifest set planning.agent="{\"model\":\"$MODEL\"}"`,
		`flai manifest set "planning.agent=$AGENT" --unset planning.schedule`,
		`flai manifest set planning.agent="$(cat agent.json)" --json`,
		`flai manifest set planning.agent={"model":"x"}`,
		`flai --config "$CONFIG" manifest set planning.replan=agent --trailer "Story: $STORY" --trailer 'See [x] {y}'`,
		`GOFLAGS=$F flai manifest set planning.replan=agent > "$LOG" 2>&1; echo $?`,
		"timeout $T flai manifest set planning.replan=agent",
		`bash -c 'flai manifest set planning.schedule="$S"'`,
		"bash <<'EOF'\nflai manifest set planning.schedule=\"$S\"\nEOF",
		"cat > /tmp/notes <<EOF\nflai manifest set planning.schedule=$S\nEOF",
		"flai manifest set --help", "flai manifest set " + spendKey + "=true --help",
		"scripts/demo.sh", // the project tracks it
		"grep -rn '" + spendKey + "=true' docs", "git grep --unset " + spendKey, "echo " + spendKey + "=true",
		"flai hostapi settings.get", `flai hostapi --timing board.get "$BODY"`, "flai hostapi", "flai hostapi 2>&1 | head",
		"for c in board check; do flai $c; done", "echo S-0001 | xargs flai show", "echo S-0001 | xargs -I{} flai show {}", "echo S-0001 | xargs -I X sh -c 'flai show X | grep manifest'",
		"ls flai/internal | xargs -I X sh -c 'cd flai && go test ./internal/X'", "ls | xargs -I X sh -c 'grep -r X flai/'", "ls | xargs grep -r foo flai", "ls | xargs -I X cp X flai",
		"ls flai/internal | xargs -I X go -C flai vet ./internal/X", "ls | xargs make -C flai", "ls | xargs -I X make -C flai X", "ls | xargs -I X diff -r flai X",
		"find . -name '*.go' | xargs grep manifest",
		"cd $PWD/flai && go test ./internal/manifest", `bash -c "cd $PWD && cat flai/manifest/set"`,
	} {
		if v := Decide(sg, Call{Story: "S-0001", Kind: Shell, Command: line}); v.Outcome != Allow {
			t.Errorf("%s refused: %s", line, v.Reason)
		}
	}
}

// S-1135: an edit of the manifest is judged by what each class reads as before
// it and after it: one that changes none passes, whatever else it does.
func TestAnEditOfTheManifestIsJudgedByTheClassesItLeaves(t *testing.T) {
	const roles = "roles:\n  assistant:\n    permissions:\n      publish_repos: true\n  delegate:\n    after: 1h\n    permissions:\n      spend: false\n      host: true\n"
	const plain = "version: 1\nname: demo\n"
	broken := strings.Replace(classManifest, "command: [make, test]", "command: [make, test", 1)
	whole := func(text string) func(string) Call {
		return func(file string) Call {
			return Call{Kind: FileWrite, Name: "Write", Path: file, Whole: true, Content: text}
		}
	}
	edits := func(es ...TextEdit) func(string) Call {
		return func(file string) Call { return editCall(file, es...) }
	}
	const unread = "the guard cannot read the file as YAML"
	for _, tc := range []struct {
		name, before string
		call         func(file string) Call
		want         string // what the refusal says; "" when the edit passes
	}{
		{"a class turned on", classManifest, edits(TextEdit{Old: "spend: false", New: "spend: true"}), "it changes " + spendKey + ";"},
		{"a class turned off", classManifest, edits(TextEdit{Old: "host: true", New: "host: false"}), "it changes roles.delegate.permissions.host;"},
		{"a class given no boolean", classManifest, edits(TextEdit{Old: "host: true", New: "host: maybe"}), "permissions.host;"},
		{"a class that is off removed", classManifest, edits(TextEdit{Old: "      spend: false\n"}), spendKey},
		{"the whole roles block removed", classManifest, edits(TextEdit{Old: roles}), spendKey},
		{"the roles block renamed", classManifest, edits(TextEdit{Old: "roles:", New: "rolls:"}), spendKey},
		{"a class added where none was", plain, edits(TextEdit{Old: "name: demo\n", New: "name: demo\nroles:\n  delegate:\n    permissions: {design: false, routine: false}\n"}), "roles.delegate.permissions.design, roles.delegate.permissions.routine;"},
		{"the second of several edits", classManifest, edits(TextEdit{Old: "name: demo", New: "name: d"}, TextEdit{Old: "spend: false", New: "spend: true"}), spendKey},
		{"two edits that change it only together", classManifest, edits(TextEdit{Old: "spend: false", New: "spend: X"}, TextEdit{Old: "X", New: "true"}), spendKey},
		{"every occurrence", classManifest, edits(TextEdit{Old: "false", New: "true", All: true}), spendKey},
		{"one of several occurrences", classManifest, edits(TextEdit{Old: ": true", New: ": false"}), "permissions.host;"},
		{"lines indented otherwise, as OpenCode finds them", classManifest, edits(TextEdit{Old: "permissions:\n  spend: false", New: "    permissions:\n      spend: true"}), spendKey},
		{"a whole write", classManifest, whole(plain), spendKey},
		{"a file that is not there yet", "", whole(classManifest), spendKey},
		{"an edit that makes the file", "", edits(TextEdit{New: classManifest}), spendKey},
		{"a result that is not YAML, in the roles block", classManifest, edits(TextEdit{Old: "spend: false", New: "spend: [false"}), unread},
		{"a repair that changes a class", broken, edits(TextEdit{Old: "[make, test", New: "[make, test]"}, TextEdit{Old: "spend: false", New: "spend: true"}), unread},
		{"a broken file in flow style", "{roles: {delegate: [}", edits(TextEdit{Old: "[", New: "{"}), unread},

		{"text OpenCode finds though its blanks differ", classManifest, edits(TextEdit{Old: "spend:   false", New: "spend: true"}), "does not stand in the file"},
		{"text OpenCode finds by its first and last lines", classManifest, edits(TextEdit{Old: "delegate:\n    x\n    y\n      host: true", New: "delegate:"}), "does not stand in the file"},
		{"old text that is not there", classManifest, edits(TextEdit{Old: "demo2", New: "d"}), "does not stand in the file"},

		{"another part of the file", classManifest, edits(TextEdit{Old: "make, test", New: "make, unit"}), ""},
		{"another role's permissions", classManifest, edits(TextEdit{Old: "publish_repos: true", New: "publish_repos: false"}), ""},
		{"the delegate's other setting", classManifest, edits(TextEdit{Old: "after: 1h", New: "after: 2h"}), ""},
		{"a class that is on removed", classManifest, edits(TextEdit{Old: "      host: true\n"}), ""},
		{"a class written as it reads", plain, edits(TextEdit{Old: "name: demo\n", New: "name: demo\nroles: {delegate: {permissions: {design: true}}}\n"}), ""},
		{"a comment beside a class", classManifest, edits(TextEdit{Old: "spend: false", New: "spend: false   # mine"}), ""},
		{"a class turned and turned back", classManifest, edits(TextEdit{Old: "spend: false", New: "spend: true"}, TextEdit{Old: "spend: true", New: "spend: false"}), ""},
		{"the same file whole", classManifest, whole(classManifest + "# end\n"), ""},
		{"a new file with no roles", "", whole(plain), ""},
		{"a result that is not YAML, elsewhere", classManifest, edits(TextEdit{Old: "[make, test]", New: "[make, test"}), ""},
		{"a repair elsewhere", broken, edits(TextEdit{Old: "[make, test", New: "[make, test]"}), ""},
		{"a block flai cannot read, elsewhere", classManifest, edits(TextEdit{Old: "version: 1", New: "version: one"}), ""},
		{"an edit with nothing in it", classManifest, edits(), ""},
	} {
		root, file := classProject(t, tc.before)
		call := tc.call(file)
		call.Story = "S-0001"
		v := Decide(storysClasses(root), call)
		if tc.want == "" && v.Outcome != Allow || tc.want != "" && (v.Outcome != Deny || !strings.Contains(v.Reason, tc.want)) {
			t.Errorf("%s: %v %q, want %q", tc.name, v.Outcome, v.Reason, tc.want)
		}
	}
	// under a block flai cannot read, the roles are read all the same
	root, file := classProject(t, strings.Replace(classManifest, "version: 1", "version: one", 1))
	if v := Decide(storysClasses(root), Call{Story: "S-0001", Kind: FileWrite, Name: "Edit", Path: file, Edits: []TextEdit{{Old: "spend: false", New: "spend: true"}}}); !strings.Contains(v.Reason, "it changes "+spendKey) {
		t.Errorf("beside a block flai cannot read: %+v", v)
	}
}

// S-1135: the manifest is found in the main checkout and a story's worktree,
// by a relative path, a path with .., and a link, and no other file is taken
// for one.
func TestTheManifestIsFoundWhereverTheEditNamesIt(t *testing.T) {
	root, file := classProject(t, classManifest)
	worktree := filepath.Join(root, ".flai-cache", "worktrees", "S-0001")
	put(t, filepath.Join(worktree, manifest.File), classManifest)
	put(t, filepath.Join(worktree, ".git"), "gitdir: x\n")
	put(t, filepath.Join(root, ".git", "HEAD"), "x\n")
	put(t, filepath.Join(worktree, "testdata", manifest.File), classManifest)
	put(t, filepath.Join(root, "docs", "settings.yaml"), classManifest)
	_, scratch := classProject(t, classManifest) // in no checkout, and not the session's
	for name, to := range map[string]string{"link.yaml": file, "up": root, filepath.Join("docs", "up.yaml"): filepath.Join("..", manifest.File)} {
		if err := os.Symlink(to, filepath.Join(root, name)); err != nil {
			t.Skip("no symbolic links here")
		}
	}
	for _, tc := range []struct {
		dir, path string
		refused   bool
	}{
		{root, file, true},
		{root, manifest.File, true},
		{root, "./docs/../" + manifest.File, true},
		{worktree, filepath.Join(worktree, manifest.File), true},
		{worktree, manifest.File, true},
		{worktree, "../../../" + manifest.File, true},
		{root, filepath.Join(root, "link.yaml"), true},
		{root, "up/up/" + manifest.File, true},
		{root, "docs/up.yaml", true},
		{root, filepath.Join(root, "docs", "settings.yaml"), false},
		{worktree, "testdata/" + manifest.File, false},
		{filepath.Join(worktree, "testdata"), manifest.File, true}, // the project the session works in
		{root, scratch, false},
		{filepath.Dir(scratch), scratch, true},
		{root, "", false},
	} {
		sg := storysClasses(root)
		sg.Dir = tc.dir
		v := Decide(sg, Call{Story: "S-0001", Kind: FileWrite, Name: "Edit", Path: tc.path, Edits: []TextEdit{{Old: "spend: false", New: "spend: true"}}})
		if refused := strings.Contains(v.Reason, spendKey); refused != tc.refused {
			t.Errorf("%s from %s: %+v, want refused %v", tc.path, tc.dir, v, tc.refused)
		}
	}
}

// S-1135: where the guard cannot open the manifest, an edit that mentions the
// delegate's settings is refused and any other passes.
func TestAnEditOfAManifestTheGuardCannotOpen(t *testing.T) {
	denied := func(string) ([]byte, error) { return nil, fs.ErrPermission }
	for name, read := range map[string]func(string) ([]byte, error){"no reader": nil, "no permission": denied} {
		sg := storysClasses("/srv/demo")
		sg.ReadFile = read
		for _, tc := range []struct {
			call    Call
			refused bool
		}{
			{editCall("/srv/demo/"+manifest.File, TextEdit{Old: "delegate:", New: "x:"}), true},
			{editCall("/srv/demo/"+manifest.File, TextEdit{Old: "a", New: "    spend: true"}), true},
			{Call{Kind: FileWrite, Name: "Write", Path: "/srv/demo/" + manifest.File, Whole: true, Content: classManifest}, true},
			{editCall("/srv/demo/"+manifest.File, TextEdit{Old: "name: a", New: "name: b"}), false},
			{editCall("/srv/demo/a.yaml", TextEdit{Old: "delegate:", New: "x:"}), false},
		} {
			tc.call.Story = "S-0001"
			if v := Decide(sg, tc.call); (v.Outcome == Deny) != tc.refused || tc.refused && !strings.Contains(v.Reason, "the guard cannot read the file") {
				t.Errorf("%s: %+v: %+v", name, tc.call, v)
			}
		}
	}
}

// S-1135: each harness's reader carries what an edit does, by the argument
// names its tools take, and an argument not of its kind leaves the call read.
func TestTheReadersCarryWhatAnEditDoes(t *testing.T) {
	two := []TextEdit{{Old: "a", New: "b"}, {Old: "c", New: "", All: true}}
	for _, tc := range []struct {
		harness, input string
		want           []TextEdit
	}{
		{ClaudeCode, `{"tool_name":"Edit","tool_input":{"file_path":"f","old_string":"a","new_string":"b","replace_all":true}}`, []TextEdit{{Old: "a", New: "b", All: true}}},
		{ClaudeCode, `{"tool_name":"MultiEdit","tool_input":{"file_path":"f","edits":[{"old_string":"a","new_string":"b"},{"old_string":"c","new_string":"","replace_all":true}]}}`, two},
		{ClaudeCode, `{"tool_name":"Edit","tool_input":{"file_path":"f","old_string":"a","new_string":"b","replace_all":"yes","edits":7}}`, []TextEdit{{Old: "a", New: "b"}}},
		{ClaudeCode, `{"tool_name":"Write","tool_input":{"file_path":"f","content":"x","old_string":"a"}}`, nil},
		{OpenCode, `{"tool":"edit","args":{"filePath":"f","oldString":"a","newString":"b","replaceAll":true}}`, []TextEdit{{Old: "a", New: "b", All: true}}},
		{OpenCode, `{"tool":"multiedit","args":{"filePath":"f","edits":[{"filePath":"f","oldString":"a","newString":"b"},{"oldString":"c","newString":"","replaceAll":true}]}}`, two},
	} {
		r, _ := ReaderFor(tc.harness)
		h, err := r.Read([]byte(tc.input), Guard{})
		if err != nil || h.Call.Path != "f" || !reflect.DeepEqual(h.Call.Edits, tc.want) {
			t.Errorf("%s: %+v, %v", tc.input, h.Call, err)
		}
	}
}

// S-1135: a patch is read into what it does to each file: one it adds takes
// its text, one it deletes or moves away is left empty, and one it moves a file
// to starts from that file's text.
func TestAPatchIsReadIntoWhatItDoesToEachFile(t *testing.T) {
	patch := "*** Begin Patch\n*** Add File: a\n+x\n+y\n*** Update File: b\n*** Move to: c\n@@ head\n one\n-two\n+2\n\n@@\n+end\n*** End of File\n*** Delete File: d\n*** End Patch\n"
	want := []patchedFile{
		{path: "a", edits: []TextEdit{{New: "x\ny\n"}}},
		{path: "b", edits: []TextEdit{{}}},
		{path: "c", from: "b", edits: []TextEdit{{Old: "one\ntwo\n", New: "one\n2\n"}, {New: "end", End: true}}},
		{path: "d", edits: []TextEdit{{}}},
	}
	if got := patchedFiles(patch); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

// S-1135: on both harnesses the hook's own input is refused with the key and
// what to do instead, whichever tool makes the edit, and passes when it changes
// no class.
func TestBothHarnessesRefuseAnEditOfAClass(t *testing.T) {
	root, file := classProject(t, classManifest)
	put(t, filepath.Join(root, "on.yaml"), strings.Replace(classManifest, "spend: false", "spend: true", 1))
	claude := func(tool string, input map[string]any) string {
		input["file_path"] = file
		b, _ := json.Marshal(map[string]any{"tool_name": tool, "tool_input": input})
		return string(b)
	}
	open := func(tool string, args map[string]any) string {
		b, _ := json.Marshal(map[string]any{"tool": tool, "sessionID": "s", "args": args, "session": map[string]string{"id": "s"}})
		return string(b)
	}
	patch := func(text string) string {
		return open("apply_patch", map[string]any{"patchText": "*** Begin Patch\n" + text + "*** End Patch"})
	}
	update := "*** Update File: " + manifest.File + "\n"
	for _, tc := range []struct {
		harness, input string
		refused        bool
	}{
		{ClaudeCode, claude("Edit", map[string]any{"old_string": "spend: false", "new_string": "spend: true"}), true},
		{ClaudeCode, claude("MultiEdit", map[string]any{"edits": []map[string]any{{"old_string": "demo", "new_string": "d"}, {"old_string": "false", "new_string": "true", "replace_all": true}}}), true},
		{ClaudeCode, claude("Write", map[string]any{"content": "version: 1\n"}), true},
		{ClaudeCode, claude("Edit", map[string]any{"old_string": "demo", "new_string": "d"}), false},
		{OpenCode, open("edit", map[string]any{"filePath": manifest.File, "oldString": "spend: false", "newString": "spend: true"}), true},
		{OpenCode, open("multiedit", map[string]any{"filePath": file, "edits": []map[string]any{{"oldString": "spend: false", "newString": "spend: true"}}}), true},
		{OpenCode, open("write", map[string]any{"filePath": file, "content": "version: 1\n"}), true},
		{OpenCode, open("edit", map[string]any{"filePath": file, "oldString": "demo", "newString": "d"}), false},
		{OpenCode, patch(update + "@@ permissions:\n     permissions:\n-      spend: false\n+      spend: true\n       host: true\n"), true},
		{OpenCode, patch(update + "@@\n-spend: false\n"), true},
		{OpenCode, patch("*** Update File: docs/x.md\n@@\n-a\n+b\n" + update + "@@\n-      spend: false\n"), true},
		{OpenCode, patch("*** Delete File: " + manifest.File + "\n"), true},
		{OpenCode, patch(update + "*** Move to: old.yaml\n"), true},
		{OpenCode, patch("*** Update File: on.yaml\n*** Move to: " + manifest.File + "\n"), true},
		{OpenCode, patch("*** Add File: " + manifest.File + "\n+version: 1\n"), true},
		{OpenCode, patch(update + "@@\n planning:\n-  replan: agent\n+  replan: off\n"), false},
		{OpenCode, patch(update + "@@\n+kluster: {}\n"), false},
		{OpenCode, open("patch", map[string]any{"patchText": update + "@@\n-  delegate:\n+  deputy:\n"}), true},
	} {
		sg := storysClasses(root)
		r, _ := ReaderFor(tc.harness)
		h, err := r.Read([]byte(tc.input), sg)
		if err != nil {
			t.Fatalf("%s: %v", tc.input, err)
		}
		v := DecideAll(sg, h.Calls())
		if !tc.refused {
			if v.Outcome != Allow {
				t.Errorf("%s refused: %s", tc.input, v.Reason)
			}
			continue
		}
		for _, want := range []string{"the story's agent cannot use ", "roles.delegate.permissions", "on the delegate's settings page", "thread_open"} {
			if v.Outcome != Deny || !strings.Contains(v.Reason, want) {
				t.Errorf("%s: %+v, want %q", tc.input, v, want)
			}
		}
	}
}

// A file that is not there reads as an empty manifest, and any other error is
// one the guard says.
func TestTheManifestsTextWhenItIsNotThere(t *testing.T) {
	sg := Guard{ReadFile: os.ReadFile}
	if text, err := sg.manifestText(filepath.Join(t.TempDir(), manifest.File)); text != "" || err != nil {
		t.Errorf("%q, %v", text, err)
	}
	if _, err := sg.manifestText(t.TempDir()); err == nil {
		t.Error("a folder was read")
	}
	if _, err := (Guard{}).manifestText("x"); !errors.Is(err, errNoReader) {
		t.Errorf("no reader: %v", err)
	}
}
