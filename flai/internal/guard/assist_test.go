package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
	"github.com/bytepunx/system-flow/flai/internal/roles"
)

// assisting is a guard in a turn of the assistant's that flai serve started,
// held to flai's baseline role file, under the permissions p and those the
// operator allowed for the message.
func assisting(p manifest.Permissions, allowed ...string) Guard {
	return Guard{Commands: append(slices.Clone(g.Commands), "assistant", "checks", "criteria", "file", "forge", "hostapi", "import", "kluster", "manifest", "order", "plan", "serve"),
		Role: RoleAssist, Served: true, Agent: "assistant-c1", Design: "design", Docs: "docs", Wip: "wip", RolePermissions: p, Allowed: allowed, ImportRoots: []string{"/srv/repos", "/srv/more"},
		Root: "/srv/demo", GitDir: gitDirs, Folder: func(p string) bool { return !strings.HasSuffix(p, ".tgz") },
		ReadScript: func(name string) ([]byte, error) {
			text, ok := map[string]string{
				"scripts/flai.sh":   "#!/bin/sh\nexec bin/flai \"$@\"\n",
				"scripts/report.sh": "#!/usr/bin/env bash\ndate\n",
				"/tmp/seed.sh":      "#!/bin/sh\necho seeded\n",
				"/tmp/host.sh":      "#!/bin/sh\nflai serve enable kluster\n",
				"/tmp/commit.sh":    "#!/bin/sh\ngit commit -am x\n",
				"/usr/bin/env-tool": "\x7fELF",
				"/tmp/tool":         "#!/usr/bin/env python3\nprint(1)\n",
			}[name]
			if !ok {
				return nil, fs.ErrNotExist
			}
			return []byte(text), nil
		},
		ProjectScript: func(name string) bool { return strings.HasPrefix(name, "scripts/") }}
}

// gitDirs stands for git's answer: /srv/demo is the project, with a story's
// worktree in it and one at /srv/wt, and any other folder in /srv but
// /srv/plain is in a repository of its own.
func gitDirs(folder string) (string, error) {
	switch {
	case strings.HasPrefix(folder, "/srv/demo"), strings.HasPrefix(folder, "/srv/wt"):
		return "/srv/demo/.git", nil
	case folder == "/srv/module":
		return "/srv/demo/.git/modules/m", nil
	case folder == "/srv/plain" || !strings.HasPrefix(folder, "/srv/"):
		return "", errors.New("not a git repository")
	}
	return folder + "/.git", nil
}

// with is the permissions with the one named on.
func with(t *testing.T, name string) manifest.Permissions {
	t.Helper()
	var p manifest.Permissions
	on := map[string]*bool{
		manifest.PermitUseKluster: &p.UseKluster, manifest.PermitManageDeployments: &p.ManageDeployments, manifest.PermitRunScripts: &p.RunScripts, manifest.PermitRunCommands: &p.RunCommands, manifest.PermitImportProjects: &p.ImportProjects, manifest.PermitPublishRepos: &p.PublishRepos,
		manifest.PermitCommitRepos: &p.CommitRepos, manifest.PermitPublishPackages: &p.PublishPackages, manifest.PermitEditDocuments: &p.EditDocuments,
		manifest.PermitPlanBacklogEpics: &p.PlanBacklogEpics, manifest.PermitPlanBacklogStories: &p.PlanBacklogStories, manifest.PermitSetCostOfDelay: &p.SetCostOfDelay,
		manifest.PermitFinalizeDrafts: &p.FinalizeDrafts, manifest.PermitPromoteToReady: &p.PromoteToReady, manifest.PermitOrderReady: &p.OrderReady,
	}[name]
	if on == nil {
		t.Fatalf("%s is no permission of the assistant's", name)
	}
	*on = true
	return p
}

