package guard

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/workitem"
)

// delegating is a guard in the delegate's session in a project at root that
// has no delegate.md, so that flai's baseline file holds it.
func delegating(root string) Guard {
	return withFlaiScript(Guard{Commands: append(slices.Clone(g.Commands), "activity", "config", "digest", "hostapi", "manifest", "plan", "queue", "serve", "shared", "subproject"),
		Role: RoleDecide, Root: root, Design: "design", Agent: "delegate"})
}

// withFlaiScript is gr in a checkout that tracks scripts/flai.sh, which reads
// as this repository's does.
func withFlaiScript(gr Guard) Guard {
	text, err := readScriptFile(filepath.Join("..", "..", "..", "scripts", "flai.sh"))
	if err != nil {
		panic(err)
	}
	return withScripts(gr, map[string]string{"scripts/flai.sh": string(text)}, "scripts/flai.sh")
}

// delegateTool, delegateShell, and delegateWrite are the delegate's own call
// of a flai tool, a command line, and a harness tool on a file.
func delegateTool(name string, in Args) Call {
	return Call{Role: RoleDecide, Kind: FlaiTool, Tool: name, Args: in}
}

func delegateShell(command string) Call {
	return Call{Role: RoleDecide, Kind: Shell, Command: command}
}

func delegateWrite(tool, file string) Call {
	return Call{Role: RoleDecide, Kind: FileWrite, Name: tool, Path: file}
}

// delegateReads are calls that read, which the delegate and its sub-agents
// make alike.
func delegateReads() []Call {
	return []Call{
		{Role: RoleDecide, Kind: Other, Name: "Read"}, {Role: RoleDecide, Kind: Other, Name: "Grep"}, {Role: RoleDecide, Kind: Other, Name: "Glob"},
		delegateTool("prime", Args{}), delegateTool("board", Args{}), delegateTool("item_get", Args{ID: "S-0001"}),
		delegateTool("doc_get", Args{}), delegateTool("doc_search", Args{}), delegateTool("thread_get", Args{ID: "TH-0001"}), delegateTool("who_touches", Args{}),
		delegateShell("flai prime --role decide"), delegateShell("flai board --json && flai show S-0001"), delegateShell("flai thread show TH-0001"),
		delegateShell("flai check --strict && flai verify S-0001 --last --json && flai test --manual"), delegateShell("flai release --evaluate --require-met --json && flai promote --limit 3 --candidates && flai plan --candidates"), delegateShell("cd design && flai board"), delegateShell("ls $HOME ${HOME}/x && env X=-i flai board"), delegateShell("printenv FLAI_REASONS; flai board"),
		delegateShell(`grep -rn "flai {" design/*.md | head -5; find design -name '*flai*' -exec grep -l x {} +`),
		delegateShell("grep -rn x --include=*.{go,md} flai; cat <<'EOF' | head -1\nit's `this` and $(that)\nEOF"),
		delegateShell(`for id in TH-0001 TH-0002; do git log -1 --format=%h -- "wip/threads/$id"*; done; [ -f x ] || ls design/{adrs,issues}`),
		delegateShell(`flai board --json | jq '.items[] | select(.id == "S-0001")' && git log --format=%h -3`),
		delegateShell("flai issue list --json"), delegateShell("flai criteria list S-0001"), delegateShell("flai doc show design/x.md --heading Goal"),
		delegateShell("git status && git log -1 && git diff main"), delegateShell("git show HEAD:README.md | head -5"),
		delegateShell("grep -rn delegate design > /tmp/found 2>&1"),
	}
}

// delegateIssueLines are the command lines the delegate's file lists.
var delegateIssueLines = []string{
	`flai issue new "The same question comes back" --class efficiency --note "TH-0001, TH-0002"`,
	"flai issue bump I-0001 --note TH-0003", "flai issue story I-0001",
	"flai issue new x --class efficiency --note 'The role file says `$(date)` [twice].' && flai issue bump I-0001 --note=\"See [TH-0001]?\"",
	`flai issue new "Why does flai ask {twice}?" --class efficiency --note 'It costs $5 a run, as [TH-0001] says.'`,
	"scripts/flai.sh issue story I-0001 --epic E-0001",
}

