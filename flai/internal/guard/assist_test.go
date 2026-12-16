package guard

import (
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/bytepunx/system-flow/flai/internal/manifest"
)

// assisting is a guard in a turn of the assistant's that flai serve started,
// held to flai's baseline role file, under the permissions p and those the
// operator allowed for the message.
func assisting(p manifest.Permissions, allowed ...string) Guard {
	return Guard{Commands: append(slices.Clone(g.Commands), "assistant", "checks", "criteria", "hostapi", "import", "kluster", "manifest", "order", "plan", "serve"),
		Role: RoleAssist, Served: true, Agent: "assistant-c1", Design: "design", RolePermissions: p, Allowed: allowed, ImportRoots: []string{"/srv/repos", "/srv/more"},
		ReadScript: func(name string) ([]byte, error) {
			text, ok := map[string]string{
				"scripts/flai.sh":   "#!/bin/sh\nexec bin/flai \"$@\"\n",
				"scripts/report.sh": "#!/usr/bin/env bash\ndate\n",
				"/tmp/seed.sh":      "#!/bin/sh\necho seeded\n",
				"/tmp/host.sh":      "#!/bin/sh\nflai serve enable kluster\n",
				"/tmp/commit.sh":    "#!/bin/sh\ngit commit -am x\n",
				"/usr/bin/env-tool": "\x7fELF",
			}[name]
			if !ok {
				return nil, fs.ErrNotExist
			}
			return []byte(text), nil
		},
		ProjectScript: func(name string) bool { return strings.HasPrefix(name, "scripts/") }}
}

// with is the permissions with the one named on.
func with(t *testing.T, name string) manifest.Permissions {
	t.Helper()
	var p manifest.Permissions
	on := map[string]*bool{
		manifest.PermitUseKluster: &p.UseKluster, manifest.PermitManageDeployments: &p.ManageDeployments, manifest.PermitRunScripts: &p.RunScripts, manifest.PermitImportProjects: &p.ImportProjects,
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
	},
	manifest.PermitImportProjects: {
		{Kind: Shell, Command: "git clone https://example.com/x.git /srv/repos/x"}, {Kind: Shell, Command: "git clone --depth 1 -b main git@example.com:o/x.git /srv/more/o/x 2>&1"},
		{Kind: Shell, Command: "flai import /srv/repos/x --yes"}, {Kind: Shell, Command: "flai import /srv/repos/x --yes --formula --var description='A thing?'"},
		{Kind: Shell, Command: "git clone /home/op/x /srv/repos/x && flai import --yes /srv/repos/x"}, {Kind: Shell, Command: "scripts/flai.sh import /srv/repos/x --dry-run"},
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
			if v.Outcome != Deny || v.Needs != setting || !strings.Contains(v.Reason, setting+", which is off. Ask the operator for "+name+" in your answer") {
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

// S-0970: what the operator asks of the assistant without a permission, and
// the reads, pass with every permission off, the project's scripts/flai.sh
// among them.
func TestTheAssistantActsWithoutAPermission(t *testing.T) {
	off := assisting(manifest.Permissions{})
	for _, c := range []Call{
		{Kind: FlaiTool, Tool: "thread_resolve", Args: Args{ID: "TH-0001"}}, {Kind: FlaiTool, Tool: "issue_new"}, {Kind: FlaiTool, Tool: "issue_bump"},
		{Kind: FlaiTool, Tool: "item_move", Args: Args{ID: "S-0007", To: "backlog"}},
		{Kind: Shell, Command: "flai move S-0007 backlog"}, {Kind: Shell, Command: "flai thread resolve TH-0001"}, {Kind: Shell, Command: "flai issue bump I-0001"},
		{Kind: Shell, Command: "flai kluster status"}, {Kind: Shell, Command: "flai kluster deployments --json"}, {Kind: Shell, Command: "scripts/flai.sh board"},
		{Kind: Shell, Command: "/usr/bin/env-tool --version"}, {Kind: Shell, Command: "bash -c 'date; ls'"},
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
		{Kind: Shell, Command: "git commit -am x"}, {Kind: Shell, Command: "flai accept S-0007"}, {Kind: Shell, Command: "flai push"}, {Kind: FlaiTool, Tool: "release_publish"},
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