// assistantCalls are calls each of the assistant's permissions allows.
var assistantCalls = map[string][]Call{
	manifest.PermitUseKluster: {
		{Kind: Shell, Command: "flai kluster up"}, {Kind: Shell, Command: "flai kluster down --yes"}, {Kind: Shell, Command: "flai kluster env S-0007"},
		{Kind: Shell, Command: "flai kluster exec S-0007 -- kubectl get pods"}, {Kind: Shell, Command: "flai kluster log S-0007 --step deploy"},
	},
	manifest.PermitManageDeployments: {
		{Kind: Shell, Command: "flai kluster deploy S-0007"}, {Kind: Shell, Command: "flai kluster deploy S-0007 --job"}, {Kind: Shell, Command: "flai kluster promote"},
		{Kind: Shell, Command: "flai kluster teardown S-0007 --yes"}, {Kind: Shell, Command: "flai checks run S-0007 --job"},
		{Kind: FlaiTool, Tool: KlusterDeploy, Args: Args{Story: "S-0007"}}, {Kind: FlaiTool, Tool: KlusterChecks, Args: Args{Story: "S-0007"}}, {Kind: FlaiTool, Tool: KlusterTeardown, Args: Args{Story: "S-0007"}},
	},
	manifest.PermitRunScripts: {
		{Kind: Shell, Command: "scripts/report.sh"}, {Kind: Shell, Command: "bash scripts/report.sh --all"}, {Kind: Shell, Command: "bash /tmp/seed.sh"},
		{Kind: Shell, Command: ". /tmp/seed.sh"}, {Kind: Shell, Command: "timeout 60 /tmp/seed.sh"}, {Kind: Shell, Command: "cat > /tmp/new.sh && /tmp/new.sh"},
		{Kind: Shell, Command: "python3 build.py"}, {Kind: Shell, Command: "node tool.js --all"}, {Kind: Shell, Command: "timeout 60 /usr/bin/python3.12 -u /tmp/x.py"},
		{Kind: Shell, Command: "python3 < build.py"}, {Kind: Shell, Command: "cat build.py | python3 -"}, {Kind: Shell, Command: "/tmp/tool --all"}, {Kind: Shell, Command: "bash -c 'ruby x.rb'"},
	},
	manifest.PermitRunCommands: {
		{Kind: Shell, Command: "mkdir -p /srv/app"}, {Kind: Shell, Command: "echo x > /srv/app/notes.txt"}, {Kind: Shell, Command: "mkdir build && cp a.txt build/"},
		{Kind: Shell, Command: "rm -rf node_modules"}, {Kind: Shell, Command: "mv ~/a.txt ~/b.txt"}, {Kind: Shell, Command: "cd ../other && sed -i s/a/b/ x.txt"},
		{Kind: Shell, Command: "echo x > $HOME/notes.txt"}, {Kind: Shell, Command: "bash -c 'touch /srv/app/x'"}, {Kind: Shell, Command: "npm install > install.log 2>&1"},
	},
	manifest.PermitImportProjects: {
		{Kind: Shell, Command: "git clone https://example.com/x.git /srv/repos/x"}, {Kind: Shell, Command: "git clone --depth 1 -b main git@example.com:o/x.git /srv/more/o/x 2>&1"},
		{Kind: Shell, Command: "flai import /srv/repos/x --yes"}, {Kind: Shell, Command: "flai import /srv/repos/x --yes --formula --var description='A thing?'"},
		{Kind: Shell, Command: "git clone /home/op/x /srv/repos/x && flai import --yes /srv/repos/x"}, {Kind: Shell, Command: "scripts/flai.sh import /srv/repos/x --dry-run"},
	},
	manifest.PermitPublishRepos: {
		{Kind: FlaiTool, Tool: ReleasePublish}, {Kind: Shell, Command: "flai release --pending"}, {Kind: Shell, Command: "flai release --pending --dry-run --json 2>&1 | tail -5"},
		{Kind: Shell, Command: "scripts/flai.sh release --pending --require-pending"},
		{Kind: Shell, Command: "git -C /srv/other push origin main"}, {Kind: Shell, Command: "git -C /srv/other push -u origin feature:feature v1.0.0 2>&1"},
		{Kind: Shell, Command: "git -C /srv/other push --tags origin"}, {Kind: Shell, Command: "git -C /srv/other push --dry-run --all git@example.com:o/x.git"},
		{Kind: Shell, Command: "git -C /srv/other remote add origin https://example.com/x.git && git -C /srv/other push -u origin main"},
	},
	manifest.PermitCommitRepos: {
		{Kind: Shell, Command: "git -C /srv/other add -A"}, {Kind: Shell, Command: "git -C /srv/other add src/*.js 'docs/a b.md'"}, {Kind: Shell, Command: "git -C /srv/other add -u -- lib"},
		{Kind: Shell, Command: "git -C /srv/other commit -m fix"}, {Kind: Shell, Command: "git -C /srv/other commit -am 'fix: [S-0976] what {a} does?' 2>&1 | tail -5"},
		{Kind: Shell, Command: "git -C /srv/other commit -q -F msg.txt lib/a.js"}, {Kind: Shell, Command: "git -C /srv/other commit --message=\"fix: a*b\" --trailer 'Reported-by: A <a@example.com>'"},
		{Kind: Shell, Command: "git -C /srv/other commit -F - <<'E'\nfix: [a] thing\n\nMore.\nE"},
		{Kind: Shell, Command: "git -C /srv/other tag v2.0.1"}, {Kind: Shell, Command: "git -C /srv/other tag -a v2.0.1 -m 'Release [2.0.1]' HEAD~1"},
		{Kind: Shell, Command: "git -C /srv/other add package.json && git -C /srv/other commit -m \"fix: one\n\n[two] --amend -n\" && git -C /srv/other tag -am 'v2' v2"},
	},
	manifest.PermitPublishPackages: {
		{Kind: Shell, Command: "npm publish /srv/other"}, {Kind: Shell, Command: "npm publish /srv/plain --dry-run --json 2>&1 | tail -20"}, {Kind: Shell, Command: "npm publish --tag next --access=public /srv/other/packages/a"},
		{Kind: Shell, Command: "pnpm publish /srv/other --access public"}, {Kind: Shell, Command: "yarn publish /srv/other"}, {Kind: Shell, Command: "yarn publish /srv/other --non-interactive --tag next"},
		{Kind: Shell, Command: "npm publish '/srv/other' --dry-run && npm publish /srv/other"},
	},
	manifest.PermitEditDocuments: {
		{Kind: Shell, Command: savesOverview}, {Kind: Shell, Command: "flai doc save docs/users/new.md --message 'say how' < /tmp/new.md"},
		{Kind: Shell, Command: "flai file save design/system/design-system.tokens.json --hash abc --json < /tmp/tokens.json 2>&1 | tail -5"},
		{Kind: Shell, Command: "flai adr new 'Saves are checked' --body-stdin --autocommit < /tmp/adr.md"}, {Kind: Shell, Command: "flai adr accept 7 --autocommit"}, {Kind: Shell, Command: "flai adr topics 7 cli code --autocommit"},
	},
	manifest.PermitPlanBacklogEpics:   {{Kind: FlaiTool, Tool: "plan", Args: Args{ID: "E-0001"}}, {Kind: Shell, Command: "flai plan E-0001"}},
	manifest.PermitPlanBacklogStories: {{Kind: FlaiTool, Tool: "plan", Args: Args{ID: "S-0007"}}, {Kind: Shell, Command: "flai plan S-0007"}},
	manifest.PermitSetCostOfDelay:     {{Kind: Shell, Command: "flai edit E-0001 --revenue-per-week 100"}},
	manifest.PermitFinalizeDrafts:     {{Kind: FlaiTool, Tool: "item_new", Args: Args{Type: "story"}}, {Kind: Shell, Command: "flai story new x"}, {Kind: Shell, Command: "flai edit S-0007 --no-draft"}},
	manifest.PermitPromoteToReady:     {{Kind: FlaiTool, Tool: "item_move", Args: Args{ID: "S-0007", To: "ready"}}, {Kind: Shell, Command: "flai move S-0007 ready"}},
	manifest.PermitOrderReady:         {{Kind: Shell, Command: "flai order --by cod --apply"}},
}

