package actions

import "strconv"

// The steps a refusal to start, restart, or commit a story's agent names for
// the operator, and the thread flai writes when a story's agent reaches its
// restart limit (S-1056). StartMCP, StartAgent, and TurnOn make the others.
// No constructor sets a harness's key_env or spend_key_env: those take the
// name of the variable that holds a key, which no button can know.

// RunUnguarded is the operator's choice to run a story's roles on harness,
// which cannot run flai guard, without it: settings.harness with guard none,
// asked first since the roles' calls then pass unchecked (ADR-0131).
func RunUnguarded(harness string) Action {
	return Action{
		Method:  "settings.harness",
		Params:  map[string]any{"name": harness, "guard": "none"},
		Label:   "Run the roles unguarded on " + harness,
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: "Run the story's roles on harness " + harness + " without flai guard? Their calls are then not checked (ADR-0131).",
	}
}

// DenyProtected is the operator's word that the arguments of harness, which
// cannot ask before a protected write, deny the protected paths themselves:
// settings.harness with deny_protected true, asked first since flai then
// starts a story's agent on it without asking before such a write.
func DenyProtected(harness string) Action {
	return Action{
		Method:  "settings.harness",
		Params:  map[string]any{"name": harness, "deny_protected": true},
		Label:   "Deny the protected paths on " + harness,
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: "Do harness " + harness + "'s arguments deny the protected paths, such as .claude/ and .mcp.json? flai then starts story agents on it without asking before such a write (ADR-0131).",
	}
}

// RestartAgent is the operator's new agent for story, whose agent dropped,
// failed, or was never started on this host: agent.restart, followed through
// agent.status.
func RestartAgent(story string) Action {
	return Action{
		Method: "agent.restart",
		Params: map[string]any{"id": story},
		Label:  "Restart the agent",
		Follow: Follow{Kind: FollowAgent, Story: story},
	}
}

// StopAgent is the operator's end of story's agent, such as one whose start
// waits for something: agent.stop, asked first since the agent's run ends,
// followed through agent.status.
func StopAgent(story string) Action {
	return Action{
		Method:  "agent.stop",
		Params:  map[string]any{"id": story},
		Label:   "Stop the agent",
		Follow:  Follow{Kind: FollowAgent, Story: story},
		Confirm: "Stop " + story + "'s agent?",
	}
}

// RaiseAutoRestarts is the operator's setting of the project's
// agent.auto_restarts to n, how many times flai serve restarts a story's
// agent on its own (ADR-0368): settings.manifest, asked first since it
// commits the manifest, followed by its answer.
func RaiseAutoRestarts(n int) Action {
	label := "Allow " + strconv.Itoa(n) + " restarts"
	if n == 1 {
		label = "Allow 1 restart"
	}
	return Action{
		Method:  "settings.manifest",
		Params:  map[string]any{"set": map[string]any{"agent.auto_restarts": n}},
		Label:   label,
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: "Set agent.auto_restarts to " + strconv.Itoa(n) + " in system-flow.yaml? flai commits the manifest.",
	}
}

// agentRefusalExamples are one of each action refusal_agent.go makes, for
// RefusalExamples.
func agentRefusalExamples() []Action {
	return []Action{
		RunUnguarded("opencode"),
		DenyProtected("opencode"),
		RestartAgent("S-0001"),
		StopAgent("S-0001"),
		RaiseAutoRestarts(3),
	}
}