// delegateWrites are the writes the delegate's file lists.
func delegateWrites() []Call {
	calls := []Call{
		delegateTool("activity_log", Args{}),
		delegateTool(ThreadDecide, Args{ID: "TH-0001", Source: "design/adrs/0433-x.md"}),
		delegateShell(`flai thread decide TH-0001 --confirm --verdict "Build it." --class scope --reason "It comes first."`),
		delegateShell(`scripts/flai.sh thread decide TH-0001 --answer 'Use $HOME.' --verdict "One." --class routine --passed-over "Two" --reason "Why." --source "design/x.md#A heading"`),
		// S-1137: the forms a permission prompt, a waiver ask, and a request
		// for an acceptance take
		delegateShell(`flai thread decide TH-0001 --allow --verdict "It may." --reason "The story asks for it."`),
		delegateShell(`flai thread decide TH-0001 --deny --verdict "It may not." --reason "It widens the tools."`),
		delegateShell(`flai thread decide TH-0001 --waive 2 --waive 3 --verdict "Waived." --reason "Only the host shows them."`),
		delegateShell(`flai --json thread decide TH-0001 --waive 2,3 --verdict "Waived." --reason "Only the host shows them."`),
		delegateShell(`flai thread decide TH-0001 --accept --commit 4f1c2d9a7b30 --verdict "It may land." --reason "I read it."`),
		delegateTool("issue_new", Args{}), delegateTool("issue_bump", Args{ID: "I-0001"}), delegateTool("issue_story", Args{ID: "I-0001"}),
	}
	for _, line := range delegateIssueLines {
		calls = append(calls, delegateShell(line))
	}
	return calls
}

// delegateRefusal is a call the delegate is refused. ruled says that a rule on
// every session flai serve starts refuses it, before the role's file is read,
// and words the refusal.
type delegateRefusal struct {
	name  string
	call  Call
	ruled bool
}