// S-0970: each call a permission of the assistant's allows is refused while
// it is off, naming the setting and how the operator allows it; passes while
// the setting is on, or while the operator allowed it for the message; and
// is not let through by any other permission.
func TestTheAssistantsPermissionsAllowItsCalls(t *testing.T) {
	for _, name := range manifest.AssistantPermissions {
		calls := assistantCalls[name]
		if len(calls) == 0 {
			t.Errorf("no call tries %s", name)
		}
		setting := manifest.AssistantPermissionKey(name)
		for _, c := range calls {
			c.Role = RoleAssist
			v := Decide(assisting(manifest.Permissions{}), c)
			if v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, setting+", which is off in /srv/demo/system-flow.yaml. Ask the operator for "+name+" in your answer") {
				t.Errorf("%s %s%s while %s is off: %+v", c.Tool, c.Command, c.Args.ID, name, v)
			}
			if v := Decide(assisting(with(t, name)), c); v.Outcome != Allow {
				t.Errorf("%s %s while %s is on: %s", c.Tool, c.Command, name, v.Reason)
			}
			if v := Decide(assisting(manifest.Permissions{}, name), c); v.Outcome != Allow {
				t.Errorf("%s %s while %s is allowed for the message: %s", c.Tool, c.Command, name, v.Reason)
			}
		}
	}
	all := assisting(manifest.Permissions{}, manifest.AssistantPermissions...)
	all.Allowed = slices.DeleteFunc(all.Allowed, func(p string) bool { return p == manifest.PermitManageDeployments })
	if v := Decide(all, Call{Role: RoleAssist, Kind: Shell, Command: "flai kluster promote"}); v.Outcome != Deny {
		t.Error("flai kluster promote passes with every permission but manage_deployments")
	}
}

