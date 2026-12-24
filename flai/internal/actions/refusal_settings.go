package actions

// RemoveSchedule is the operator's removal of the manual tier's schedule,
// test_schedules.<tier>, from the project's manifest: settings.manifest with
// the key to unset, as the schedule's Clear on Ops › Tests writes it, asked
// first since it commits the manifest, followed by its answer. It is the fix
// flai test --manual names for an entry it finds wrong whose right value no
// button can know: once removed, the tier runs only when asked for, and the
// other tiers' schedules run again.
func RemoveSchedule(tier string) Action {
	key := "test_schedules." + tier
	return Action{
		Method:  "settings.manifest",
		Params:  map[string]any{"unset": []string{key}},
		Label:   "Remove the schedule of " + tier,
		Follow:  Follow{Kind: FollowAnswer},
		Confirm: "Remove " + key + " from system-flow.yaml? The tier " + tier + " then runs only when it is asked for, and flai commits the manifest.",
	}
}

// StartAgent is the operator's start of the agent of story, a story in
// progress whose narrative and worktree exist, which takes it up there:
// agent.start, followed through agent.status. story.start starts only a
// ready story, so a story sent back and moved already takes this instead.
func StartAgent(story string) Action {
	return Action{
		Method: "agent.start",
		Params: map[string]any{"id": story},
		Label:  "Start its agent",
		Follow: Follow{Kind: FollowAgent, Story: story},
	}
}

// settingsRefusalExamples are one of each action refusal_settings.go makes,
// for RefusalExamples.
func settingsRefusalExamples() []Action {
	return []Action{
		RemoveSchedule("race"),
		StartAgent("S-0001"),
	}
}