// delegateRefusals are the writes the delegate is refused, but those of a
// file, in the order of S-1134's list: by MCP tool and by command.
func delegateRefusals() []delegateRefusal {
	return []delegateRefusal{
		{"open a thread", delegateTool("thread_open", Args{ID: "S-0001"}), false},
		{"open a thread by command", delegateShell(`flai thread new "Which" "Which one?" --on S-0001`), false},
		{"answer a thread", delegateTool("thread_reply", Args{ID: "TH-0001"}), false},
		{"answer a thread citing a source", delegateTool("thread_reply", Args{ID: "TH-0001", Source: "ADR-0433"}), false},
		{"answer a thread by command", delegateShell("flai thread reply TH-0001 yes"), false},
		{"answer a thread as itself", delegateShell("flai thread reply TH-0001 yes --by delegate"), false},
		{"answer a thread as the operator", delegateShell("flai thread reply TH-0001 yes --by alex"), false},
		{"recommend on a thread", delegateTool("thread_reply", Args{ID: "TH-0001", Recommendation: true}), false},
		{"recommend on a thread by command", delegateShell("flai thread reply TH-0001 yes --recommend"), false},
		{"confirm a recommendation", delegateShell("flai thread confirm TH-0001"), true},
		{"resolve a thread", delegateTool("thread_resolve", Args{ID: "TH-0001"}), false},
		{"resolve a thread by command", delegateShell("flai thread resolve TH-0001"), false},

		{"make a story", delegateTool("item_new", Args{Type: "story"}), false},
		{"make a draft story of no issue", delegateTool("item_new", Args{Type: "story", Draft: true}), false},
		{"make a draft story of no issue by command", delegateShell("flai story new x --draft"), false},
		{"make an epic by command", delegateShell("flai epic new x"), false},
		{"make a task by command", delegateShell("flai task new --story S-0001 x"), false},
		{"edit an item", delegateTool("item_edit", Args{ID: "S-0001", Fields: []string{"id", "title"}}), false},
		{"edit an item by command", delegateShell("flai edit S-0001 --title x"), false},
		{"finalize a draft", delegateTool("item_edit", Args{ID: "S-0001", Fields: []string{"draft", "id"}}), false},
		{"finalize a draft by command", delegateShell("flai edit S-0001 --no-draft"), false},
		{"give a cost of delay", delegateTool("item_edit", Args{ID: "S-0001", Fields: []string{"cost_of_delay", "id"}, CostOfDelay: map[string]json.RawMessage{"revenue_per_week": json.RawMessage("5")}}), false},
		{"widen an item's touches", delegateShell("flai touches S-0001 --add flai/x.go"), false},
		{"move an item", delegateTool("item_move", Args{ID: "S-0001", To: Ready}), false},
		{"move an item to backlog", delegateTool("item_move", Args{ID: "S-0001", To: Backlog}), false},
		{"move an item by command", delegateShell("flai move S-0001 ready"), false},
		{"block an item", delegateShell("flai block S-0001 --reason x"), false},
		{"start a story", delegateTool("story_start", Args{Story: "S-0001"}), false},
		{"start the planner", delegateTool("plan", Args{ID: "S-0001"}), false},
		{"start the planner by command", delegateShell("flai plan S-0001"), false},
		{"file an issue on a story's branch", delegateTool("issue_new", Args{Story: "S-0001", Commit: true}), false},
		{"file an issue for a story", delegateTool("issue_new", Args{Story: "S-0001"}), false},
		{"count an issue with a commit", delegateTool("issue_bump", Args{ID: "I-0001", Commit: true}), false},
		{"draft a story from a story's worktree", delegateTool("issue_story", Args{ID: "I-0001", Story: "S-0001"}), false},
		{"file an issue on a story's branch by command", delegateShell("flai issue new x --class defect --story S-0001 --commit"), false},
		{"file an issue for a story by command", delegateShell("flai issue new x --class defect --story=S-0001"), false},
		{"count an issue with a commit by command", delegateShell("flai issue bump I-0001 --commit=true"), false},
		{"count an issue with a commit of its own", delegateShell("flai issue bump I-0001 --autocommit"), false},
		{"file an issue in another project", delegateShell("flai issue new x --class defect --upstream"), false},
		{"draft a story from a story's worktree by command", delegateShell("flai issue story I-0001 --story S-0001"), false},
		{"draft a story with a commit", delegateShell("flai issue story I-0001 --autocommit"), false},
		{"file an issue in a story's worktree", delegateShell("cd .flai-cache/worktrees/S-0001 && flai issue new x --class defect"), false},
		{"count an issue in another project", delegateShell("cd /srv/other && flai issue bump I-0001"), false},
		{"draft a story in a folder a variable names", delegateShell(`cd "$there"; flai issue story I-0001`), false},
		{"file an issue elsewhere in a shell's script", delegateShell(`bash -c "cd /srv/other && flai issue new x --class defect"`), false},
		{"file an issue elsewhere through env", delegateShell("env -C .flai-cache/worktrees/S-0001 flai issue new x --class defect"), false},
		{"file an issue elsewhere through env's joined flags", delegateShell("env -vC /srv/other flai issue new x --class defect"), false},
		{"file an issue elsewhere through env's flag cut short", delegateShell("env --chd=/srv/other flai issue new x --class defect"), false},
		{"run the tests with the flag as another's value", delegateShell("flai test --all --config --manual"), false},
		{"run a suite with the flag as its name", delegateShell("flai test --suite --manual"), false},
		{"run a story's suites with the flag as another's value", delegateShell("flai verify S-0001 --over --last"), false},
		{"publish with the read's flag as another's value", delegateShell("flai release --pending --deliver --evaluate"), false},
		{"start the planner with the read's flag as an argument", delegateShell("flai plan -- --candidates"), false},
		{"publish with the read's flag taken back by a substitution", delegateShell("flai release --pending --evaluate $(echo --evaluate=false)"), false},
		{"publish with the read's flag taken back by backticks", delegateShell("flai release --pending --evaluate `echo --evaluate=false`"), false},
		{"rewrite the generated files by a substitution", delegateShell("flai check $(echo --fix)"), false},
		{"rewrite the generated files by a brace expansion", delegateShell("flai check {--fix,}"), false},
		{"rewrite the generated files by a brace expansion another word quotes", delegateShell("echo '{--fix,}'; flai check {--fix,}"), false},
		{"rewrite the generated files by a variable of two words", delegateShell("X='S-0001 --fix'; flai check --story $X"), false},
		{"rewrite the generated files by a variable in quotes", delegateShell(`read X < /tmp/x; flai check "$X"`), false},
		{"rewrite the generated files by xargs", delegateShell("echo --fix | xargs flai check"), false},
		{"rewrite the generated files in a shell's script", delegateShell(`bash -c 'flai check {--fix,}'`), false},
		{"read on another configuration by a brace expansion", delegateShell("flai board {--config,/tmp/new.json}"), false},
		{"count an issue with a commit by a brace expansion", delegateShell("flai issue bump I-0001 {--commit,}"), false},
		{"file an issue in another project by a brace expansion", delegateShell("flai issue new x --class defect {--upstream,}"), false},
		{"resolve a thread by a brace expansion", delegateShell("flai {thread,resolve} TH-0001"), false},
		{"resolve a thread by a brace expansion of the program", delegateShell("{flai,thread} resolve TH-0001"), false},
		{"resolve a thread by a glob of the program", delegateShell("scripts/fl?i.sh thread resolve TH-0001"), false},
		{"resolve a thread by a substitution of the program", delegateShell("$(echo flai) thread resolve TH-0001"), false},
		{"resolve a thread by a variable that names flai", delegateShell("F=flai; $F {thread,resolve} TH-0001"), false},
		{"rewrite the generated files by a substituted command", delegateShell("flai $(echo check) --fix"), false},
		{"move an item by a variable", delegateShell(`flai "$C" S-0001 ready`), false},
		{"rewrite the generated files by xargs and a variable", delegateShell("F=flai; echo --fix | xargs $F check"), false},
		{"commit by a brace expansion", delegateShell("git {commit,} -m x"), false},
		{"commit by a variable", delegateShell("git $X -m x"), false},
		{"commit by a substitution", delegateShell("git $(echo commit) -m x"), false},
		{"write a file by git", delegateShell("git diff --output=README.md"), false},
		{"write a file by git and a brace expansion", delegateShell("git log {--output=README.md,}"), false},
		{"write a file by git and a variable", delegateShell("X='-1 --output=README.md'; git log $X"), false},
		{"write a file by sort and a brace expansion", delegateShell("sort {-o,README.md} x"), false},
		{"rewrite the generated files between two comments", delegateShell("flai board #'\nflai check `echo --fix` #'"), false},
		{"rewrite the generated files after an escaping quote", delegateShell("echo $'a'; flai check `echo --fix`; echo 'b'"), false},
		{"rewrite the generated files after a heredoc's quote", delegateShell("sh <<EOF\necho \"it's\"\nEOF\nflai check `echo --fix` '' #'"), false},
		{"resolve a thread in a heredoc's substitution", delegateShell("cat <<EOF\nit's $(flai thread resolve TH-0001) isn't\nEOF"), false},
		{"resolve a thread after an escaping quote", delegateShell(`echo $'\''; flai thread resolve TH-0001 #'`), false},
		{"write a file by git and a brace expansion in a flag", delegateShell("git log --outpu{t,t}=README.md"), false},
		{"write a file by git and a brace sequence in a flag", delegateShell("git log --outpu{t..t}=README.md"), false},
		{"write a file by git and nested braces in a flag", delegateShell("git log --outpu{{t,t},t}=README.md"), false},
		{"write a file by git and a variable in a flag", delegateShell("git log --output$x=README.md"), false},
		{"read in no home, joined", delegateShell("env -uHOME flai board"), false},
		{"publish with the read's flag after an unset variable", delegateShell("flai release --pending --deliver $UNSET --evaluate"), false},
		{"publish with the read's flag after a brace expansion", delegateShell("flai release {--pending,--deliver} --evaluate"), false},
		{"file an issue as nobody", delegateShell("env -u FLAI_AGENT flai issue new x --class defect"), false},
		{"read in no home", delegateShell("env -u HOME flai board"), false},
		{"read in a home taken away", delegateShell("unset HOME && flai board"), false},
		{"read in an empty environment", delegateShell("env -u X -i PATH=/usr/bin flai board"), true},
		{"read in another home", delegateShell("HOME=/tmp/home flai board"), false},
		{"read on another configuration", delegateShell("flai serve mcp show --config /tmp/new.json"), false},
		{"read on another configuration by variable", delegateShell("FLAI_CONFIG=/tmp/new.json flai board"), false},
		{"file an issue as somebody else", delegateShell("env FLAI_AGENT=alex flai issue new x --class defect"), false},
		{"run the project's tests", delegateTool("test", Args{}), false},
		{"run the project's tests by command", delegateShell("flai test --all"), false},
		{"run a tier by command", delegateShell("flai test gateway"), false},
		{"rewrite the generated files", delegateShell("flai check --fix"), false},
		{"file the check's findings", delegateShell("flai check --story S-0001 --record-issues"), false},
		{"run a story's suites", delegateShell("flai verify S-0001"), false},
		{"run a story's suites, not its last result", delegateShell("flai verify S-0001 --last=false"), false},
		{"rebase a story", delegateShell("flai verify S-0001 --sync-only"), false},
		{"ask for a story's close-out", delegateShell("flai verify S-0001 --job -m x"), false},
		{"close an issue", delegateTool("issue_close", Args{ID: "I-0001"}), false},
		{"close an issue by command", delegateShell("flai issue close I-0001 --reason x"), false},

		{"tick a criterion", delegateTool("criteria_tick", Args{ID: "S-0001"}), false},
		{"tick a criterion by command", delegateShell("flai criteria tick S-0001 1"), false},
		{"waive a criterion", delegateShell("flai criteria waive S-0001 1 --reason x"), true},
		{"end a waiver", delegateShell("flai criteria unwaive S-0001 1"), true},

		{"accept a story", delegateTool(Accept, Args{ID: "S-0001"}), false},
		{"accept a story by command", delegateShell("flai accept S-0001 --by delegate"), false},
		{"move a story to done", delegateTool("item_move", Args{ID: "S-0001", To: workitem.Done}), false},
		{"move a story to done by command", delegateShell("flai move S-0001 done --by delegate"), false},
		{"enqueue a story", delegateTool(QueueAdd, Args{Story: "S-0001"}), false},
		{"enqueue a story by command", delegateShell("flai queue add S-0001"), false},

		{"publish", delegateTool(ReleasePublish, Args{}), false},
		{"publish by command", delegateShell("flai release --pending"), false},
		{"push by command", delegateShell("flai push --pending"), false},

		{"change a manifest setting", delegateShell("flai manifest set roles.delegate.after=1m"), false},
		{"change a sub-project", delegateTool(SubprojectEdit, Args{}), false},
		{"change a sub-project by command", delegateShell("flai subproject add web --kind go"), false},
		{"change the shared paths", delegateTool(SharedPathsEdit, Args{}), true},
		{"change the shared paths by command", delegateShell("flai shared add design/x.md"), true},
		{"change the host's configuration", delegateShell("flai config set author x"), true},

		{"turn a host action on", delegateShell("flai serve enable delegate"), true},
		{"turn a host action off", delegateShell("flai serve disable orchestrate"), true},
		{"ask the host API for a write", delegateShell("flai hostapi item.move"), false},

		{"commit", delegateShell("git commit -m x"), false},
		{"stage", delegateShell("git add -A"), false},
		{"push with git", delegateShell("git push origin main"), false},
		{"switch branch", delegateShell("git switch -c x"), false},
		{"tag", delegateShell("git tag v1"), false},
		{"commit in a story's worktree", delegateShell("git -C .flai-cache/worktrees/S-0001 commit -m x"), false},

		{"a write behind a read", delegateShell("flai board && flai move S-0001 ready"), false},
		{"a write in a shell's script", delegateShell(`bash -c "flai thread resolve TH-0001"`), false},
	}
}