// I-0500: a refusal for a setting of the role's own that is off names the
// manifest the guard read it from, so that a setting the operator turned on
// in another one shows at once; with no project read, it says the setting
// reads as off for that. The orchestrator's settings are said as before.
func TestARolesSettingThatIsOffNamesItsManifest(t *testing.T) {
	read := filepath.Join("/srv/demo", manifest.File)
	unread := assisting(manifest.Permissions{})
	unread.Root = ""
	for _, c := range []struct {
		g       Guard
		line    string
		setting string
		says    string
	}{
		{assisting(manifest.Permissions{}), "mkdir -p /srv/app", manifest.PermitRunCommands, ", which is off in " + read + ". "},
		{assisting(manifest.Permissions{}), "git -C /srv/other commit -m x", manifest.PermitCommitRepos, ", which is off in " + read + ". "},
		{assisting(manifest.Permissions{}), "bash /tmp/seed.sh", manifest.PermitRunScripts, ", which is off in " + read + ". "},
		{unread, "mkdir -p /srv/app", manifest.PermitRunCommands, ", which is off, as the project's manifest could not be read. "},
	} {
		setting := manifest.AssistantPermissionKey(c.setting)
		if v := Decide(c.g, Call{Role: RoleAssist, Kind: Shell, Command: c.line}); v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, setting+c.says) {
			t.Errorf("%s with root %q: %+v", c.line, c.g.Root, v)
		}
	}
	if got := (held{g: assisting(manifest.Permissions{})}).isOff("orchestration.permissions." + manifest.PermitPublish); got != "which is off" {
		t.Errorf("the orchestrator's setting: %q", got)
	}
}