// delegateFileWrites are the delegate's writes of a file: by the harness's tools, a
// file of the project at root in any folder, and from the shell, a
// redirection of an issue command its file lists among them.
func delegateFileWrites(root string) (tools []Call, shell []Call) {
	for _, tool := range []string{"Edit", "MultiEdit", "Write", "NotebookEdit"} {
		tools = append(tools, delegateWrite(tool, filepath.Join(root, "design", "system", "x.md")))
	}
	for _, file := range []string{"README.md", "design/workflows/roles/delegate.md", "design/issues/I-0001-x.md", "wip/agents/delegate.md", "system-flow.yaml", ".flai-cache/worktrees/S-0001/README.md", "/etc/hosts"} {
		tools = append(tools, delegateWrite("Write", file))
	}
	for _, line := range []string{
		"echo x > README.md", "flai board --json > board.json", "flai issue new x --class defect > design/issues/x.md", "flai issue story I-0001 >> notes.md",
		"sed -i s/a/b/ system-flow.yaml", "tee wip/agents/delegate.md < /tmp/x", "cp /tmp/x design/workflows/roles/delegate.md", "rm -rf wip/threads",
		`python3 -c "open('x.md', 'w').write('x')"`,
	} {
		shell = append(shell, delegateShell(line))
	}
	return tools, shell
}