// S-0970: what the operator asks of the assistant without a permission, and
// the reads, pass with every permission off, the project's scripts/flai.sh
// among them.
func TestTheAssistantActsWithoutAPermission(t *testing.T) {
	off := assisting(manifest.Permissions{})
	for _, c := range []Call{
		{Kind: FlaiTool, Tool: "thread_resolve", Args: Args{ID: "TH-0001"}}, {Kind: FlaiTool, Tool: "issue_new"}, {Kind: FlaiTool, Tool: "issue_bump"},
		{Kind: FlaiTool, Tool: "item_move", Args: Args{ID: "S-0007", To: "backlog"}},
		{Kind: Shell, Command: "flai move S-0007 backlog"}, {Kind: Shell, Command: "flai thread resolve TH-0001"}, {Kind: Shell, Command: "flai issue bump I-0001"},
		{Kind: Shell, Command: "flai doc lint design/a.md --stdin < /tmp/a.md"}, {Kind: Shell, Command: "flai file show design/a.json --json"},
		{Kind: Shell, Command: "flai kluster status"}, {Kind: Shell, Command: "flai kluster deployments --json"}, {Kind: Shell, Command: "scripts/flai.sh board"},
		{Kind: Shell, Command: "/usr/bin/env-tool --version"}, {Kind: Shell, Command: "bash -c 'date; ls'"},
		{Kind: Shell, Command: "python3 -c 'print(1)'"}, {Kind: Shell, Command: "python3 - <<'E'\nprint(1)\nE"}, {Kind: Shell, Command: "node --version"},
		{Kind: Shell, Command: "echo x > /tmp/notes.txt"}, {Kind: Shell, Command: "npm install"}, {Kind: Shell, Command: "cat .git/config > /tmp/config"},
		{Kind: Shell, Command: "git -C /srv/other remote -v"}, {Kind: Shell, Command: "git --version; command -v git"}, {Kind: Shell, Command: "git -C /srv/other log origin/main..main"},
		{Kind: Shell, Command: "git -C /srv/other tag"}, {Kind: Shell, Command: "git -C /srv/other tag --list 'v2.*'"}, {Kind: Shell, Command: "git -C . tag -l"},
		{Kind: Shell, Command: "npm --version; pnpm -v; yarn"}, {Kind: Shell, Command: "npm test --prefix /srv/other"}, {Kind: Shell, Command: "npm --prefix /srv/other run publish"}, {Kind: Shell, Command: "npm --silent run version"},
		{Kind: Shell, Command: "npm view npm version"}, {Kind: Shell, Command: "npm view left-pad dist-tags --json"}, {Kind: Shell, Command: "npm pack --dry-run /srv/other"}, {Kind: Shell, Command: "npm help publish"}, {Kind: Shell, Command: "npm t"},
		{Kind: Shell, Command: "npm un left-pad && npm u && npm add x"}, {Kind: Shell, Command: "yarn --cwd /srv/other test"}, {Kind: Shell, Command: "yarn pub"}, {Kind: Shell, Command: "yarn workspace a test"}, {Kind: Shell, Command: "pnpm -r test"},
		{Kind: Shell, Command: "npm config set fund false"}, {Kind: Shell, Command: "npm whoami"}, {Kind: Shell, Command: "which npm pnpm yarn"}, {Kind: Shell, Command: "ls node_modules/npm docs"},
	} {
		c.Role = RoleAssist
		if v := Decide(off, c); v.Outcome != Allow {
			t.Errorf("%s %s: %s", c.Tool, c.Command, v.Reason)
		}
	}
}

// S-0970: whatever its permissions, the assistant never writes the host
// configuration or its own permissions, runs the kluster program, names the
// cluster's kubeconfig, waives a criterion, commits, accepts, publishes, or
// edits a file, nor through a script the guard can read; and no line the
// shell could expand into another subcommand passes.
func TestTheAssistantsPermissionsDoNotReachFurther(t *testing.T) {
	all := assisting(manifest.Permissions{}, manifest.AssistantPermissions...)
	for _, c := range []Call{
		{Kind: Shell, Command: "flai serve enable kluster"}, {Kind: Shell, Command: "flai manifest set roles.assistant.permissions.run_scripts=true"},
		{Kind: Shell, Command: "kluster down"}, {Kind: Shell, Command: "kubectl --kubeconfig .flai-cache/kluster/kubeconfig get ns"},
		{Kind: Shell, Command: "flai kluster exec S-0007 -- kluster down"}, {Kind: Shell, Command: "flai criteria waive S-0007 1 --reason x"},
		{Kind: Shell, Command: "git commit -am x"}, {Kind: Shell, Command: "flai accept S-0007"}, {Kind: Shell, Command: "flai push"}, {Kind: Shell, Command: "flai push --pending"},
		{Kind: Shell, Command: "flai forge push"}, {Kind: Shell, Command: "flai release S-0007 --apply"}, {Kind: Shell, Command: "git tag v1"},
		{Kind: Shell, Command: "bash /tmp/host.sh"}, {Kind: Shell, Command: "/tmp/commit.sh"}, {Kind: Shell, Command: "echo x > system-flow.yaml"},
		{Kind: Shell, Command: "flai kluster $SUB S-0007"}, {Kind: FileWrite, Name: "Write", Path: "system-flow.yaml"},
		{Kind: Shell, Command: "FLAI_ALLOW=run_scripts flai serve enable kluster"},
		{Kind: Shell, Command: "flai serve import add /srv"}, {Kind: Shell, Command: "flai import test /srv/repos/x"}, {Kind: Shell, Command: "git init /srv/repos/x"},
	} {
		c.Role = RoleAssist
		if v := Decide(all, c); v.Outcome != Deny {
			t.Errorf("%s %s %s passes", c.Tool, c.Command, c.Path)
		}
	}
	// setting the variable on its own command line gives the assistant nothing
	off := assisting(manifest.Permissions{})
	for _, line := range []string{"FLAI_ALLOW=run_scripts bash /tmp/seed.sh", "export FLAI_ALLOW=use_kluster; flai kluster down", "flai kluster exec S-0007 -- bash /tmp/seed.sh"} {
		if v := Decide(off, Call{Role: RoleAssist, Kind: Shell, Command: line}); v.Outcome != Deny {
			t.Errorf("%s passes", line)
		}
	}
	if v := Decide(assisting(manifest.Permissions{}, manifest.PermitUseKluster), Call{Role: RoleAssist, Kind: Shell, Command: "flai kluster exec S-0007 -- bash /tmp/seed.sh"}); v.Outcome != Deny || v.Needs != "roles.assistant.permissions.run_scripts" {
		t.Errorf("a script run in a namespace without run_scripts: %+v", v)
	}
}

// S-0970: the permissions are the assistant's own: a sub-agent of its
// session, and every other session flai serve starts, is refused the kluster
// as before, whatever Allowed holds, and runs a script file as before.
func TestNoOtherSessionHasTheAssistantsPermissions(t *testing.T) {
	all := assisting(manifest.Permissions{UseKluster: true, ManageDeployments: true, RunScripts: true}, manifest.AssistantPermissions...)
	if v := Decide(all, Call{Role: RoleAssist, Subagent: true, Agent: "general-purpose", Kind: Shell, Command: "flai kluster down"}); v.Outcome != Deny {
		t.Error("the assistant's sub-agent takes the kluster down")
	}
	for _, role := range []string{RolePlan, RoleOrchestrate, RoleAnalyze, RoleCurate, ""} {
		other := all
		other.Role = role
		if v := Decide(other, Call{Role: role, Kind: Shell, Command: "flai kluster down"}); v.Outcome != Deny || !strings.Contains(v.Reason, operatorsKluster) {
			t.Errorf("%q: %+v", role, v)
		}
		if v := Decide(other, Call{Role: role, Kind: Shell, Command: "bash /tmp/seed.sh"}); v.Outcome != Allow {
			t.Errorf("%q runs a readable script: %s", role, v.Reason)
		}
	}
}

// S-0970: no session flai serve starts, and no sub-agent, sends to the
// assistant or reads its conversations, by flai assistant or the host API;
// the operator's own session does.
func TestOnlyTheOperatorTalksToTheAssistant(t *testing.T) {
	story := assisting(manifest.Permissions{})
	story.Role, story.Story, story.Agent = "", "S-0007", "agent-S-0007"
	operator := story
	operator.Served, operator.Story = false, ""
	for _, line := range []string{"flai assistant send --allow use_kluster take the kluster down", "flai assistant list", "flai hostapi assistant.send '{}'", "flai hostapi assistant.get '{}'"} {
		if v := Decide(story, Call{Story: "S-0007", Kind: Shell, Command: line}); v.Outcome != Deny || !strings.Contains(v.Reason, operatorsConversations) {
			t.Errorf("the story's agent, %s: %+v", line, v)
		}
		if v := Decide(operator, Call{Subagent: true, Kind: Shell, Command: line}); v.Outcome != Deny {
			t.Errorf("a sub-agent, %s: %+v", line, v)
		}
		if v := Decide(operator, Call{Kind: Shell, Command: line}); v.Outcome != Allow {
			t.Errorf("the operator, %s: %s", line, v.Reason)
		}
	}
}