// T-4875, ADR-0433 §3: the delegate, FLAI_ROLE=decide, is a built-in role held
// to its role file, flai's baseline when the project has none. It reads, logs
// with activity_log, files and counts an issue, and makes a draft story of
// one, by MCP tool and by command.
func TestTheDelegateReadsLogsFilesIssuesAndDraftsAStoryOfOne(t *testing.T) {
	if !BuiltInFromFile(RoleDecide) || !HeldByFile(RoleDecide) || !DefinedRole(RoleDecide) {
		t.Fatal("the delegate is not a built-in role held to its file")
	}
	baseline := delegating(t.TempDir())
	project := baseline
	project.RoleFile = builtInFile(t, "delegate")
	for _, gr := range []Guard{baseline, project} {
		for _, c := range append(delegateReads(), delegateWrites()...) {
			if v := Decide(gr, c); v.Outcome != Allow {
				t.Errorf("own file %v: %s %s%s refused: %s", gr.RoleFile != nil, c.Name, c.Tool, c.Command, v.Reason)
			}
		}
	}
}

// T-4875, ADR-0433 §3: the delegate is refused every other write, by MCP tool
// and by command, whatever permissions the manifest gives. A refusal of its
// file's names the role and the call, and tells it to leave the thread to the
// operator and say so with activity_log, never to open a thread.
func TestTheDelegateIsRefusedEveryOtherWrite(t *testing.T) {
	root := t.TempDir()
	baseline := delegating(root)
	project := baseline
	project.RoleFile = builtInFile(t, "delegate")
	permitted := project
	permitted.Permissions, permitted.RolePermissions = allOn, manifest.Permissions{PromoteToReady: true, AnswerThreads: manifest.AnswerAutonomous, AcceptReviews: true, Publish: true, FinalizeDrafts: true}
	refusals := delegateRefusals()
	tools, shell := delegateFileWrites(root)
	for _, c := range append(tools, shell...) {
		refusals = append(refusals, delegateRefusal{"write a file", c, false})
	}
	for _, gr := range []Guard{baseline, project, permitted} {
		for _, c := range refusals {
			v := Decide(gr, c.call)
			if v.Outcome != Deny || !strings.Contains(v.Reason, " cannot ") {
				t.Errorf("%s: %+v: %+v, want a refusal", c.name, c.call, v)
				continue
			}
			if c.ruled {
				continue
			}
			if !strings.HasPrefix(v.Reason, "the role delegate cannot ") || !strings.Contains(v.Reason, ". "+leaveThread+" (") || !strings.HasSuffix(v.Reason, "ADR-0433).") || strings.Contains(v.Reason, askOperatorOnRole) {
				t.Errorf("%s: %q, want a refusal that leaves the thread to the operator", c.name, v.Reason)
			}
			if v.Needs != "" {
				t.Errorf("%s: a setting would allow it: %s", c.name, v.Needs)
			}
		}
	}
	want := "the role delegate cannot call thread_open: its role file lists no such call. Leave the thread to the operator, say so with activity_log, and do not work around it (design/workflows/roles/delegate.md, ADR-0433)."
	if v := Decide(project, delegateTool("thread_open", Args{ID: "S-0001"})); v.Reason != want {
		t.Errorf("thread_open: %q, want %q", v.Reason, want)
	}
}