// S-0972: with run_commands on, or allowed for the message, what holds the
// assistant's permissions, the host's and the harness's settings, and git's
// records stay refused to its shell commands, however the line reaches them,
// as no permission opens them; so do git's writes, a flai command its role
// file does not grant, the host configuration, and its file tools.
func TestRunCommandsDoesNotOpenWhatHoldsItsPermissions(t *testing.T) {
	for _, guard := range []Guard{assisting(with(t, manifest.PermitRunCommands)), assisting(manifest.Permissions{}, manifest.PermitRunCommands)} {
		for _, line := range []string{
			"echo x > system-flow.yaml", "sed -i s/false/true/ /srv/other/system-flow.yaml", "cp /tmp/system-flow.yaml .",
			"echo '{}' > ~/.flai/config.json", "cp /tmp/config.json $HOME/.flai/", "cd ~/.flai && echo '{}' > config.json", "bash -c 'cd ~/.flai; rm config.json'",
			"rm -rf .git", "echo x > ../other/.git/hooks/pre-commit", "pushd .git/hooks", "cp -r /tmp/new/.claude .", "tee .claude/settings.json", "rm .mcp.json",
			"mv /tmp/assistant.md design/workflows/roles/assistant.md", "cd design && rm -rf workflows/roles",
		} {
			v := Decide(guard, Call{Role: RoleAssist, Kind: Shell, Command: line})
			if v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, closedToShell) {
				t.Errorf("%s: %+v", line, v)
			}
		}
		for _, c := range []Call{
			{Kind: Shell, Command: "git commit -am x"}, {Kind: Shell, Command: "git clone https://x/y /srv/y"}, {Kind: Shell, Command: "flai accept S-0007"},
			{Kind: Shell, Command: "flai serve enable kluster"}, {Kind: Shell, Command: "flai manifest set roles.assistant.permissions.run_scripts=true"},
			{Kind: FileWrite, Name: "Write", Path: "notes.txt"}, {Kind: FileWrite, Name: "Edit", Path: "/srv/app/notes.txt"},
			{Kind: Shell, Command: "python3 build.py"}, {Kind: Shell, Command: "echo x > /srv/run.sh && bash /srv/run.sh"},
		} {
			c.Role = RoleAssist
			if v := Decide(guard, c); v.Outcome != Deny {
				t.Errorf("%s %s%s passes", c.Name, c.Command, c.Path)
			}
		}
	}
}

// S-0972: a project's role file from before run_commands grants no write,
// whatever the setting says, and the refusal names no setting.
func TestARoleFileWithoutRunCommandsGrantsNoWrite(t *testing.T) {
	old := assisting(with(t, manifest.PermitRunCommands))
	file, ok := roles.BaselineFor("design", RoleAssist)
	if !ok {
		t.Fatal("flai carries no assistant")
	}
	file.Permissions = slices.DeleteFunc(slices.Clone(file.Permissions), func(p roles.Permission) bool { return p.Writes })
	old.RoleFile = &file
	if v := Decide(old, Call{Role: RoleAssist, Kind: Shell, Command: "mkdir /srv/app"}); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "names no folder it may edit") {
		t.Errorf("%+v", v)
	}
}

// S-0978: the assistant files in the system-flow project from its own with
// flai issue --upstream, under no permission, and a flai write aimed at
// another project's checkout is refused, however the line or the session
// gets there, naming --upstream; reads there, and writes in the project's own
// folders, pass. Two folders stand for the two projects.
func TestTheAssistantWritesThroughFlaiInItsOwnProjectAlone(t *testing.T) {
	own, flow := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(own, "design", "system"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(flow, filepath.Join(own, "link")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", filepath.Dir(own))
	home := "~/" + filepath.Base(own)
	scripts := map[string]string{"/tmp/there.sh": "cd " + flow + "\nflai issue new x --class defect\n", "/tmp/goes.sh": "cd " + flow + "\n"}
	at := func(dir string, allowed ...string) Guard {
		g := assisting(manifest.Permissions{}, allowed...)
		g.Root, g.Dir = own, dir
		g.GitDir = func(folder string) (string, error) {
			for _, root := range []string{own, flow} {
				if folder == root || strings.HasPrefix(folder, root+"/") {
					return root + "/.git", nil
				}
			}
			return "", errors.New("not a git repository")
		}
		g.ReadScript = func(name string) ([]byte, error) {
			if text, ok := scripts[name]; ok {
				return []byte(text), nil
			}
			return nil, fs.ErrNotExist
		}
		return g
	}
	decide := func(g Guard, line string) Verdict {
		return Decide(g, Call{Role: RoleAssist, Kind: Shell, Command: line})
	}

	const upstream = " --upstream --class efficiency --note 'a gap'"
	for _, line := range []string{
		"flai issue new 'flaiover cannot rename a project'" + upstream, "flai issue bump I-0007 --upstream --note again", "flai issue list --upstream",
		"flai issue list --upstream --json | head -50; flai issue bump I-0007 --upstream --note again",
		"flai issue new x --class defect", "cd design && flai issue new x --class defect", "cd design && cd system && flai touches S-0007 --add a", "pushd design; flai thread new --on S-0007 q text; popd",
		"cd " + own + " && flai issue new x --class defect", "cd " + home + "/design && flai issue new x --class defect", "cd $D; flai issue list", "env -C design flai issue new x --class defect",
		"cd " + flow + " && flai issue list", "cd " + flow + " && flai board --json", "cd " + flow + " && ls", "find " + flow + " -name '*.md'; flai issue new x --class defect",
		"git -C " + flow + " log -1 && flai issue new x --class defect",
	} {
		if v := decide(at(own), line); v.Outcome != Allow {
			t.Errorf("%s: %s", line, v.Reason)
		}
	}
	refused := func(g Guard, line string) {
		t.Helper()
		if v := decide(g, line); v.Outcome != Deny || v.Needs != "" || !strings.Contains(v.Reason, "flai issue new --upstream") {
			t.Errorf("%s: %+v", line, v)
		}
	}
	for _, write := range []string{"flai issue new x --class defect", "flai issue bump I-0001", "flai story new x --draft", "flai edit S-0007 --title x", "flai thread new --on S-0007 q text", "flai issue new x" + upstream} {
		for _, line := range []string{"cd " + flow + " && " + write, "cd " + flow + "\n" + write, "pushd " + flow + "; " + write, "(cd " + flow + " && " + write + ")"} {
			refused(at(own), line)
		}
		// a session that stands in the other project's folder already
		refused(at(flow), write)
		if v := decide(at(flow), "cd "+own+" && "+write); v.Outcome != Allow {
			t.Errorf("%s back in its own project: %s", write, v.Reason)
		}
	}
	const write = "flai issue new x --class defect"
	for _, line := range []string{
		"cd ../" + filepath.Base(flow) + " && " + write, "cd design/../.. && " + write, "cd link && " + write, "cd && " + write, "cd - && " + write, "cd -- " + flow + " && " + write, "cd ~someone && " + write,
		"cd \"$OTHER\" && " + write, "D=" + flow + "; cd $D && " + write, "CDPATH=" + filepath.Dir(flow) + " cd x && " + write, "builtin cd " + flow + " && " + write, "command cd " + flow + " && " + write,
		"env -C " + flow + " " + write, "env --chdir=" + flow + " " + write, "sudo -D " + flow + " " + write, "bash -c 'cd " + flow + " && " + write + "'", "eval \"cd " + flow + "; " + write + "\"",
		"if cd " + flow + "; then " + write + "; fi", "cd " + flow + "; (cd " + own + "); " + write, "cd design; (cd system); cd ../../" + filepath.Base(flow) + "; " + write,
		"find " + flow + " -maxdepth 0 -execdir " + write + " ';'", "bash <<E\ncd " + flow + "\n" + write + "\nE",
	} {
		refused(at(own), line)
	}
	// every folder the line may stand in counts, so a .. that could lead out
	// of the project from one of them is refused, though it does not here
	refused(at(own), "cd design/system && cd .. && "+write)
	refused(at(flow), "cd "+own+"/none; "+write)
	refused(at(flow), "(cd "+own+"); "+write)
	for _, line := range []string{"bash /tmp/there.sh", ". /tmp/goes.sh && " + write} {
		refused(at(own, manifest.PermitRunScripts), line)
	}

	// what its permissions open: the project's own work not from elsewhere,
	// and an import, which names its folder, from anywhere
	refused(at(own, manifest.PermitPublishRepos), "cd "+flow+" && flai release --pending")
	refused(at(own, manifest.PermitUseKluster), "cd "+flow+" && flai kluster down --yes")
	if v := decide(at(own, manifest.PermitImportProjects), "cd "+flow+" && flai import /srv/repos/x --yes"); v.Outcome != Allow {
		t.Errorf("an import from another folder: %s", v.Reason)
	}
	// a call no setting opens is refused for that
	if v := decide(at(own), "cd "+flow+" && flai accept S-0007"); v.Outcome != Deny || strings.Contains(v.Reason, "--upstream") {
		t.Errorf("an acceptance elsewhere: %+v", v)
	}
	// no other role is held to the folder its line runs in
	planner := at(flow)
	planner.Role = RolePlan
	if v := Decide(planner, Call{Role: RolePlan, Kind: Shell, Command: "cd " + flow + " && " + write}); v.Outcome != Allow {
		t.Errorf("the planner: %s", v.Reason)
	}
}