// T-4875: the project's own delegate.md holds the role in place of flai's
// baseline copy: a call left out of it is refused.
func TestTheDelegateIsHeldToTheProjectsOwnFile(t *testing.T) {
	narrower := delegating(t.TempDir())
	narrower.RoleFile = builtInFile(t, "delegate", "  - issue_story\n", "", "  - flai issue story\n", "")
	for _, c := range []Call{delegateTool("issue_story", Args{ID: "I-0001"}), delegateShell("flai issue story I-0001")} {
		if v := Decide(narrower, c); v.Outcome != Deny || !strings.Contains(v.Reason, "its role file lists no such call. "+leaveThread) {
			t.Errorf("%s%s left out of the file: %+v", c.Tool, c.Command, v)
		}
	}
	if v := Decide(narrower, delegateTool("issue_bump", Args{ID: "I-0001"})); v.Outcome != Allow {
		t.Errorf("issue_bump, which the file lists: %s", v.Reason)
	}
}

// T-4875: a sub-agent of the delegate's reads as it does and is refused its
// writes, those the delegate's file lists among them.
func TestTheDelegatesSubAgentsAreRefusedItsWrites(t *testing.T) {
	gr := delegating(t.TempDir())
	gr.ReadOnly = func(agentType string) bool { return agentType == "explorer" }
	for _, who := range []string{"explorer", "general-purpose"} {
		as := func(c Call) Call {
			c.Subagent, c.Agent = true, who
			return c
		}
		for _, c := range delegateReads() {
			if v := Decide(gr, as(c)); v.Outcome != Allow {
				t.Errorf("%s: %s %s%s refused: %s", who, c.Name, c.Tool, c.Command, v.Reason)
			}
		}
		refusals := delegateRefusals()
		for _, c := range delegateWrites() {
			refusals = append(refusals, delegateRefusal{"a write of the delegate's", c, false})
		}
		tools, shell := delegateFileWrites(gr.Root)
		for _, c := range append(tools, shell...) {
			refusals = append(refusals, delegateRefusal{"write a file", c, false})
		}
		for _, c := range []Call{delegateTool(ADRNew, Args{}), delegateTool(ADRNew, Args{Commit: true}), delegateShell("flai adr new x"), delegateShell("flai adr topics ADR-0001 --add x")} {
			refusals = append(refusals, delegateRefusal{"write an ADR", c, false})
		}
		for _, c := range refusals {
			if v := Decide(gr, as(c.call)); v.Outcome != Deny || !strings.Contains(v.Reason, "a sub-agent ("+who+") cannot ") {
				t.Errorf("%s: %s: %+v: %+v, want a refusal", who, c.name, c.call, v)
			}
		}
	}
}

// T-4875: a delegate whose project file does not parse reads and is refused
// every write, the ones its baseline file lists among them, naming the file
// and flai check. It does not fall back on the baseline file.
func TestTheDelegateWhoseFileDoesNotParseFailsClosed(t *testing.T) {
	root := t.TempDir()
	problem := "design/workflows/roles/delegate.md does not parse: front matter does not parse; run flai check"
	broken := delegating(root)
	broken.RoleProblem = problem
	for _, c := range delegateReads() {
		if v := Decide(broken, c); v.Outcome != Allow {
			t.Errorf("read %s %s%s refused: %s", c.Name, c.Tool, c.Command, v.Reason)
		}
	}
	writes := delegateWrites()
	for _, c := range delegateRefusals() {
		if !c.ruled {
			writes = append(writes, c.call)
		}
	}
	tools, shell := delegateFileWrites(root)
	for _, c := range slices.Concat(writes, tools, shell) {
		v := Decide(broken, c)
		if v.Outcome != Deny || !strings.HasPrefix(v.Reason, "the role delegate cannot ") || !strings.Contains(v.Reason, ": "+problem+". "+fixesRoleFile) {
			t.Errorf("%+v: %+v, want a refusal that names the file", c, v)
		}
	}
}

// S-1134, ADR-0433 §3: flai writes an issue in the project of the folder it
// runs in, so the delegate's issue commands pass only on a line that stays in
// the main checkout's root, or comes back to it, wherever the session stands.
func TestTheDelegatesIssueCommandsRunInTheMainCheckoutsRoot(t *testing.T) {
	root := t.TempDir()
	const file = "flai issue new x --class defect"
	for _, c := range []struct {
		name, dir, line string
		want            Outcome
	}{
		{"at the root", root, file, Allow},
		{"at the root, to the root", root, "cd " + root + " && " + file, Allow},
		{"in a worktree", filepath.Join(root, ".flai-cache", "worktrees", "S-0001"), file, Deny},
		{"in a worktree, to the root", filepath.Join(root, ".flai-cache", "worktrees", "S-0001"), "cd " + root + " && " + file, Allow},
		{"in another project", t.TempDir(), file, Deny},
		{"in another project, to the root", t.TempDir(), "cd " + root + " && " + file, Allow},
		{"at the root, to a folder of it", root, "cd design && " + file, Deny},
		{"at the root, to a worktree after it", root, file + " && cd .flai-cache/worktrees/S-0001", Deny},
	} {
		gr := delegating(root)
		gr.Dir = c.dir
		v := Decide(gr, delegateShell(c.line))
		if v.Outcome != c.want {
			t.Errorf("%s: %q: %+v, want %v", c.name, c.line, v, c.want)
		}
		if c.want == Deny && (!strings.Contains(v.Reason, "begins with cd "+root+" &&") || strings.Contains(v.Reason, "the assistant")) {
			t.Errorf("%s: %q does not say where to run it", c.name, v.Reason)
		}
	}
}

// S-1134: the delegate and its sub-agents run no script file, whatever it
// holds, but the project's own scripts/flai.sh, whose words are judged as
// flai's.
func TestTheDelegateRunsNoScriptFileButTheProjectsFlai(t *testing.T) {
	root := t.TempDir()
	gr := delegating(root)
	flai, _ := gr.ReadScript("scripts/flai.sh")
	gr = withScripts(gr, map[string]string{
		"scripts/flai.sh": string(flai), "/tmp/flai.sh": "#!/bin/sh\nflai board\n", "/tmp/bare": "flai board\n",
		"/tmp/reads.sh": "#!/bin/sh\nflai board --json\n", "scripts/close-out.sh": "#!/bin/sh\nflai board\n", "/tmp/reads.py": "print(1)\n",
	}, "scripts/flai.sh", "scripts/close-out.sh")
	for line, want := range map[string]Outcome{
		"scripts/flai.sh board --json":           Allow,
		"scripts/flai.sh --json show S-0001":     Allow,
		"sh scripts/flai.sh board":               Allow,
		"scripts/flai.sh thread resolve TH-0001": Deny,
		"scripts/flai.sh check {--fix,}":         Deny,
		"bash /tmp/reads.sh":                     Deny,
		"/tmp/reads.sh":                          Deny,
		"/tmp/bare":                              Deny,
		". /tmp/reads.sh":                        Deny,
		"/tmp/flai.sh board":                     Deny,
		"python3 /tmp/reads.py":                  Deny,
		"scripts/close-out.sh S-0001":            Deny,
		"bash -c 'flai board'":                   Allow,
		"sh <<'EOF'\nflai board\nEOF":            Allow,
		"sh <<'EOF'\nflai check {--fix,}\nEOF":   Deny,
	} {
		c := delegateShell(line)
		by := c
		by.Subagent, by.Agent = true, "general-purpose"
		for who, c := range map[string]Call{"the delegate": c, "its sub-agent": by} {
			if v := Decide(gr, c); v.Outcome != want {
				t.Errorf("%s: %s: %+v, want %v", who, line, v, want)
			}
		}
	}
}

// T-4875: with no root, as when its project cannot be read, flai's baseline
// file holds the delegate: it reads, and decides a thread and files an issue
// with flai's MCP tools alone, since the guard cannot tell where a command runs. It edits no file.
func TestTheDelegateWithNoProjectIsHeldToTheBaselineFile(t *testing.T) {
	gr := withFlaiScript(Guard{Commands: g.Commands, Role: RoleDecide})
	for _, c := range append(delegateReads(), delegateWrites()...) {
		v := Decide(gr, c)
		if decides := strings.Contains(c.Command, " thread decide "); decides || c.Kind == Shell && slices.Contains(delegateIssueLines, c.Command) {
			if v.Outcome != Deny || !strings.Contains(v.Reason, "use the flai MCP tool"+map[bool]string{true: " thread_decide", false: "s issue_new"}[decides]) {
				t.Errorf("%s: %+v, want a refusal that names the MCP tools", c.Command, v)
			}
		} else if v.Outcome != Allow {
			t.Errorf("%s %s%s refused: %s", c.Name, c.Tool, c.Command, v.Reason)
		}
	}
	for _, c := range []Call{delegateWrite("Write", "/x/README.md"), delegateShell("echo x > README.md"), delegateTool("thread_reply", Args{ID: "TH-0001"}), delegateShell("git commit -m x")} {
		if v := Decide(gr, c); v.Outcome != Deny || !strings.Contains(v.Reason, leaveThread) {
			t.Errorf("%+v: %+v, want a refusal", c, v)
		}
	}
}

// S-1137: the delegate waives in its decision alone, so the refusal of flai
// criteria waive names thread_decide and sends it to no thread of its own.
func TestTheDelegateIsToldHowItWaives(t *testing.T) {
	gr := delegating(t.TempDir())
	for _, line := range []string{"flai criteria waive S-0001 1 --reason x", "flai criteria unwaive S-0001 1"} {
		v := Decide(gr, delegateShell(line))
		if v.Outcome != Deny || !strings.Contains(v.Reason, "flai criteria waive and unwaive are the operator's") || !strings.Contains(v.Reason, "thread_decide with waive") || strings.Contains(v.Reason, "thread_open") {
			t.Errorf("%s: %+v", line, v)
		}
	}
}
